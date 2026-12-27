package playtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

type memSecrets struct {
	cred string
}

func (m memSecrets) Unlock(context.Context, string) error { return nil }
func (m memSecrets) Lock()                                {}
func (m memSecrets) Unlocked() bool                       { return true }
func (m memSecrets) Get(_ context.Context, key string) (domain.Secret, error) {
	if key == syncDeviceCredentialKey && m.cred != "" {
		return domain.Secret{Name: key, Value: []byte(m.cred)}, nil
	}
	return domain.Secret{}, domain.ErrSecretNotFound
}
func (m memSecrets) Put(context.Context, string, []byte, domain.SecretMeta) error { return nil }
func (m memSecrets) Delete(context.Context, string) error                         { return nil }
func (m memSecrets) List(context.Context) ([]string, error)                       { return nil, nil }
func (m memSecrets) Meta(context.Context, string) (domain.SecretMeta, error) {
	return domain.SecretMeta{}, domain.ErrSecretNotFound
}

func TestPlaytimeCloudSyncPushesCompletedOnlyAndMergesRemoteWithoutWiping(t *testing.T) {
	t0 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	localDoneID := "0198b000-0000-7000-8000-000000000101"
	localOpenID := "0198b000-0000-7000-8000-000000000102"
	localZeroID := "0198b000-0000-7000-8000-000000000103"
	remoteDoneID := "0198b000-0000-7000-8000-000000000201"

	dir := t.TempDir()
	store := NewStore(dir)
	defer store.Close()
	tracker := &Tracker{}
	tracker.Restore([]Session{
		{ID: localDoneID, AppID: "1172470", Name: "Apex Legends", StartedAt: t0, EndedAt: t0.Add(time.Hour), LastSeenAt: t0.Add(time.Hour), Devices: "dualsense"},
		{ID: localOpenID, AppID: "570", Name: "Dota 2", StartedAt: t0.Add(2 * time.Hour), LastSeenAt: t0.Add(2*time.Hour + time.Minute)},
		{ID: localZeroID, AppID: "730", Name: "CS2", StartedAt: t0.Add(3 * time.Hour), EndedAt: t0.Add(3 * time.Hour), LastSeenAt: t0.Add(3 * time.Hour)},
	})
	if err := store.Save(tracker.Sessions()); err != nil {
		t.Fatal(err)
	}
	rec := &Recorder{tracker: tracker, store: store, covers: newCovers(dir), section: NewSection()}

	var (
		mu         sync.Mutex
		pushedMuts []wireMutation
		pullResp   wirePullResponse
	)
	remotePayload, _ := json.Marshal(wirePlaytimePayload{
		AppID:           "1245620",
		Name:            "ELDEN RING",
		StartedAt:       t0.Add(-2 * time.Hour),
		EndedAt:         t0.Add(-time.Hour),
		DurationSeconds: 3600,
		Devices:         "xbox",
	})
	pullResp = wirePullResponse{
		Changes: []wireChange{
			{Cursor: "c-10", EntityType: syncEntityPlaytimeSession, EntityID: remoteDoneID, Version: 1, Operation: "upsert", Payload: remotePayload},
			// 远端 delete 不得删除本地已有会话
			{Cursor: "c-11", EntityType: syncEntityPlaytimeSession, EntityID: localDoneID, Version: 2, Operation: "delete"},
		},
		NextCursor: "c-11",
		HasMore:    false,
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/sync/push":
			var req wirePushRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pushedMuts = append(pushedMuts, req.Mutations...)
			results := make([]wirePushResult, 0, len(req.Mutations))
			for _, m := range req.Mutations {
				results = append(results, wirePushResult{MutationID: m.MutationID, Status: "applied"})
			}
			_ = json.NewEncoder(w).Encode(wirePushResponse{Results: results})
		case r.Method == "GET" && r.URL.Path == "/v1/sync/pull":
			if r.URL.Query().Get("entityType") != syncEntityPlaytimeSession {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(pullResp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := httpc.New(httpc.Options{HTTPClient: srv.Client()})
	syncer := NewCloudSync(filepath.Join(dir, SyncStateFileName), func() (string, bool) { return srv.URL, true }, memSecrets{cred: "bkd_ok"}, client)

	pushed, pulled, err := syncer.SyncNow(context.Background(), rec)
	if err != nil {
		t.Fatalf("SyncNow: %v", err)
	}
	if pushed != 1 {
		t.Fatalf("want 1 completed session pushed (open & zero skipped), got %d", pushed)
	}
	if pulled != 1 {
		t.Fatalf("want 1 remote session merged, got %d", pulled)
	}
	mu.Lock()
	if len(pushedMuts) != 1 || pushedMuts[0].EntityID != localDoneID {
		t.Fatalf("unexpected pushed mutations: %+v", pushedMuts)
	}
	mu.Unlock()

	// 本地原有 3 条全部保留 + 远端合并 1 条 = 4 条（远端 delete 不删本地）
	sessions := rec.Sessions()
	if len(sessions) != 4 {
		t.Fatalf("want 4 sessions after merge, got %d", len(sessions))
	}

	// 二次同步不应重复推送已上传的会话
	mu.Lock()
	pullResp = wirePullResponse{Changes: []wireChange{}, NextCursor: "c-11", HasMore: false}
	mu.Unlock()
	pushed2, pulled2, err := syncer.SyncNow(context.Background(), rec)
	if err != nil || pushed2 != 0 || pulled2 != 0 {
		t.Fatalf("second sync should be no-op: pushed=%d pulled=%d err=%v", pushed2, pulled2, err)
	}
	if len(rec.Sessions()) != 4 {
		t.Fatalf("empty pull must not clear local sessions")
	}
}

func TestPlaytimeCloudSyncBatchesAndPersistsProgressOnPartialFailure(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	store := NewStore(dir)
	defer store.Close()

	sessions := make([]Session, 0, 25)
	for i := range 25 {
		start := t0.Add(time.Duration(i*2) * time.Hour)
		end := start.Add(45 * time.Minute)
		sessions = append(sessions, Session{
			ID:         fmt.Sprintf("0198b000-0000-7000-8000-%012d", i+1),
			AppID:      "1145350",
			Name:       "Hades II",
			StartedAt:  start,
			EndedAt:    end,
			LastSeenAt: end,
		})
	}
	tracker := &Tracker{}
	tracker.Restore(sessions)
	if err := store.Save(tracker.Sessions()); err != nil {
		t.Fatal(err)
	}
	rec := &Recorder{tracker: tracker, store: store, covers: newCovers(dir), section: NewSection()}

	var (
		mu         sync.Mutex
		batchSizes []int
		pushCalls  int
		failSecond = true
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/sync/push":
			pushCalls++
			var req wirePushRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			batchSizes = append(batchSizes, len(req.Mutations))
			if failSecond && pushCalls == 2 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":{"code":"unavailable","message":"secret-internal-detail","retryable":true}}`))
				return
			}
			results := make([]wirePushResult, 0, len(req.Mutations))
			for _, m := range req.Mutations {
				results = append(results, wirePushResult{MutationID: m.MutationID, Status: "applied"})
			}
			_ = json.NewEncoder(w).Encode(wirePushResponse{Results: results})
		case r.Method == "GET" && r.URL.Path == "/v1/sync/pull":
			_ = json.NewEncoder(w).Encode(wirePullResponse{Changes: []wireChange{}, NextCursor: "c-25", HasMore: false})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	statePath := filepath.Join(dir, SyncStateFileName)
	client := httpc.New(httpc.Options{HTTPClient: srv.Client()})
	syncer := NewCloudSync(statePath, func() (string, bool) { return srv.URL, true }, memSecrets{cred: "bkd_ok"}, client)

	// 第一次同步：第 1 批（10 条）成功并落盘，第 2 批模拟 503 失败。
	pushed1, pulled1, err1 := syncer.SyncNow(context.Background(), rec)
	if err1 == nil {
		t.Fatal("expected batch 2 push failure")
	}
	if !strings.Contains(err1.Error(), "HTTP 503 (unavailable)") || strings.Contains(err1.Error(), "secret-internal-detail") {
		t.Fatalf("unexpected error format: %v", err1)
	}
	if pushed1 != syncPushBatchSize || pulled1 != 0 {
		t.Fatalf("want %d pushed before failure, got pushed=%d pulled=%d", syncPushBatchSize, pushed1, pulled1)
	}

	// 模拟重建实例重试：必须从磁盘恢复前 10 条已推送状态，仅补发剩余 15 条（10 + 5）。
	mu.Lock()
	failSecond = false
	batchSizes = nil
	mu.Unlock()

	syncer2 := NewCloudSync(statePath, func() (string, bool) { return srv.URL, true }, memSecrets{cred: "bkd_ok"}, client)
	pushed2, pulled2, err2 := syncer2.SyncNow(context.Background(), rec)
	if err2 != nil {
		t.Fatalf("retry SyncNow failed: %v", err2)
	}
	if pushed2 != 15 || pulled2 != 0 {
		t.Fatalf("want remaining 15 pushed on retry, got pushed=%d pulled=%d", pushed2, pulled2)
	}
	mu.Lock()
	gotSizes := append([]int(nil), batchSizes...)
	mu.Unlock()
	if len(gotSizes) != 2 || gotSizes[0] != 10 || gotSizes[1] != 5 {
		t.Fatalf("retry batch sizes = %v, want [10 5]", gotSizes)
	}
}

func TestFormatSyncHTTPErrorOmitsRawBody(t *testing.T) {
	err := formatSyncHTTPError("playtime sync push", 502, []byte("<html>upstream secret body</html>"))
	if err.Error() != "playtime sync push: HTTP 502" {
		t.Fatalf("unexpected error: %v", err)
	}
}
