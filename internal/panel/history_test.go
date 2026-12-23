package panel

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
)

func testQuotaSnapshot(panelID string, at time.Time, pct int64) domain.Snapshot {
	return domain.Snapshot{
		PanelID:    panelID,
		ProviderID: "antigravity",
		ObservedAt: at,
		Status:     domain.StatusOK,
		Observations: []domain.Observation{
			{MetricKey: "remainingPercent", Value: domain.NumberValue(pct), ObservedAt: at},
		},
	}
}

func TestHistoryStoreAppendsDistinctReadingsNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	store := NewHistoryStore(filepath.Join(dir, HistoryFileName))
	panelID := "0198a1b2-0000-7000-8000-000000000005"

	t1 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 23, 10, 15, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 23, 10, 30, 0, 0, time.UTC)

	if err := store.Record(testQuotaSnapshot(panelID, t1, 80)); err != nil {
		t.Fatalf("record t1: %v", err)
	}
	if err := store.Record(testQuotaSnapshot(panelID, t2, 65)); err != nil {
		t.Fatalf("record t2: %v", err)
	}
	if err := store.Record(testQuotaSnapshot(panelID, t3, 50)); err != nil {
		t.Fatalf("record t3: %v", err)
	}
	// 相同时间戳幂等去重
	if err := store.Record(testQuotaSnapshot(panelID, t2, 99)); err != nil {
		t.Fatalf("record duplicate t2: %v", err)
	}

	records, err := store.Records(panelID)
	if err != nil {
		t.Fatalf("records: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("want 3 distinct records, got %d", len(records))
	}
	if records[0].Observations[0].Number != 80 || records[1].Observations[0].Number != 65 || records[2].Observations[0].Number != 50 {
		t.Fatalf("unexpected history values: %+v", records)
	}
}

func TestHistoryStoreCoalescesIdenticalReadingsWithinHourAndRejectsBlank(t *testing.T) {
	dir := t.TempDir()
	store := NewHistoryStore(filepath.Join(dir, HistoryFileName))
	panelID := "0198a1b2-0000-7000-8000-000000000005"

	t1 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 23, 10, 10, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 23, 10, 20, 0, 0, time.UTC)
	t4 := time.Date(2026, 12, 23, 11, 5, 0, 0, time.UTC)

	_ = store.Record(testQuotaSnapshot(panelID, t1, 70))
	_ = store.Record(testQuotaSnapshot(panelID, t2, 70))
	_ = store.Record(testQuotaSnapshot(panelID, t3, 70))
	_ = store.Record(testQuotaSnapshot(panelID, t4, 70))

	// 空 observations 与 error 快照不得写入
	_ = store.Record(domain.Snapshot{PanelID: panelID, ProviderID: "antigravity", ObservedAt: t4.Add(time.Minute), Status: domain.StatusOK})
	_ = store.Record(domain.Snapshot{
		PanelID: panelID, ProviderID: "antigravity", ObservedAt: t4.Add(2 * time.Minute), Status: domain.StatusError,
		Observations: []domain.Observation{{MetricKey: "remainingPercent", Value: domain.NumberValue(0), ObservedAt: t4}},
	})

	records, err := store.Records(panelID)
	if err != nil {
		t.Fatalf("records: %v", err)
	}
	// 10 点同值三条合并为首尾两条（10:00, 10:20），11 点新增一条（11:05）→ 共 3 条
	if len(records) != 3 {
		t.Fatalf("want 3 records after same-hour coalescing, got %d", len(records))
	}
	if !records[0].ObservedAt.Equal(t1) || !records[1].ObservedAt.Equal(t3) || !records[2].ObservedAt.Equal(t4) {
		t.Fatalf("unexpected timestamps: %v, %v, %v", records[0].ObservedAt, records[1].ObservedAt, records[2].ObservedAt)
	}
}

func TestHistoryStoreDoesNotOverwriteCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, HistoryFileName)
	raw := []byte(`{"version":99,"records":[]}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewHistoryStore(path)
	err := store.Record(testQuotaSnapshot("0198a1b2-0000-7000-8000-000000000005", time.Now().UTC(), 50))
	if err == nil {
		t.Fatal("expected error for unsupported history version")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(raw) {
		t.Fatalf("corrupt/future history file was overwritten: %s", after)
	}
}
