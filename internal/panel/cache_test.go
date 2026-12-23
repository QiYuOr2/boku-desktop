package panel

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
)

func TestCacheRoundTripsPanelSnapshotsAndRestoresOnStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), CacheFileName)
	cache := NewCache(path)

	now := time.Date(2026, 12, 23, 13, 0, 0, 0, time.UTC)
	snap := domain.Snapshot{
		PanelID:    "0198a1b2-0000-7000-8000-000000000001",
		ProviderID: "deepseek",
		ObservedAt: now,
		Status:     domain.StatusOK,
		Currency:   "CNY",
		Message:    "ok",
		Observations: []domain.Observation{
			{MetricKey: "balanceMinor", Value: domain.NumberValue(1927), ObservedAt: now},
			{MetricKey: "windowSeconds", Value: domain.DurationValue(18000), ObservedAt: now},
			{MetricKey: "planName", Value: domain.TextValue("Pro"), ObservedAt: now},
		},
	}
	if err := cache.Save(map[string]cached{snap.PanelID: {snapshot: snap, fetchedAt: now}}); err != nil {
		t.Fatal(err)
	}
	loaded := cache.Load()
	entry, ok := loaded[snap.PanelID]
	if !ok {
		t.Fatalf("missing snapshot in loaded cache: %+v", loaded)
	}
	if entry.snapshot.Currency != "CNY" || !entry.fetchedAt.Equal(now) {
		t.Fatalf("entry = %+v", entry)
	}
	if obs, ok := entry.snapshot.Observation("balanceMinor"); !ok {
		t.Fatal("missing balanceMinor")
	} else if v, _ := obs.Value.Number(); v != 1927 {
		t.Fatalf("balanceMinor = %d, want 1927", v)
	}
	if obs, ok := entry.snapshot.Observation("windowSeconds"); !ok {
		t.Fatal("missing windowSeconds")
	} else if v, _ := obs.Value.DurationSeconds(); v != 18000 {
		t.Fatalf("windowSeconds = %d, want 18000", v)
	}
	if obs, ok := entry.snapshot.Observation("planName"); !ok {
		t.Fatal("missing planName")
	} else if v, _ := obs.Value.Text(); v != "Pro" {
		t.Fatalf("planName = %q, want Pro", v)
	}

	// 损坏文件和未知版本按缓存未命中处理，不报错。
	broken := filepath.Join(t.TempDir(), "broken.json")
	_ = os.WriteFile(broken, []byte("{bad"), 0o600)
	if got := NewCache(broken).Load(); got != nil {
		t.Fatalf("broken cache returned %+v", got)
	}
	future := filepath.Join(t.TempDir(), "future.json")
	_ = os.WriteFile(future, []byte(`{"version":99,"snapshots":{}}`), 0o600)
	if got := NewCache(future).Load(); got != nil {
		t.Fatalf("unknown version cache returned %+v", got)
	}
}

func TestPanelsPersistsAndRestoresSnapshotsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), CacheFileName)
	def := testDef()
	store := newMemoryStore()
	if err := store.Put(context.Background(), domain.CredentialKey("fake", "apiKey"), []byte("sk-test"), domain.SecretMeta{}); err != nil {
		t.Fatal(err)
	}
	provider := newFakeProvider()
	panels := newTestPanels(t, provider, store, def)
	now := time.Date(2026, 12, 23, 13, 0, 0, 0, time.UTC)
	panels.now = func() time.Time { return now }
	panels.SetCache(NewCache(path))

	if _, err := panels.Refresh(context.Background(), def.Panel.ID); err != nil {
		t.Fatalf("Refresh = %v", err)
	}
	if provider.count() != 1 {
		t.Fatalf("calls = %d, want 1", provider.count())
	}

	// 新建 Panels 实例并挂载同一个磁盘缓存：重启后第一帧即有快照，不显示空白 loading。
	provider2 := newFakeProvider()
	reloaded := newTestPanels(t, provider2, store, def)
	reloaded.now = func() time.Time { return now.Add(2 * time.Minute) }
	reloaded.SetCache(NewCache(path))

	view := reloaded.View(def.Panel.ID)
	if !view.HasSnapshot {
		t.Fatal("reloaded panel has no cached snapshot")
	}
	if provider2.count() != 0 {
		t.Fatalf("restoring cache triggered %d fetches, want 0", provider2.count())
	}
	if view.Stale {
		t.Fatal("snapshot within RefreshEvery should not be stale")
	}
}
