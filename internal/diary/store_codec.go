package diary

import (
	"boku/internal/platform/sqlite"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func (s *Store) queryEntriesLocked(ctx context.Context, sql string, args ...any) ([]Entry, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows.Values))
	for _, row := range rows.Values {
		entry, err := scanEntry(row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func buildUpsertStatement(entry Entry, forceSyncVersion *int64) (sqlite.Statement, error) {
	tagsJSON, err := json.Marshal(nonNilStrings(entry.Tags))
	if err != nil {
		return sqlite.Statement{}, err
	}
	attsJSON, err := json.Marshal(nonNilAttachments(entry.Attachments))
	if err != nil {
		return sqlite.Statement{}, err
	}
	cardsJSON, err := json.Marshal(nonNilLinkCards(entry.LinkCards))
	if err != nil {
		return sqlite.Statement{}, err
	}
	var locArg any
	if entry.Location != nil {
		b, err := json.Marshal(entry.Location)
		if err != nil {
			return sqlite.Statement{}, err
		}
		locArg = string(b)
	}
	var weatherArg any
	if entry.Weather != nil {
		b, err := json.Marshal(entry.Weather)
		if err != nil {
			return sqlite.Statement{}, err
		}
		weatherArg = string(b)
	}
	var deletedArg any
	if entry.DeletedAt != nil {
		deletedArg = formatUTC(*entry.DeletedAt)
	}

	if forceSyncVersion != nil {
		return sqlite.Statement{
			SQL: `INSERT INTO diary_entries
				(id, title, markdown, diaryDateKey, createdAt, updatedAt, deletedAt, tags, attachments, linkCards, location, weather, syncVersion)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT(id) DO UPDATE SET
					title=excluded.title,
					markdown=excluded.markdown,
					diaryDateKey=excluded.diaryDateKey,
					createdAt=excluded.createdAt,
					updatedAt=excluded.updatedAt,
					deletedAt=excluded.deletedAt,
					tags=excluded.tags,
					attachments=excluded.attachments,
					linkCards=excluded.linkCards,
					location=excluded.location,
					weather=excluded.weather,
					syncVersion=excluded.syncVersion`,
			Args: []any{
				entry.ID, entry.Title, entry.Markdown, entry.DiaryDateKey.String(),
				formatUTC(entry.CreatedAt), formatUTC(entry.UpdatedAt), deletedArg,
				string(tagsJSON), string(attsJSON), string(cardsJSON), locArg, weatherArg, *forceSyncVersion,
			},
		}, nil
	}
	return sqlite.Statement{
		SQL: `INSERT INTO diary_entries
			(id, title, markdown, diaryDateKey, createdAt, updatedAt, deletedAt, tags, attachments, linkCards, location, weather)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				title=excluded.title,
				markdown=excluded.markdown,
				diaryDateKey=excluded.diaryDateKey,
				createdAt=excluded.createdAt,
				updatedAt=excluded.updatedAt,
				deletedAt=excluded.deletedAt,
				tags=excluded.tags,
				attachments=excluded.attachments,
				linkCards=excluded.linkCards,
				location=excluded.location,
				weather=excluded.weather`,
		Args: []any{
			entry.ID, entry.Title, entry.Markdown, entry.DiaryDateKey.String(),
			formatUTC(entry.CreatedAt), formatUTC(entry.UpdatedAt), deletedArg,
			string(tagsJSON), string(attsJSON), string(cardsJSON), locArg, weatherArg,
		},
	}, nil
}

func buildApplyChangeStatements(change Change, syncedAt time.Time) ([]sqlite.Statement, *DiaryEntryPayload, error) {
	entityID := strings.ToLower(change.EntityID)
	switch change.Operation {
	case OperationUpsert:
		payload, err := DecodeDiaryEntryPayload(change.Payload)
		if err != nil {
			return nil, nil, err
		}
		entry, err := EntryFromPayload(entityID, payload)
		if err != nil {
			return nil, nil, err
		}
		ver := change.Version
		stmt, err := buildUpsertStatement(entry, &ver)
		if err != nil {
			return nil, nil, err
		}
		return []sqlite.Statement{stmt}, &payload, nil
	case OperationDelete:
		ts := formatUTC(syncedAt)
		return []sqlite.Statement{
			{
				SQL:  `UPDATE diary_entries SET deletedAt = ?, updatedAt = ?, syncVersion = ? WHERE id = ?`,
				Args: []any{ts, ts, change.Version, entityID},
			},
		}, nil, nil
	default:
		return nil, nil, fmt.Errorf("%w: operation %q", ErrMalformed, change.Operation)
	}
}

func scanEntry(row []any) (Entry, error) {
	if len(row) < 13 {
		return Entry{}, ErrUnreadableDB
	}
	id, _ := row[0].(string)
	title, _ := row[1].(string)
	markdown, _ := row[2].(string)
	dateRaw, _ := row[3].(string)
	createdRaw, _ := row[4].(string)
	updatedRaw, _ := row[5].(string)
	tagsRaw, _ := row[7].(string)
	attsRaw, _ := row[8].(string)
	cardsRaw, _ := row[9].(string)
	syncVer, _ := row[12].(int64)

	key, err := ParseDateKey(dateRaw)
	if err != nil {
		return Entry{}, ErrUnreadableDB
	}
	createdAt, err := parseUTC(createdRaw)
	if err != nil {
		return Entry{}, ErrUnreadableDB
	}
	updatedAt, err := parseUTC(updatedRaw)
	if err != nil {
		return Entry{}, ErrUnreadableDB
	}
	var deletedAt *time.Time
	if raw, ok := row[6].(string); ok && raw != "" {
		t, err := parseUTC(raw)
		if err != nil {
			return Entry{}, ErrUnreadableDB
		}
		deletedAt = &t
	}
	var tags []string
	if err := json.Unmarshal([]byte(tagsRaw), &tags); err != nil {
		return Entry{}, ErrUnreadableDB
	}
	var atts []Attachment
	if err := json.Unmarshal([]byte(attsRaw), &atts); err != nil {
		return Entry{}, ErrUnreadableDB
	}
	safeAtts := make([]Attachment, 0, len(atts))
	for _, a := range atts {
		if IsSafeAttachmentFilename(a.Filename) {
			safeAtts = append(safeAtts, a)
		}
	}
	var cards []LinkCard
	if err := json.Unmarshal([]byte(cardsRaw), &cards); err != nil {
		return Entry{}, ErrUnreadableDB
	}
	safeCards := make([]LinkCard, 0, len(cards))
	for _, c := range cards {
		if clean, ok := ValidateWebURL(c.URL); ok {
			c.URL = clean
			safeCards = append(safeCards, c)
		}
	}
	var loc *LocationSnapshot
	if raw, ok := row[10].(string); ok && raw != "" {
		var decoded LocationSnapshot
		if json.Unmarshal([]byte(raw), &decoded) == nil && strings.TrimSpace(decoded.Place) != "" {
			loc = &decoded
		}
	}
	var weather *WeatherSnapshot
	if raw, ok := row[11].(string); ok && raw != "" {
		var decoded WeatherSnapshot
		if json.Unmarshal([]byte(raw), &decoded) == nil && strings.TrimSpace(decoded.Description) != "" {
			weather = &decoded
		}
	}
	return Entry{
		ID:           strings.ToLower(id),
		Title:        title,
		Markdown:     markdown,
		DiaryDateKey: key,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		DeletedAt:    deletedAt,
		Tags:         nonNilStrings(tags),
		Attachments:  safeAtts,
		LinkCards:    safeCards,
		Location:     loc,
		Weather:      weather,
		SyncVersion:  syncVer,
	}, nil
}

func decodeOutboxRows(rows sqlite.Rows) ([]OutboxRow, error) {
	out := make([]OutboxRow, 0, len(rows.Values))
	for _, r := range rows.Values {
		if len(r) < 9 {
			return nil, ErrUnreadableDB
		}
		seq, ok1 := r[0].(int64)
		mutID, _ := r[1].(string)
		entityID, _ := r[2].(string)
		op, _ := r[3].(string)
		createdRaw, _ := r[4].(string)
		baseVer, ok2 := r[5].(int64)
		createdAt, err := parseUTC(createdRaw)
		if !ok1 || !ok2 || !IsID(strings.ToLower(mutID)) || !IsID(strings.ToLower(entityID)) || err != nil {
			return nil, ErrUnreadableDB
		}
		var payload *string
		if s, ok := r[6].(string); ok {
			payload = &s
		}
		var sentAt *time.Time
		if s, ok := r[7].(string); ok && s != "" {
			t, err := parseUTC(s)
			if err != nil {
				return nil, ErrUnreadableDB
			}
			sentAt = &t
		}
		var conflictAt *time.Time
		if s, ok := r[8].(string); ok && s != "" {
			t, err := parseUTC(s)
			if err != nil {
				return nil, ErrUnreadableDB
			}
			conflictAt = &t
		}
		out = append(out, OutboxRow{
			Seq:         seq,
			MutationID:  strings.ToLower(mutID),
			EntityID:    strings.ToLower(entityID),
			Operation:   op,
			CreatedAt:   createdAt,
			BaseVersion: baseVer,
			Payload:     payload,
			SentAt:      sentAt,
			ConflictAt:  conflictAt,
		})
	}
	return out, nil
}

func encodeOutboxPayload(entry Entry) (string, error) {
	payload, err := EntryToPayload(entry)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func formatUTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func parseUTC(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilAttachments(a []Attachment) []Attachment {
	if a == nil {
		return []Attachment{}
	}
	return a
}

func nonNilLinkCards(c []LinkCard) []LinkCard {
	if c == nil {
		return []LinkCard{}
	}
	return c
}
