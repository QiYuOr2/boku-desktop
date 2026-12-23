package diary

import (
	"boku/internal/domain"
	"boku/internal/platform/sqlite"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

func (s *Store) PendingOutbox(limit int) ([]OutboxRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil, ErrUnreadableDB
	}
	if limit <= 0 {
		limit = MaxMutationsPerPush
	}
	rows, err := s.db.Query(
		context.Background(),
		`SELECT seq, mutationId, entityId, operation, createdAt, baseVersion, payload, sentAt, conflictAt
		 FROM sync_outbox WHERE conflictAt IS NULL ORDER BY seq LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	return decodeOutboxRows(rows)
}

func (s *Store) ConflictedOutbox() ([]OutboxRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil, ErrUnreadableDB
	}
	rows, err := s.db.Query(
		context.Background(),
		`SELECT seq, mutationId, entityId, operation, createdAt, baseVersion, payload, sentAt, conflictAt
		 FROM sync_outbox WHERE conflictAt IS NOT NULL ORDER BY conflictAt`,
	)
	if err != nil {
		return nil, err
	}
	return decodeOutboxRows(rows)
}

func (s *Store) OutboxCounts() (pending, conflicts int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return 0, 0, ErrUnreadableDB
	}
	ctx := context.Background()
	pRows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM sync_outbox WHERE conflictAt IS NULL`)
	if err != nil {
		return 0, 0, err
	}
	cRows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM sync_outbox WHERE conflictAt IS NOT NULL`)
	if err != nil {
		return 0, 0, err
	}
	if len(pRows.Values) > 0 {
		if n, ok := pRows.Values[0][0].(int64); ok {
			pending = int(n)
		}
	}
	if len(cRows.Values) > 0 {
		if n, ok := cRows.Values[0][0].(int64); ok {
			conflicts = int(n)
		}
	}
	return pending, conflicts, nil
}

func (s *Store) FreezeOutbox(seq int64, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	_, err := s.db.Execute(context.Background(), `UPDATE sync_outbox SET sentAt = ? WHERE seq = ? AND sentAt IS NULL`, formatUTC(at), seq)
	return err
}

func (s *Store) ConfirmOutboxApplied(mutationID string, version int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	ctx := context.Background()
	rows, err := s.db.Query(ctx, `SELECT entityId FROM sync_outbox WHERE mutationId = ?`, mutationID)
	if err != nil {
		return err
	}
	if len(rows.Values) == 0 {
		return ErrMissingEntry
	}
	entityID, _ := rows.Values[0][0].(string)
	_, err = s.db.Transaction(ctx, []sqlite.Statement{
		{SQL: `DELETE FROM sync_outbox WHERE mutationId = ?`, Args: []any{mutationID}},
		{SQL: `UPDATE diary_entries SET syncVersion = ? WHERE id = ?`, Args: []any{version, entityID}},
	})
	return err
}

func (s *Store) MarkOutboxConflict(mutationID string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	_, err := s.db.Execute(context.Background(), `UPDATE sync_outbox SET conflictAt = ? WHERE mutationId = ?`, formatUTC(at), mutationID)
	return err
}

func (s *Store) SyncState() (userID, cursor string, lastSyncedAt *time.Time, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return "", "", nil, ErrUnreadableDB
	}
	rows, err := s.db.Query(context.Background(), `SELECT userId, cursor, lastSyncedAt FROM sync_state WHERE id = 1`)
	if err != nil {
		return "", "", nil, err
	}
	if len(rows.Values) == 0 {
		return "", "", nil, nil
	}
	row := rows.Values[0]
	if v, ok := row[0].(string); ok {
		userID = v
	}
	if v, ok := row[1].(string); ok {
		cursor = v
	}
	if v, ok := row[2].(string); ok && v != "" {
		if parsed, parseErr := parseUTC(v); parseErr == nil {
			lastSyncedAt = &parsed
		}
	}
	return userID, cursor, lastSyncedAt, nil
}

func (s *Store) SetSyncUserID(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	var val any
	if strings.TrimSpace(userID) != "" {
		val = strings.TrimSpace(userID)
	}
	_, err := s.db.Execute(context.Background(), `UPDATE sync_state SET userId = ? WHERE id = 1`, val)
	return err
}

func (s *Store) SetSyncCursor(cursor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	var val any
	if strings.TrimSpace(cursor) != "" {
		val = strings.TrimSpace(cursor)
	}
	_, err := s.db.Execute(context.Background(), `UPDATE sync_state SET cursor = ? WHERE id = 1`, val)
	return err
}

// ApplyPullPage 在同一个事务里应用一页 pull 变更并更新游标。
// 本地版本不低于变更版本或本地有未确认 outbox 的实体跳过不覆盖。
func (s *Store) ApplyPullPage(changes []Change, nextCursor string, syncedAt time.Time) ([]DiaryEntryPayload, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil, ErrUnreadableDB
	}
	ctx := context.Background()

	blockedRows, err := s.db.Query(ctx, `SELECT DISTINCT entityId FROM sync_outbox`)
	if err != nil {
		return nil, err
	}
	blocked := make(map[string]bool, len(blockedRows.Values))
	for _, r := range blockedRows.Values {
		if id, ok := r[0].(string); ok {
			blocked[strings.ToLower(id)] = true
		}
	}

	versions := make(map[string]int64)
	stmts := make([]sqlite.Statement, 0, len(changes)+1)
	var applied []DiaryEntryPayload

	for _, change := range changes {
		if change.EntityType != EntityDiaryEntry {
			continue
		}
		entityID := strings.ToLower(change.EntityID)
		if blocked[entityID] {
			continue
		}
		localVer, seen := versions[entityID]
		if !seen {
			v, err := s.syncVersionLocked(ctx, entityID)
			if err != nil {
				return nil, err
			}
			localVer = v
		}
		if localVer >= change.Version {
			continue
		}
		changeStmts, payload, err := buildApplyChangeStatements(change, syncedAt)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, changeStmts...)
		versions[entityID] = change.Version
		if payload != nil {
			applied = append(applied, *payload)
		}
	}

	stmts = append(stmts, sqlite.Statement{
		SQL:  `UPDATE sync_state SET cursor = ?, lastSyncedAt = ? WHERE id = 1`,
		Args: []any{nextCursor, formatUTC(syncedAt)},
	})
	if _, err := s.db.Transaction(ctx, stmts); err != nil {
		return nil, err
	}
	return applied, nil
}

// ResolveConflict 解决单条冲突：同一事务里删除该实体的全部 outbox 行并落地云端变更；
// change 为 nil 时只把 syncVersion 归零，交由下次从头 pull 应用。
func (s *Store) ResolveConflict(entityID string, change *Change, now time.Time) error {
	entityID = strings.ToLower(strings.TrimSpace(entityID))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return ErrUnreadableDB
	}
	stmts := []sqlite.Statement{
		{SQL: `DELETE FROM sync_outbox WHERE entityId = ?`, Args: []any{entityID}},
	}
	if change != nil {
		changeStmts, _, err := buildApplyChangeStatements(*change, now)
		if err != nil {
			return err
		}
		stmts = append(stmts, changeStmts...)
	} else {
		stmts = append(stmts, sqlite.Statement{
			SQL:  `UPDATE diary_entries SET syncVersion = 0 WHERE id = ?`,
			Args: []any{entityID},
		})
	}
	_, err := s.db.Transaction(context.Background(), stmts)
	return err
}

func (s *Store) MissingAttachmentFiles() ([]Attachment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil, ErrUnreadableDB
	}
	rows, err := s.db.Query(context.Background(), `SELECT attachments FROM diary_entries WHERE deletedAt IS NULL`)
	if err != nil {
		return nil, err
	}
	var missing []Attachment
	seen := map[string]bool{}
	for _, r := range rows.Values {
		raw, _ := r[0].(string)
		var atts []Attachment
		if err := json.Unmarshal([]byte(raw), &atts); err != nil {
			continue
		}
		for _, att := range atts {
			if att.SHA256 == nil || seen[att.ID] {
				continue
			}
			if _, statErr := os.Stat(s.AttachmentPath(att.Filename)); errors.Is(statErr, os.ErrNotExist) {
				seen[att.ID] = true
				missing = append(missing, att)
			}
		}
	}
	return missing, nil
}

func (s *Store) syncVersionLocked(ctx context.Context, id string) (int64, error) {
	rows, err := s.db.Query(ctx, `SELECT syncVersion FROM diary_entries WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	if len(rows.Values) == 0 {
		return 0, nil
	}
	v, _ := rows.Values[0][0].(int64)
	return v, nil
}

func (s *Store) buildReplaceUnsentOutboxStmtLocked(ctx context.Context, entityID, operation string, payload *string, baseVersion int64, createdAt time.Time) (sqlite.Statement, error) {
	rows, err := s.db.Query(ctx, `SELECT seq FROM sync_outbox WHERE entityId = ? AND sentAt IS NULL ORDER BY seq LIMIT 1`, entityID)
	if err != nil {
		return sqlite.Statement{}, err
	}
	var payloadArg any
	if payload != nil {
		payloadArg = *payload
	}
	if len(rows.Values) > 0 {
		seq, _ := rows.Values[0][0].(int64)
		return sqlite.Statement{
			SQL:  `UPDATE sync_outbox SET operation = ?, payload = ?, baseVersion = ? WHERE seq = ?`,
			Args: []any{operation, payloadArg, baseVersion, seq},
		}, nil
	}
	mutID, err := domain.NewIDAt(createdAt)
	if err != nil {
		return sqlite.Statement{}, err
	}
	return sqlite.Statement{
		SQL:  `INSERT INTO sync_outbox (mutationId, entityId, operation, createdAt, baseVersion, payload) VALUES (?, ?, ?, ?, ?, ?)`,
		Args: []any{mutID, entityID, operation, formatUTC(createdAt), baseVersion, payloadArg},
	}, nil
}

func (s *Store) referencedAttachmentIDsLocked(ctx context.Context) (map[string]bool, error) {
	ids := map[string]bool{}
	entryRows, err := s.db.Query(ctx, `SELECT attachments FROM diary_entries`)
	if err != nil {
		return nil, err
	}
	for _, r := range entryRows.Values {
		raw, _ := r[0].(string)
		var atts []Attachment
		if json.Unmarshal([]byte(raw), &atts) == nil {
			for _, att := range atts {
				ids[strings.ToLower(att.ID)] = true
			}
		}
	}
	outboxRows, err := s.db.Query(ctx, `SELECT payload FROM sync_outbox WHERE payload IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	for _, r := range outboxRows.Values {
		raw, _ := r[0].(string)
		if payload, err := DecodeDiaryEntryPayload([]byte(raw)); err == nil {
			for _, ref := range payload.Attachments {
				ids[strings.ToLower(ref.AttachmentID)] = true
			}
		}
	}
	return ids, nil
}
