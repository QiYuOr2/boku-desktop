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
	// HistoryFileName 是桌面端翻译历史文档文件名，位于用户数据目录下。
	HistoryFileName = "translation_history.json"

	historyDocumentVersion = 1
)

// HistoryKind 区分文本划词翻译与截图翻译。
type HistoryKind string

const (
	HistoryKindText  HistoryKind = "text"
	HistoryKindImage HistoryKind = "image"
)

func (k HistoryKind) valid() bool {
	return k == HistoryKindText || k == HistoryKindImage
}

var (
	// ErrHistoryUnreadable 表示翻译历史文件存在但无法解析或版本不受支持，绝不覆盖原文件。
	ErrHistoryUnreadable = errors.New("unreadable translation history file")
	// ErrHistoryMissing 表示要操作的记录不存在或已删除。
	ErrHistoryMissing = errors.New("missing translation history entry")
)

// HistoryEntry 是一条翻译历史记录。不保存截图原始字节。
type HistoryEntry struct {
	ID             string
	Kind           HistoryKind
	SourceText     string
	TranslatedText string
	SourceLang     domain.Language
	TargetLang     domain.Language
	ProviderID     string
	ProviderName   string
	Note           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

// HistoryStore 以原子 JSON 文件保存翻译历史；读取失败时拒绝覆盖原文件。
type HistoryStore struct {
	mu       sync.Mutex
	path     string
	clock    domain.Clock
	onChange func()
}

// NewHistoryStore 返回指定路径的翻译历史存储。
func NewHistoryStore(path string, clock domain.Clock) *HistoryStore {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	return &HistoryStore{path: path, clock: clock}
}

// SetOnChange 注册历史变更回调，便于已打开的界面同步刷新。
func (s *HistoryStore) SetOnChange(fn func()) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

// List 返回所有未删除的翻译历史，按创建时间倒序排列。
func (s *HistoryStore) List() ([]HistoryEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := s.read()
	if err != nil {
		return nil, err
	}
	visible := make([]HistoryEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.DeletedAt == nil {
			visible = append(visible, entry)
		}
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if !visible[i].CreatedAt.Equal(visible[j].CreatedAt) {
			return visible[i].CreatedAt.After(visible[j].CreatedAt)
		}
		return visible[i].ID > visible[j].ID
	})
	return visible, nil
}

// Record 保存一次成功的翻译结果。原文或译文为空时返回 ErrInvalidArgument。
func (s *HistoryStore) Record(kind HistoryKind, result Result) (HistoryEntry, error) {
	if !kind.valid() {
		return HistoryEntry{}, fmt.Errorf("%w: invalid translation history kind %q", domain.ErrInvalidArgument, kind)
	}
	source := strings.TrimSpace(result.SourceText)
	translated := strings.TrimSpace(result.TranslatedText)
	if source == "" || translated == "" {
		return HistoryEntry{}, fmt.Errorf("%w: translation history requires source and translated text", domain.ErrInvalidArgument)
	}

	s.mu.Lock()
	entries, err := s.read()
	if err != nil {
		s.mu.Unlock()
		return HistoryEntry{}, err
	}
	now := s.clock.Now().UTC().Truncate(time.Second)
	if !result.At.IsZero() {
		now = result.At.UTC().Truncate(time.Second)
	}
	id, err := domain.NewIDAt(now)
	if err != nil {
		s.mu.Unlock()
		return HistoryEntry{}, err
	}
	entry := HistoryEntry{
		ID:             id,
		Kind:           kind,
		SourceText:     source,
		TranslatedText: translated,
		SourceLang:     result.SourceLang,
		TargetLang:     result.TargetLang,
		ProviderID:     strings.TrimSpace(result.ProviderID),
		ProviderName:   strings.TrimSpace(result.ProviderName),
		Note:           strings.TrimSpace(result.Note),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	entries = append(entries, entry)
	if err := s.write(entries); err != nil {
		s.mu.Unlock()
		return HistoryEntry{}, err
	}
	notify := s.onChange
	s.mu.Unlock()

	if notify != nil {
		notify()
	}
	return entry, nil
}

// Delete 软删除指定翻译历史条目。
func (s *HistoryStore) Delete(id string) error {
	s.mu.Lock()
	entries, err := s.read()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	index := findActiveHistory(entries, id)
	if index < 0 {
		s.mu.Unlock()
		return ErrHistoryMissing
	}
	now := s.clock.Now().UTC().Truncate(time.Second)
	entries[index].DeletedAt = &now
	entries[index].UpdatedAt = now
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

// Clear 软删除所有未删除的翻译历史条目。
func (s *HistoryStore) Clear() error {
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
			entries[i].UpdatedAt = now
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

func findActiveHistory(entries []HistoryEntry, id string) int {
	for i, entry := range entries {
		if entry.DeletedAt == nil && strings.EqualFold(entry.ID, id) {
			return i
		}
	}
	return -1
}

type historyDocument struct {
	Version int                `json:"version"`
	Entries []historyFileEntry `json:"entries"`
}

type historyFileEntry struct {
	ID             string          `json:"id"`
	Kind           HistoryKind     `json:"kind"`
	SourceText     string          `json:"sourceText"`
	TranslatedText string          `json:"translatedText"`
	SourceLang     domain.Language `json:"sourceLang,omitempty"`
	TargetLang     domain.Language `json:"targetLang,omitempty"`
	ProviderID     string          `json:"providerId,omitempty"`
	ProviderName   string          `json:"providerName,omitempty"`
	Note           string          `json:"note,omitempty"`
	CreatedAt      utcTime         `json:"createdAt"`
	UpdatedAt      utcTime         `json:"updatedAt"`
	DeletedAt      *utcTime        `json:"deletedAt,omitempty"`
}

type utcTime time.Time

func (t utcTime) MarshalJSON() ([]byte, error) {
	stamp := time.Time(t).UTC().Truncate(time.Second).Format(time.RFC3339)
	return []byte(`"` + stamp + `"`), nil
}

func (t *utcTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return fmt.Errorf("null time")
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return err
	}
	*t = utcTime(parsed.UTC())
	return nil
}

func (s *HistoryStore) read() ([]HistoryEntry, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrHistoryUnreadable, err)
	}
	var doc historyDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrHistoryUnreadable, err)
	}
	if doc.Version != historyDocumentVersion {
		return nil, fmt.Errorf("%w: version %d", ErrHistoryUnreadable, doc.Version)
	}
	seen := make(map[string]struct{}, len(doc.Entries))
	entries := make([]HistoryEntry, 0, len(doc.Entries))
	for _, raw := range doc.Entries {
		entry, err := raw.toEntry()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrHistoryUnreadable, err)
		}
		key := strings.ToLower(entry.ID)
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%w: duplicate id", ErrHistoryUnreadable)
		}
		seen[key] = struct{}{}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (raw historyFileEntry) toEntry() (HistoryEntry, error) {
	if !validUUID(raw.ID) {
		return HistoryEntry{}, fmt.Errorf("id")
	}
	kind := raw.Kind
	if kind == "" {
		kind = HistoryKindText
	}
	if !kind.valid() {
		return HistoryEntry{}, fmt.Errorf("kind")
	}
	source := strings.TrimSpace(raw.SourceText)
	translated := strings.TrimSpace(raw.TranslatedText)
	if source == "" || translated == "" {
		return HistoryEntry{}, fmt.Errorf("empty")
	}
	created := time.Time(raw.CreatedAt)
	updated := time.Time(raw.UpdatedAt)
	if created.IsZero() || updated.IsZero() {
		return HistoryEntry{}, fmt.Errorf("time")
	}
	entry := HistoryEntry{
		ID:             raw.ID,
		Kind:           kind,
		SourceText:     source,
		TranslatedText: translated,
		SourceLang:     raw.SourceLang,
		TargetLang:     raw.TargetLang,
		ProviderID:     strings.TrimSpace(raw.ProviderID),
		ProviderName:   strings.TrimSpace(raw.ProviderName),
		Note:           strings.TrimSpace(raw.Note),
		CreatedAt:      created,
		UpdatedAt:      updated,
	}
	if raw.DeletedAt != nil {
		deleted := time.Time(*raw.DeletedAt)
		if deleted.IsZero() {
			return HistoryEntry{}, fmt.Errorf("deleted")
		}
		entry.DeletedAt = &deleted
	}
	return entry, nil
}

func (s *HistoryStore) write(entries []HistoryEntry) error {
	raw := make([]historyFileEntry, 0, len(entries))
	for _, entry := range entries {
		item := historyFileEntry{
			ID:             entry.ID,
			Kind:           entry.Kind,
			SourceText:     entry.SourceText,
			TranslatedText: entry.TranslatedText,
			SourceLang:     entry.SourceLang,
			TargetLang:     entry.TargetLang,
			ProviderID:     entry.ProviderID,
			ProviderName:   entry.ProviderName,
			Note:           entry.Note,
			CreatedAt:      utcTime(entry.CreatedAt),
			UpdatedAt:      utcTime(entry.UpdatedAt),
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
	if err := enc.Encode(historyDocument{Version: historyDocumentVersion, Entries: raw}); err != nil {
		return err
	}
	if err := atomicfile.Write(s.path, buf.Bytes()); err != nil {
		return fmt.Errorf("write translation history: %w", err)
	}
	return nil
}

func validUUID(value string) bool {
	parts := strings.Split(value, "-")
	if len(parts) != 5 {
		return false
	}
	widths := []int{8, 4, 4, 4, 12}
	for i, part := range parts {
		if len(part) != widths[i] || strings.Trim(part, "0123456789abcdefABCDEF") != "" {
			return false
		}
	}
	return true
}
