package panel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

type memorySecretStore struct {
	mu   sync.Mutex
	data map[string]string
}

func (m *memorySecretStore) Unlock(context.Context, string) error { return nil }
func (m *memorySecretStore) Lock()                                {}
func (m *memorySecretStore) Unlocked() bool                       { return true }
func (m *memorySecretStore) Get(_ context.Context, key string) (domain.Secret, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.data[key]
	if !ok {
		return domain.Secret{}, domain.ErrSecretNotFound
	}
	return domain.Secret{Name: key, Value: []byte(v)}, nil
}

func (m *memorySecretStore) Put(_ context.Context, key string, value []byte, _ domain.SecretMeta) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		m.data = map[string]string{}
	}
	m.data[key] = string(value)
	return nil
}

func (m *memorySecretStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *memorySecretStore) List(_ context.Context) ([]string, error) { return nil, nil }
func (m *memorySecretStore) Meta(_ context.Context, _ string) (domain.SecretMeta, error) {
	return domain.SecretMeta{}, domain.ErrSecretNotFound
}

type stubProvider struct {
	id   string
	snap domain.Snapshot
}

func (s *stubProvider) ID() string { return s.id }

func (s *stubProvider) Descriptor() domain.ProviderDescriptor {
	return domain.ProviderDescriptor{
		ID:                s.id,
		DisplayName:       s.id,
		CredentialKeys:    []string{"sync"},
		DocsURL:           "https://example.invalid",
		Endpoint:          "https://example.invalid",
		MinRefreshSeconds: 60,
	}
}
func (s *stubProvider) Fetch(_ context.Context, _ domain.Credentials) (domain.FetchResult, error) {
	return domain.FetchResult{ProviderID: s.id}, nil
}

type stubAdapter struct {
	id   string
	snap domain.Snapshot
}

func (a *stubAdapter) ProviderID() string { return a.id }
func (a *stubAdapter) Normalize(_ domain.FetchResult, _ domain.Panel) (domain.Snapshot, error) {
	return a.snap, nil
}

func TestCloudSyncPushPullAndPreventBlankOrStaleOverwrite(t *testing.T) {
	panelID := "0198a1b2-0000-7000-8000-000000000004"
	tLocal := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	tOlder := tLocal.Add(-time.Hour)
	tNewer := tLocal.Add(time.Hour)

	var (
		mu       sync.Mutex
		putCount int
		remote   []wirePanelSnapshot
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer bkd_test_cred" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "PUT" && r.URL.Path == "/v1/snapshots/"+panelID:
			putCount++
			var req wireSnapshotPutRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "applied",
				"snapshot": wirePanelSnapshot{
					PanelID:      panelID,
					ProviderID:   req.ProviderID,
					ObservedAt:   req.ObservedAt,
					Status:       req.Status,
					Observations: req.Observations,
				},
			})
		case r.Method == "GET" && r.URL.Path == "/v1/snapshots":
			_ = json.NewEncoder(w).Encode(wireSnapshotsResponse{Snapshots: remote})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	secrets := &memorySecretStore{data: map[string]string{syncDeviceCredentialKey: "bkd_test_cred"}}
	client := httpc.New(httpc.Options{HTTPClient: srv.Client()})
	syncClient := NewCloudSync(func() (string, bool) { return srv.URL, true }, secrets, client)

	// 1. 空白或 error 快照不会被推送
	if err := syncClient.PushSnapshot(context.Background(), domain.Snapshot{PanelID: panelID, ProviderID: "smartenergy", ObservedAt: tLocal, Status: domain.StatusOK}); err != nil {
		t.Fatalf("empty push err: %v", err)
	}
	if err := syncClient.PushSnapshot(context.Background(), domain.Snapshot{
		PanelID: panelID, ProviderID: "smartenergy", ObservedAt: tLocal, Status: domain.StatusError,
		Observations: []domain.Observation{{MetricKey: "remainingKwhHundredths", Value: domain.NumberValue(0), ObservedAt: tLocal}},
	}); err != nil {
		t.Fatalf("error push err: %v", err)
	}
	mu.Lock()
	if putCount != 0 {
		t.Fatalf("blank/error snapshots must not trigger PUT, got %d", putCount)
	}
	mu.Unlock()

	// 2. 构建 Panels（含本地缓存与历史账本）
	localSnap := domain.Snapshot{
		PanelID:    panelID,
		ProviderID: "smartenergy",
		ObservedAt: tLocal,
		Status:     domain.StatusOK,
		Observations: []domain.Observation{
			{MetricKey: "remainingKwhHundredths", Value: domain.NumberValue(4250), ObservedAt: tLocal},
		},
	}
	reg := NewRegistry()
	_ = reg.Register(&stubProvider{id: "smartenergy", snap: localSnap}, &stubAdapter{id: "smartenergy", snap: localSnap})
	panels, err := NewPanels(reg, secrets, nil, nil, []PanelDef{{
		Panel: domain.Panel{
			ID: panelID, Kind: domain.PanelKindProvider, Title: "智慧用电", ProviderID: "smartenergy",
			MetricKeys: []string{"remainingKwhHundredths"}, Enabled: true,
		},
		Metrics: []domain.Metric{{
			Key: "remainingKwhHundredths", Label: "剩余电量", Unit: domain.UnitCount, ValueType: domain.ValueTypeNumber, Precision: 2, Comparison: domain.ComparisonHigherIsBetter,
		}},
		RemoteOnly: true,
	}})
	if err != nil {
		t.Fatalf("new panels: %v", err)
	}
	dir := t.TempDir()
	history := NewHistoryStore(filepath.Join(dir, HistoryFileName))
	panels.SetCache(NewCache(filepath.Join(dir, CacheFileName)))
	panels.SetHistory(history)
	panels.SetCloudSync(syncClient)

	// 先合入 tLocal (4250)
	if n := panels.MergeRemoteSnapshots([]domain.Snapshot{localSnap}); n != 1 {
		t.Fatalf("want 1 updated, got %d", n)
	}

	// 3. 远端返回空列表或更旧快照，不得覆盖或清空本地 4250
	mu.Lock()
	remote = nil
	mu.Unlock()
	if n, err := panels.SyncRemote(context.Background()); err != nil || n != 0 {
		t.Fatalf("empty remote sync: n=%d err=%v", n, err)
	}
	oldVal := int64(9999)
	mu.Lock()
	remote = []wirePanelSnapshot{{
		PanelID: panelID, ProviderID: "smartenergy", ObservedAt: tOlder, Status: "ok",
		Observations: []wireSnapshotObservation{{MetricKey: "remainingKwhHundredths", Kind: "number", Number: &oldVal, ObservedAt: tOlder}},
	}}
	mu.Unlock()
	if n, err := panels.SyncRemote(context.Background()); err != nil || n != 0 {
		t.Fatalf("stale remote sync should not overwrite: n=%d err=%v", n, err)
	}
	if v, _ := panels.View(panelID).Snapshot.Observation("remainingKwhHundredths"); func() int64 { n, _ := v.Value.Number(); return n }() != 4250 {
		t.Fatalf("local snapshot was overwritten by stale remote")
	}

	// 4. 远端返回更新快照 tNewer (4100) → 合入并更新当前缓存，且历史账本保留全部三条（tOlder, tLocal, tNewer）
	newVal := int64(4100)
	mu.Lock()
	remote = []wirePanelSnapshot{{
		PanelID: panelID, ProviderID: "smartenergy", ObservedAt: tNewer, Status: "ok",
		Observations: []wireSnapshotObservation{{MetricKey: "remainingKwhHundredths", Kind: "number", Number: &newVal, ObservedAt: tNewer}},
	}}
	mu.Unlock()
	if n, err := panels.SyncRemote(context.Background()); err != nil || n != 1 {
		t.Fatalf("newer remote sync: n=%d err=%v", n, err)
	}
	if v, _ := panels.View(panelID).Snapshot.Observation("remainingKwhHundredths"); func() int64 { n, _ := v.Value.Number(); return n }() != 4100 {
		t.Fatalf("expected updated value 4100")
	}
	recs, err := history.Records(panelID)
	if err != nil || len(recs) != 3 {
		t.Fatalf("want 3 history records preserved, got %d (err=%v)", len(recs), err)
	}
}
