package translate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/atomicfile"
)

const (
	// QRHistoryFileName 是二维码识别记录文档文件名，与 Apple 端使用同一 version 1 结构。
	QRHistoryFileName = "qr-decodes.json"

	qrDocumentVersion = 1
)

var (
	// ErrQRHistoryUnreadable 表示二维码记录文件存在但无法解析或版本不受支持，绝不覆盖原文件。
	ErrQRHistoryUnreadable = errors.New("unreadable qr history file")
	// ErrQRHistoryMissing 表示要删除的二维码记录不存在或已删除。
	ErrQRHistoryMissing = errors.New("missing qr history entry")
)

// QREntry 是一条二维码识别记录，只保存解码文本与时间，不保存截图原图。
type QREntry struct {
	ID        string
	Text      string
	CreatedAt time.Time
	DecodedAt time.Time
	DeletedAt *time.Time
}

// QRHistoryStore 以原子 JSON 文件保存二维码识别记录；读取失败时拒绝覆盖原文件。
type QRHistoryStore struct {
	mu       sync.Mutex
	path     string
	clock    domain.Clock
	onChange func()
}

// NewQRHistoryStore 返回指定路径的二维码识别记录存储。
func NewQRHistoryStore(path string, clock domain.Clock) *QRHistoryStore {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	return &QRHistoryStore{path: path, clock: clock}
}

// SetOnChange 注册二维码记录变更回调，便于已打开的界面同步刷新。
func (s *QRHistoryStore) SetOnChange(fn func()) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

// List 返回所有未删除的二维码识别记录，按最近识别时间倒序排列。
func (s *QRHistoryStore) List() ([]QREntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := s.read()
	if err != nil {
		return nil, err
	}
	visible := make([]QREntry, 0, len(entries))
	for _, entry := range entries {
		if entry.DeletedAt == nil {
			visible = append(visible, entry)
		}
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if !visible[i].DecodedAt.Equal(visible[j].DecodedAt) {
			return visible[i].DecodedAt.After(visible[j].DecodedAt)
		}
		if !visible[i].CreatedAt.Equal(visible[j].CreatedAt) {
			return visible[i].CreatedAt.After(visible[j].CreatedAt)
		}
		return visible[i].ID > visible[j].ID
	})
	return visible, nil
}

// Record 保存一次二维码识别文本。若已存在相同未删除文本，仅更新其 DecodedAt 而不重复新增。
func (s *QRHistoryStore) Record(text string) (QREntry, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return QREntry{}, fmt.Errorf("%w: qr text is empty", domain.ErrInvalidArgument)
	}

	s.mu.Lock()
	entries, err := s.read()
	if err != nil {
		s.mu.Unlock()
		return QREntry{}, err
	}
	now := s.clock.Now().UTC().Truncate(time.Second)

	var saved QREntry
	if idx := findActiveQRByText(entries, trimmed); idx >= 0 {
		entries[idx].DecodedAt = now
		saved = entries[idx]
	} else {
		id, err := domain.NewIDAt(now)
		if err != nil {
			s.mu.Unlock()
			return QREntry{}, err
		}
		saved = QREntry{
			ID:        id,
			Text:      trimmed,
			CreatedAt: now,
			DecodedAt: now,
		}
		entries = append(entries, saved)
	}

	if err := s.write(entries); err != nil {
		s.mu.Unlock()
		return QREntry{}, err
	}
	notify := s.onChange
	s.mu.Unlock()

	if notify != nil {
		notify()
	}
	return saved, nil
}

// Delete 软删除指定二维码记录。
func (s *QRHistoryStore) Delete(id string) error {
	s.mu.Lock()
	entries, err := s.read()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	index := findActiveQRByID(entries, id)
	if index < 0 {
		s.mu.Unlock()
		return ErrQRHistoryMissing
	}
	now := s.clock.Now().UTC().Truncate(time.Second)
	entries[index].DeletedAt = &now
	if err := s.write(entries); err != nil {
		s.mu.Unlock()
		return err
	}
	notify := s.onChange
	s.mu.Unlock()

	if notify != nil {
		notify()
	}
	return nil
}

// Clear 软删除所有未删除的二维码记录。
func (s *QRHistoryStore) Clear() error {
	s.mu.Lock()
	entries, err := s.read()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	now := s.clock.Now().UTC().Truncate(time.Second)
	changed := false
	for i := range entries {
		if entries[i].DeletedAt == nil {
			deleted := now
			entries[i].DeletedAt = &deleted
			changed = true
		}
	}
	if !changed {
		s.mu.Unlock()
		return nil
	}
	if err := s.write(entries); err != nil {
		s.mu.Unlock()
		return err
	}
	notify := s.onChange
	s.mu.Unlock()

	if notify != nil {
		notify()
	}
	return nil
}

func findActiveQRByText(entries []QREntry, text string) int {
	for i, entry := range entries {
		if entry.DeletedAt == nil && entry.Text == text {
			return i
		}
	}
	return -1
}

func findActiveQRByID(entries []QREntry, id string) int {
	for i, entry := range entries {
		if entry.DeletedAt == nil && strings.EqualFold(entry.ID, id) {
			return i
		}
	}
	return -1
}

type qrDocument struct {
	Version int           `json:"version"`
	Entries []qrFileEntry `json:"entries"`
}

type qrFileEntry struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	CreatedAt utcTime  `json:"createdAt"`
	DecodedAt utcTime  `json:"decodedAt"`
	DeletedAt *utcTime `json:"deletedAt,omitempty"`
}

func (s *QRHistoryStore) read() ([]QREntry, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrQRHistoryUnreadable, err)
	}
	var doc qrDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrQRHistoryUnreadable, err)
	}
	if doc.Version != qrDocumentVersion {
		return nil, fmt.Errorf("%w: version %d", ErrQRHistoryUnreadable, doc.Version)
	}
	seen := make(map[string]struct{}, len(doc.Entries))
	entries := make([]QREntry, 0, len(doc.Entries))
	for _, raw := range doc.Entries {
		entry, err := raw.toEntry()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrQRHistoryUnreadable, err)
		}
		key := strings.ToLower(entry.ID)
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%w: duplicate id", ErrQRHistoryUnreadable)
		}
		seen[key] = struct{}{}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (raw qrFileEntry) toEntry() (QREntry, error) {
	if !validUUID(raw.ID) {
		return QREntry{}, fmt.Errorf("id")
	}
	text := strings.TrimSpace(raw.Text)
	if text == "" {
		return QREntry{}, fmt.Errorf("empty")
	}
	created := time.Time(raw.CreatedAt)
	decoded := time.Time(raw.DecodedAt)
	if created.IsZero() || decoded.IsZero() {
		return QREntry{}, fmt.Errorf("time")
	}
	entry := QREntry{
		ID:        raw.ID,
		Text:      text,
		CreatedAt: created,
		DecodedAt: decoded,
	}
	if raw.DeletedAt != nil {
		deleted := time.Time(*raw.DeletedAt)
		if deleted.IsZero() {
			return QREntry{}, fmt.Errorf("deleted")
		}
		entry.DeletedAt = &deleted
	}
	return entry, nil
}

func (s *QRHistoryStore) write(entries []QREntry) error {
	raw := make([]qrFileEntry, 0, len(entries))
	for _, entry := range entries {
		item := qrFileEntry{
			ID:        entry.ID,
			Text:      entry.Text,
			CreatedAt: utcTime(entry.CreatedAt),
			DecodedAt: utcTime(entry.DecodedAt),
		}
		if entry.DeletedAt != nil {
			deleted := utcTime(*entry.DeletedAt)
			item.DeletedAt = &deleted
		}
		raw = append(raw, item)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(qrDocument{Version: qrDocumentVersion, Entries: raw}); err != nil {
		return err
	}
	if err := atomicfile.Write(s.path, buf.Bytes()); err != nil {
		return fmt.Errorf("write qr history: %w", err)
	}
	return nil
}
