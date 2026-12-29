package tokensci

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

type memSecrets struct {
	vals map[string][]byte
}

func newMemSecrets() *memSecrets { return &memSecrets{vals: map[string][]byte{}} }
func (m *memSecrets) Get(_ context.Context, key string) (domain.Secret, error) {
	v, ok := m.vals[key]
	if !ok {
		return domain.Secret{}, domain.ErrSecretNotFound
	}
	return domain.Secret{Name: key, Value: append([]byte(nil), v...)}, nil
}
func (m *memSecrets) Put(_ context.Context, key string, val []byte, _ domain.SecretMeta) error {
	m.vals[key] = append([]byte(nil), val...)
	return nil
}
func (m *memSecrets) Delete(_ context.Context, key string) error {
	if _, ok := m.vals[key]; !ok {
		return domain.ErrSecretNotFound
	}
	delete(m.vals, key)
	return nil
}
func (m *memSecrets) List(context.Context) ([]string, error) { return nil, nil }
func (m *memSecrets) Meta(context.Context, string) (domain.SecretMeta, error) {
	return domain.SecretMeta{}, nil
}
func (m *memSecrets) Unlock(context.Context, string) error { return nil }
func (m *memSecrets) Lock()                                {}
func (m *memSecrets) Unlocked() bool                       { return true }

func TestServiceRefreshAuthCacheAndErrors(t *testing.T) {
	okDaily := readFixture(t, "daily_ok.json")
	okModels := readFixture(t, "models_ok.json")
	var (
		mu      sync.Mutex
		gotAuth string
		status  = http.StatusOK
	)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("period") != "all" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		st := status
		mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/users/octocat/daily":
			w.WriteHeader(st)
			if st == http.StatusOK {
				_, _ = w.Write(okDaily)
			}
		case "/api/v1/users/octocat/models":
			w.WriteHeader(st)
			if st == http.StatusOK {
				_, _ = w.Write(okModels)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	secrets := newMemSecrets()
	cachePath := filepath.Join(t.TempDir(), "tokensci_cache.json")
	sec := NewSection()
	svc := NewService(Options{
		Client:    NewClient(httpc.New(httpc.Options{HTTPClient: ts.Client()}), ts.URL),
		Section:   sec,
		Secrets:   secrets,
		CachePath: cachePath,
		Now:       func() time.Time { return time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC) },
	})

	if err := svc.Configure(context.Background(), true, "@octocat", 15); err != nil {
		t.Fatalf("Configure = %v", err)
	}
	if svc.Username() != "octocat" {
		t.Fatalf("Username = %q, want octocat", svc.Username())
	}
	if err := svc.SaveReadToken(context.Background(), "tkr_synthetic_token"); err != nil {
		t.Fatalf("SaveReadToken = %v", err)
	}
	if !svc.HasReadToken(context.Background()) {
		t.Fatal("HasReadToken = false, want true")
	}

	if err := svc.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh = %v", err)
	}
	mu.Lock()
	auth := gotAuth
	mu.Unlock()
	if auth != "Bearer tkr_synthetic_token" {
		t.Fatalf("Authorization = %q, want Bearer tkr_synthetic_token", auth)
	}
	ds, hasData, _, _, lastErr := svc.View()
	if !hasData || lastErr != nil || len(ds.Days) != 4 || len(ds.Models) != 3 {
		t.Fatalf("View = hasData=%v err=%v days=%d models=%d", hasData, lastErr, len(ds.Days), len(ds.Models))
	}

	// 新实例应从磁盘缓存冷启动恢复（包含模型分布），且 RefreshIfNeeded 不重复请求。
	reloaded := NewService(Options{
		Client:    NewClient(httpc.New(httpc.Options{HTTPClient: ts.Client()}), ts.URL),
		Section:   sec,
		Secrets:   secrets,
		CachePath: cachePath,
		Now:       func() time.Time { return time.Date(2026, 12, 28, 12, 5, 0, 0, time.UTC) },
	})
	if cached, ok, _, _, _ := reloaded.View(); !ok || len(cached.Models) != 3 || !cached.ModelsFetched {
		t.Fatalf("expected reloaded service to hydrate days+models from cache, ok=%v models=%d fetched=%v", ok, len(cached.Models), cached.ModelsFetched)
	}

	// 旧版缓存（仅有 Days、尚未拉取 Models）即使未满刷新周期也应触发补拉。
	legacyCachePath := filepath.Join(t.TempDir(), "legacy_cache.json")
	if err := saveCache(legacyCachePath, Dataset{
		Username:  "octocat",
		FetchedAt: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
		Days:      ds.Days,
	}); err != nil {
		t.Fatal(err)
	}
	legacySvc := NewService(Options{
		Client:    NewClient(httpc.New(httpc.Options{HTTPClient: ts.Client()}), ts.URL),
		Section:   sec,
		Secrets:   secrets,
		CachePath: legacyCachePath,
		Now:       func() time.Time { return time.Date(2026, 12, 28, 12, 5, 0, 0, time.UTC) },
	})
	if err := legacySvc.RefreshIfNeeded(context.Background()); err != nil {
		t.Fatalf("legacy RefreshIfNeeded = %v", err)
	}
	if upgraded, _, _, _, _ := legacySvc.View(); len(upgraded.Models) != 3 || !upgraded.ModelsFetched {
		t.Fatalf("legacy cache should auto-fetch models: len=%d fetched=%v", len(upgraded.Models), upgraded.ModelsFetched)
	}

	// 服务端 401 时保留旧数据并记录 ErrProviderUnauthorized。
	mu.Lock()
	status = http.StatusUnauthorized
	mu.Unlock()
	err := svc.Refresh(context.Background())
	if !errors.Is(err, domain.ErrProviderUnauthorized) {
		t.Fatalf("401 err = %v, want ErrProviderUnauthorized", err)
	}
	_, stillHasData, _, _, storedErr := svc.View()
	if !stillHasData || !errors.Is(storedErr, domain.ErrProviderUnauthorized) {
		t.Fatalf("stale data should be preserved on error: hasData=%v err=%v", stillHasData, storedErr)
	}
}

func TestSectionRoundTrip(t *testing.T) {
	sec := NewSection()
	sec.Set(Settings{Enabled: true, Username: " @missuo ", Period: PeriodYear, RefreshMinutes: 30})
	rawMap, err := sec.Encode()
	if err != nil {
		t.Fatal(err)
	}
	rawJSON := make(map[string]json.RawMessage, len(rawMap))
	for k, v := range rawMap {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		rawJSON[k] = b
	}
	decoded := NewSection()
	if err := decoded.Decode(rawJSON); err != nil {
		t.Fatal(err)
	}
	got := decoded.Settings()
	if !got.Enabled || got.Username != "missuo" || got.Period != PeriodYear || got.RefreshMinutes != 30 {
		t.Fatalf("decoded settings = %+v", got)
	}
}
