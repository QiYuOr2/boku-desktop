package anime

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

func TestReleasesFiltersMainEpisodesInWindow(t *testing.T) {
	start := time.Date(2026, 10, 20, 0, 0, 0, 0, time.FixedZone("CST", 8*3600))
	items, err := releases(1, "动画", "https://example.test/cover.jpg", []byte(`{"data":[{"id":2,"type":0,"sort":2,"name":"二","airdate":"2026-10-20"},{"id":3,"type":1,"sort":1,"name":"SP","airdate":"2026-10-20"},{"id":4,"type":0,"sort":3,"name":"明天","airdate":"2026-10-21"}]}`), start, start.AddDate(0, 0, 1))
	if err != nil || len(items) != 1 || items[0].EpisodeName != "二" {
		t.Fatalf("releases = %#v, %v", items, err)
	}
}

func TestReleasesRejectsMalformedAirdate(t *testing.T) {
	_, err := releases(1, "动画", "", []byte(`{"data":[{"id":2,"type":0,"name":"二","airdate":"nope"}]}`), time.Now(), time.Now().AddDate(0, 0, 1))
	if !errors.Is(err, domain.ErrProviderBadResponse) {
		t.Fatalf("error = %v", err)
	}
}

func TestReleasesSkipsIncompleteAirdatePlaceholders(t *testing.T) {
	start := time.Date(2026, 10, 20, 0, 0, 0, 0, shanghaiZone)
	payload := []byte(`{"data":[
		{"id":1,"type":0,"sort":1,"name":"空","airdate":""},
		{"id":2,"type":0,"sort":2,"name":"仅年份","airdate":"2099"},
		{"id":3,"type":0,"sort":3,"name":"仅年月","airdate":"2026-12"},
		{"id":4,"type":0,"sort":4,"name":"零日","airdate":"2026-12-00"},
		{"id":5,"type":0,"sort":5,"name":"全零","airdate":"0000-00-00"},
		{"id":6,"type":0,"sort":6,"name":"今天","airdate":"2026-10-20"}
	]}`)
	items, err := releases(7, "动画", "", payload, start, start.AddDate(0, 0, 1))
	if err != nil || len(items) != 1 || items[0].EpisodeID != 6 {
		t.Fatalf("releases = %#v, %v", items, err)
	}
	for _, invalid := range []string{"nope", "2026-13", "2026-13-00", "2026-02-29", "2026-1-01"} {
		badPayload := []byte(`{"data":[{"id":9,"type":0,"airdate":"` + invalid + `"}]}`)
		if _, err := releases(7, "动画", "", badPayload, start, start.AddDate(0, 0, 1)); !errors.Is(err, domain.ErrProviderBadResponse) {
			t.Errorf("airdate %q: error = %v, want ErrProviderBadResponse", invalid, err)
		}
	}
}

func TestReleasesAcceptsUntitledEpisodes(t *testing.T) {
	start := time.Date(2026, 10, 20, 0, 0, 0, 0, shanghaiZone)
	for _, tc := range []struct {
		name, fields, want string
	}{
		{"translated", `"name":"Original","name_cn":" 中文 "`, "中文"},
		{"original", `"name":" Original ","name_cn":" "`, "Original"},
		{"empty", `"name":"","name_cn":""`, ""},
		{"whitespace", `"name":" ","name_cn":"\t"`, ""},
		{"missing", `"sort":3`, ""},
		{"null", `"name":null,"name_cn":null`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := []byte(`{"data":[{"id":9,"type":0,"airdate":"2026-10-20",` + tc.fields + `}]}`)
			items, err := releases(7, "动画", "", payload, start, start.AddDate(0, 0, 1))
			if err != nil || len(items) != 1 {
				t.Fatalf("releases = %#v, %v", items, err)
			}
			if items[0].EpisodeID != 9 || items[0].EpisodeName != tc.want {
				t.Fatalf("release = %#v, want title %q", items[0], tc.want)
			}
		})
	}
}

func TestReleasesRejectsMalformedUntitledEpisodes(t *testing.T) {
	start := time.Date(2026, 10, 20, 0, 0, 0, 0, shanghaiZone)
	for _, payload := range []string{
		`{"data":[{"id":9,"type":0,"airdate":"nope"}]}`,
		`{"data":[{"id":9,"type":0,"airdate":"2026-10-20","name":42}]}`,
		`{"data":`,
	} {
		if _, err := releases(7, "动画", "", []byte(payload), start, start.AddDate(0, 0, 1)); !errors.Is(err, domain.ErrProviderBadResponse) {
			t.Errorf("payload %s: error = %v", payload, err)
		}
	}
}

func TestServiceRefreshesUntitledEpisodes(t *testing.T) {
	payload, err := os.ReadFile("../../testdata/providers/bangumi/episodes-untitled.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			_, _ = w.Write([]byte(`{"total":1,"data":[{"subject_id":7,"subject":{"name_cn":"测试动画"}}]}`))
		case "/v0/episodes":
			_, _ = w.Write(payload)
		default:
			t.Errorf("unexpected path = %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	t.Cleanup(func() { bangumiAPIBaseURL = old })
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := NewWithCache(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil, NewCache(filepath.Join(t.TempDir(), "anime_today.json")))
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, fetchedAt, loading, err := service.View()
	if err != nil || loading || fetchedAt.IsZero() || len(items) != 2 {
		t.Fatalf("view = %#v, %s, %v, %v", items, fetchedAt, loading, err)
	}
	if items[0].EpisodeID != 9 || items[0].EpisodeName != "" || items[0].EpisodeSort != 3 || items[1].EpisodeID != 10 || items[1].EpisodeName != "下一集" {
		t.Fatalf("releases = %#v", items)
	}
	items, _, _, ok, err := service.cache.Load("2026-10-20")
	if err != nil || !ok {
		t.Fatalf("cache load = %v, %v", ok, err)
	}
	if err != nil || len(items) != 2 || items[0].EpisodeID != 9 || items[0].EpisodeName != "" {
		t.Fatalf("restored releases = %#v, %v", items, err)
	}
}

func TestServiceFetchesWatchingAnimeAndTodayEpisodes(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("User-Agent"), "Boku") {
			t.Error("User-Agent missing")
		}
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			_, _ = w.Write([]byte(`{"total":1,"data":[{"subject_id":7,"subject":{"name_cn":"测试动画"}}]}`))
		case "/v0/episodes":
			if r.URL.Query().Get("subject_id") != "7" || r.URL.Query().Get("type") != "0" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"data":[{"id":8,"type":0,"sort":2,"name_cn":"昨天的第二集","airdate":"2026-10-19"},{"id":9,"type":0,"sort":3,"name_cn":"第三集","airdate":"2026-10-20"},{"id":10,"type":0,"sort":4,"name_cn":"第四集","airdate":"2026-10-27"},{"id":11,"type":0,"sort":5,"name_cn":"超出一周","airdate":"2026-10-28"}]}`))
		default:
			t.Errorf("path = %s", r.URL.Path)
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	defer func() { bangumiAPIBaseURL = old }()
	section := NewSection()
	section.settings.Username = "sai"
	s, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 上海时间 00:30，昨天的日期和超过未来 7 天的日期都必须被排除；今天与未来 7 天内的按日期升序保留。
	s.now = func() time.Time { return time.Date(2026, 10, 19, 16, 30, 0, 0, time.UTC) }
	if err := s.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, _, _, err := s.View()
	if err != nil || len(items) != 2 || items[0].EpisodeID != 9 || items[1].EpisodeID != 10 {
		t.Fatalf("view = %#v, %v", items, err)
	}
}

func TestServiceLoadsCollectionCoverWithoutFailingTheReleaseList(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			_, _ = w.Write([]byte(`{"total":1,"data":[{"subject_id":7,"subject":{"name_cn":"测试动画","images":{"grid":"` + server.URL + `/cover.png"}}}]}`))
		case "/v0/episodes":
			_, _ = w.Write([]byte(`{"data":[{"id":9,"type":0,"sort":3,"name_cn":"第三集","airdate":"2026-10-20"}]}`))
		case "/cover.png":
			w.Header().Set("Content-Type", "image/png")
			cover := image.NewNRGBA(image.Rect(0, 0, 1, 1))
			cover.Set(0, 0, color.NRGBA{R: 234, G: 145, B: 153, A: 255})
			if err := png.Encode(w, cover); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("path = %s", r.URL.Path)
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	defer func() { bangumiAPIBaseURL = old }()
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	cache := NewCache(filepath.Join(t.TempDir(), "anime_today.json"))
	service, err := NewWithCache(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil, cache)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if cover := service.Cover(7); len(cover) == 0 {
		t.Fatal("cover was not cached")
	} else if _, err := png.Decode(bytes.NewReader(cover)); err != nil {
		t.Fatalf("cached cover is invalid: %v", err)
	}
	_, cachedCovers, _, ok, err := cache.Load("2026-10-20")
	if err != nil || !ok {
		t.Fatalf("cache load = ok:%v err:%v", ok, err)
	}
	if cover := cachedCovers[7]; len(cover) == 0 {
		t.Fatal("cover was not persisted with the daily releases")
	}
}

// TestShanghaiSurvivesAMissingTimeZoneDatabase 是回归测试：打包版缺少时区数据库
// （`mygo build` 的 -trimpath 使 LoadLocation 返回 nil）时不得 panic，
// 否则会因主线程无 recover 而杀进程。
func TestShanghaiSurvivesAMissingTimeZoneDatabase(t *testing.T) {
	loc := shanghai()
	if loc == nil {
		t.Fatal("shanghai() returned a nil location")
	}
	// 它命名的日期是上海日历日，与机器自身时区无关：16:30 UTC 在上海已是次日。
	at := time.Date(2026, 10, 19, 16, 30, 0, 0, time.UTC).In(loc)
	if at.Year() != 2026 || at.Month() != time.October || at.Day() != 20 {
		t.Errorf("Shanghai day = %s, want 2026-10-20", at.Format(time.DateOnly))
	}
	if _, offset := at.Zone(); offset != 8*60*60 {
		t.Errorf("offset = %d, want 8h", offset)
	}
}

// TestRefreshKeepsTodayOnAFixedClock 检查剧集归属的日期，完全不查时区数据库
// （打包版必须如此）。
func TestRefreshKeepsTodayOnAFixedClock(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			_, _ = w.Write([]byte(`{"total":1,"data":[{"subject_id":7,"subject":{"name_cn":"测试动画"}}]}`))
		case "/v0/episodes":
			_, _ = w.Write([]byte(`{"data":[{"id":9,"type":0,"sort":3,"name_cn":"第三集","airdate":"2026-10-20"}]}`))
		default:
			t.Errorf("path = %s", r.URL.Path)
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	defer func() { bangumiAPIBaseURL = old }()
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 20 日上海时间 21:00。
	service.now = func() time.Time { return time.Date(2026, 10, 20, 13, 0, 0, 0, time.UTC) }
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, _, _, err := service.View()
	if err != nil || len(items) != 1 {
		t.Fatalf("view = %#v, %v", items, err)
	}
	if got := items[0].AirDate.In(shanghai()).Format(time.DateOnly); got != "2026-10-20" {
		t.Errorf("airdate = %s, want 2026-10-20", got)
	}
}

func TestFailedRefreshRetainsTodayCachedReleases(t *testing.T) {
	day := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	cache := NewCache(filepath.Join(t.TempDir(), "anime_today.json"))
	items := []domain.EpisodeRelease{{
		SubjectID: 7, SubjectName: "测试动画", EpisodeID: 9, EpisodeName: "第三集", AirDate: day,
	}}
	coverImage := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	coverImage.Set(0, 0, color.NRGBA{R: 234, G: 145, B: 153, A: 255})
	var encodedCover bytes.Buffer
	if err := png.Encode(&encodedCover, coverImage); err != nil {
		t.Fatal(err)
	}
	coverBytes := encodedCover.Bytes()
	if err := cache.Save("2026-10-20", day, items, map[int64][]byte{7: coverBytes}); err != nil {
		t.Fatal(err)
	}
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return day }
	service.cache = cache
	service.restoreToday()

	requestErr := errors.New("offline")
	service.record(nil, requestErr)
	got, fetchedAt, _, viewErr := service.View()
	if !errors.Is(viewErr, requestErr) {
		t.Fatalf("view error = %v, want %v", viewErr, requestErr)
	}
	if len(got) != 1 || got[0].EpisodeID != 9 {
		t.Fatalf("cached releases = %#v, want the today's release", got)
	}
	if fetchedAt.IsZero() {
		t.Fatal("cached fetchedAt was lost after the failed refresh")
	}
	if got := service.Cover(7); !bytes.Equal(got, coverBytes) {
		t.Fatalf("cached cover = %d bytes, want saved cover", len(got))
	}
}

func TestFailedRefreshDropsYesterdayReleases(t *testing.T) {
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return day }
	service.record([]domain.EpisodeRelease{{SubjectID: 7, SubjectName: "昨天", EpisodeID: 9, EpisodeName: "第一集", AirDate: day}}, nil)
	service.now = func() time.Time { return day.AddDate(0, 0, 1) }
	service.record(nil, errors.New("offline"))
	got, fetchedAt, _, _ := service.View()
	if len(got) != 0 || !fetchedAt.IsZero() {
		t.Fatalf("yesterday's releases survived: %#v, fetchedAt=%s", got, fetchedAt)
	}
}

func TestRefreshRetriesOnceAfterTimeoutAndDoesNotRetryBadResponse(t *testing.T) {
	var collectionHits atomic.Int32
	var episodeHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			if collectionHits.Add(1) == 1 {
				time.Sleep(120 * time.Millisecond)
				return
			}
			_, _ = w.Write([]byte(`{"total":1,"data":[{"subject_id":7,"subject":{"name_cn":"测试动画"}}]}`))
		case "/v0/episodes":
			if episodeHits.Add(1) == 1 {
				time.Sleep(120 * time.Millisecond)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":9,"type":0,"sort":3,"name_cn":"第三集","airdate":"2026-10-20"}]}`))
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	t.Cleanup(func() { bangumiAPIBaseURL = old })

	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	service.requestTimeout = 50 * time.Millisecond
	service.retryDelay = 10 * time.Millisecond
	service.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }

	if err := service.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh should succeed on retry: %v", err)
	}
	if collectionHits.Load() != 2 || episodeHits.Load() != 2 {
		t.Fatalf("hits = collections:%d episodes:%d, want 2/2", collectionHits.Load(), episodeHits.Load())
	}

	// 非超时错误（500）不得触发重试。
	var errHits atomic.Int32
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errHits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errServer.Close()
	bangumiAPIBaseURL = errServer.URL
	if err := service.Refresh(context.Background()); !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("500 error = %v, want ErrProviderUnavailable", err)
	}
	if errHits.Load() != 1 {
		t.Fatalf("500 hit %d times, want 1 (no retry)", errHits.Load())
	}
}

func TestRefreshFetchesEpisodesConcurrentlyWithBoundedLimit(t *testing.T) {
	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0/users/sai/collections":
			_, _ = w.Write([]byte(`{"total":6,"data":[
				{"subject_id":1,"subject":{"name_cn":"番剧A"}},
				{"subject_id":2,"subject":{"name_cn":"番剧B"}},
				{"subject_id":3,"subject":{"name_cn":"番剧C"}},
				{"subject_id":4,"subject":{"name_cn":"番剧D"}},
				{"subject_id":5,"subject":{"name_cn":"番剧E"}},
				{"subject_id":6,"subject":{"name_cn":"番剧F"}}
			]}`))
		case "/v0/episodes":
			cur := inFlight.Add(1)
			for {
				prev := maxInFlight.Load()
				if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(40 * time.Millisecond)
			inFlight.Add(-1)
			sid := r.URL.Query().Get("subject_id")
			_, _ = w.Write([]byte(`{"data":[{"id":1` + sid + `,"type":0,"sort":1,"name_cn":"第一集","airdate":"2026-10-20"}]}`))
		}
	}))
	defer server.Close()
	old := bangumiAPIBaseURL
	bangumiAPIBaseURL = server.URL
	t.Cleanup(func() { bangumiAPIBaseURL = old })

	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai"})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }

	if err := service.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	items, _, _, err := service.View()
	if err != nil || len(items) != 6 {
		t.Fatalf("items = %d, err = %v", len(items), err)
	}
	if peak := maxInFlight.Load(); peak < 2 || peak > bangumiConcurrency {
		t.Fatalf("max concurrent episode requests = %d, want in [2, %d]", peak, bangumiConcurrency)
	}
}

func TestNeedsRefreshRunsOncePerShanghaiDay(t *testing.T) {
	section := NewSection()
	section.Set(Settings{Enabled: true, Username: "sai", RefreshMinutes: 5})
	service, err := New(httpc.New(httpc.Options{UserAgent: "Boku/test"}), section, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 上海 2026-10-20 09:00（UTC 01:00）
	morning := time.Date(2026, 10, 20, 1, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return morning }

	if !service.NeedsRefresh() {
		t.Fatal("expected initial empty state to need refresh")
	}

	service.record([]domain.EpisodeRelease{{SubjectID: 7, SubjectName: "番剧A", EpisodeID: 1, AirDate: morning}}, nil)
	if service.NeedsRefresh() {
		t.Fatal("should not need refresh right after today's fetch")
	}

	// 同日 10 小时后（上海 19:00），即使已远超旧 5 分钟间隔也不再自动刷新。
	service.now = func() time.Time { return morning.Add(10 * time.Hour) }
	if service.NeedsRefresh() {
		t.Fatal("should not auto-refresh again on the same Shanghai day")
	}

	// 手动刷新失败但仍持有今日数据时，也不触发自动重试风暴。
	service.record(nil, domain.ErrProviderTimeout)
	if service.NeedsRefresh() {
		t.Fatal("failed manual refresh with today's cache should not re-trigger auto refresh")
	}

	// 跨过上海午夜（2026-10-21 00:01 CST = 2026-10-20 16:01 UTC）后，需要新一日的首次刷新。
	service.now = func() time.Time { return time.Date(2026, 10, 20, 16, 1, 0, 0, time.UTC) }
	if !service.NeedsRefresh() {
		t.Fatal("expected refresh after crossing Shanghai midnight")
	}

	// 切换用户名应立即失效今日缓存并触发刷新。
	service.now = func() time.Time { return morning }
	service.record([]domain.EpisodeRelease{{SubjectID: 7, SubjectName: "番剧A", EpisodeID: 1, AirDate: morning}}, nil)
	if err := service.SetSettings(context.Background(), Settings{Enabled: true, Username: "other"}); err != nil {
		t.Fatal(err)
	}
	if !service.NeedsRefresh() {
		t.Fatal("changing username should trigger refresh")
	}
}
