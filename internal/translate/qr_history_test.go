package translate

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
)

func TestQRHistoryStoreRecordDedupeDeleteClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), QRHistoryFileName)
	clock := &stepClock{now: time.Date(2026, 12, 3, 2, 10, 0, 0, time.UTC)}
	store := NewQRHistoryStore(path, clock)

	first, err := store.Record("https://example.com/a")
	if err != nil {
		t.Fatalf("Record first: %v", err)
	}
	second, err := store.Record("https://example.com/b")
	if err != nil {
		t.Fatalf("Record second: %v", err)
	}
	// 相同未删除文本再次识别：不新增，只刷新 DecodedAt 并置顶。
	updated, err := store.Record("  https://example.com/a  ")
	if err != nil {
		t.Fatalf("Record duplicate: %v", err)
	}
	if updated.ID != first.ID {
		t.Fatalf("duplicate created new id %s, want %s", updated.ID, first.ID)
	}
	if !updated.CreatedAt.Equal(first.CreatedAt) || !updated.DecodedAt.After(first.DecodedAt) {
		t.Fatalf("duplicate timestamps = created:%v decoded:%v, want created=%v decoded>%v", updated.CreatedAt, updated.DecodedAt, first.CreatedAt, first.DecodedAt)
	}

	got, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID {
		t.Fatalf("List = %+v, want [first, second]", got)
	}

	// 软删除后再识别相同文本：新建一条，不复活已删除记录。
	if err := store.Delete(first.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(first.ID); !errors.Is(err, ErrQRHistoryMissing) {
		t.Fatalf("second Delete error = %v, want ErrQRHistoryMissing", err)
	}
	reborn, err := store.Record("https://example.com/a")
	if err != nil {
		t.Fatalf("Record after delete: %v", err)
	}
	if reborn.ID == first.ID {
		t.Fatalf("re-recorded deleted text reused old id %s", first.ID)
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	got, err = store.List()
	if err != nil {
		t.Fatalf("List after clear: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("after clear len = %d, want 0", len(got))
	}
}

func TestQRHistoryStoreRejectsEmptyAndCorruptFile(t *testing.T) {
	dir := t.TempDir()
	store := NewQRHistoryStore(filepath.Join(dir, QRHistoryFileName), nil)
	if _, err := store.Record("   "); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("empty record error = %v, want ErrInvalidArgument", err)
	}

	badPath := filepath.Join(dir, "bad.json")
	raw := `{"version":99,"entries":[]}`
	if err := os.WriteFile(badPath, []byte(raw), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	badStore := NewQRHistoryStore(badPath, nil)
	if _, err := badStore.List(); !errors.Is(err, ErrQRHistoryUnreadable) {
		t.Errorf("List error = %v, want ErrQRHistoryUnreadable", err)
	}
	if _, err := badStore.Record("ok"); !errors.Is(err, ErrQRHistoryUnreadable) {
		t.Errorf("Record error = %v, want ErrQRHistoryUnreadable", err)
	}
	after, _ := os.ReadFile(badPath)
	if string(after) != raw {
		t.Errorf("corrupt file overwritten: got %q, want %q", string(after), raw)
	}
}
