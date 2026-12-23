package bilibili

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/pkg/bilibiliclient"
)

func feedJSON(items string) string {
	return `{"code":0,"message":"0","data":{"has_more":false,"items":[` + items + `]}}`
}

func itemJSON(id, kind string, mid int64, name, face string, pubTS int64, desc, archiveBVID, archiveTitle string) string {
	parts := make([]string, 0, 2)
	if desc != "" {
		parts = append(parts, `"desc":{"text":"`+desc+`"}`)
	}
	if archiveTitle != "" {
		parts = append(parts, `"major":{"archive":{"bvid":"`+archiveBVID+`","title":"`+archiveTitle+`","jump_url":"//www.bilibili.com/video/`+archiveBVID+`"}}`)
	}
	return `{"id_str":"` + id + `","type":"` + kind + `","modules":{` +
		`"module_author":{"mid":` + strconv.FormatInt(mid, 10) + `,"name":"` + name + `","face":"` + face + `","pub_ts":` + strconv.FormatInt(pubTS, 10) + `},` +
		`"module_dynamic":{` + strings.Join(parts, ",") + `}}}`
}

const navKeys = `{"code":-101,"message":"账号未登录","data":{"wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`

var testPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

type feedServer struct {
	mu           sync.Mutex
	server       *httptest.Server
	feeds        map[string]string
	liveRooms    map[string]string
	cards        map[string]string
	requests     []string
	feedStatus   int
	navBody      string
	feedCalls    int
	feedCallsUID map[string]int
	liveCalls    int
}

func (f *feedServer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.feedCalls
}

func (f *feedServer) countForUID(uid string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.feedCallsUID[uid]
}

func (f *feedServer) liveCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.liveCalls
}

func newFeedServer(t *testing.T) *feedServer {
	t.Helper()
	f := &feedServer{feedCallsUID: make(map[string]int)}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.requests = append(f.requests, r.URL.Path)
		f.mu.Unlock()
		switch {
		case r.URL.Path == "/":
			w.Header().Add("Set-Cookie", "buvid3=test-buvid; Path=/; Max-Age=86400")
			_, _ = w.Write([]byte("<html></html>"))
		case r.URL.Path == bilibiliclient.NavPath:
			f.mu.Lock()
			body := f.navBody
			f.mu.Unlock()
			if body == "" {
				body = navKeys
			}
			_, _ = w.Write([]byte(body))
		case r.URL.Path == bilibiliclient.DynamicFeedPath:
			mid := r.URL.Query().Get("host_mid")
			f.mu.Lock()
			f.feedCalls++
			f.feedCallsUID[mid]++
			status := f.feedStatus
			body, ok := f.feeds[mid]
			f.mu.Unlock()
			if r.URL.Query().Get("w_rid") == "" || r.URL.Query().Get("wts") == "" ||
				!strings.Contains(r.Header.Get("Cookie"), "buvid3=") {
				_, _ = w.Write([]byte(`{"code":-412,"message":"request was banned"}`))
				return
			}
			if status != 0 {
				w.WriteHeader(status)
				_, _ = w.Write([]byte("<html>blocked</html>"))
				return
			}
			if !ok {
				body = feedJSON("")
			}
			_, _ = w.Write([]byte(body))
		case strings.HasPrefix(r.URL.Path, "/bfs/face/"):
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(testPNG)
		case r.URL.Path == bilibiliclient.LiveStatusPath:
			uids := r.URL.Query()["uids[]"]
			f.mu.Lock()
			f.liveCalls++
			parts := make([]string, 0, len(uids))
			for _, uid := range uids {
				if entry, ok := f.liveRooms[uid]; ok {
					parts = append(parts, `"`+uid+`":`+entry)
				} else {
					parts = append(parts, `"`+uid+`":{"live_status":0,"uid":`+uid+`}`)
				}
			}
			f.mu.Unlock()
			_, _ = w.Write([]byte(`{"code":0,"data":{` + strings.Join(parts, ",") + `}}`))
		case r.URL.Path == bilibiliclient.CreatorCardPath:
			mid := r.URL.Query().Get("mid")
			f.mu.Lock()
			body, ok := f.cards[mid]
			f.mu.Unlock()
			if !ok {
				body = `{"code":-404,"message":"not found"}`
			}
			_, _ = w.Write([]byte(body))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *feedServer) newClient(t *testing.T, now func() time.Time) *bilibiliclient.Client {
	t.Helper()
	return bilibiliclient.New(bilibiliclient.Options{
		HTTPClient:  f.server.Client(),
		APIBaseURL:  f.server.URL,
		LiveBaseURL: f.server.URL,
		WebBaseURL:  f.server.URL + "/",
		NavURL:      f.server.URL + bilibiliclient.NavPath,
		Now:         now,
		RetryPause:  -1,
	})
}

func newTestService(t *testing.T, f *feedServer, settings Settings) *Service {
	t.Helper()
	return newTestServiceWithCache(t, f, settings, nil)
}

func newTestServiceWithCache(t *testing.T, f *feedServer, settings Settings, cache *Cache) *Service {
	t.Helper()
	now := func() time.Time { return time.Unix(1800000000, 0) }
	section := NewSection()
	section.Set(settings)
	service, err := NewWithClient(f.newClient(t, now), section, nil, cache)
	if err != nil {
		t.Fatal(err)
	}
	service.now = now
	return service
}

func TestRefreshPlacesLiveCreatorFirstAndBatchesLiveStatus(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{
		"1": feedJSON(itemJSON("11", "DYNAMIC_TYPE_WORD", 1, "直播 UP", "https://i0.hdslb.com/bfs/face/1.png", 1600000000, "动态", "", "")),
		"2": feedJSON(itemJSON("22", "DYNAMIC_TYPE_AV", 2, "视频 UP", "https://i0.hdslb.com/bfs/face/2.png", 1700000000, "新视频", "BV1", "标题")),
	}
	f.liveRooms = map[string]string{
		"1": `{"title":"正在播","room_id":7,"uid":1,"online":12,"live_status":1,"live_time":1600000000,"uname":"直播 UP","face":"https://i0.hdslb.com/bfs/face/1.png"}`,
	}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1, 2}, RefreshMinutes: 5, DynamicCount: 1})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.liveCount() != 1 {
		t.Fatalf("live status endpoint called %d times, want 1 batched call", f.liveCount())
	}
	items, _, _, err := service.View()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || !items[0].Live || items[0].CreatorID != 1 {
		t.Fatalf("items = %#v", items)
	}
	if items[0].URL != "https://live.bilibili.com/7" || items[1].URL != "https://www.bilibili.com/video/BV1" {
		t.Fatalf("urls = %#v", items)
	}
	if items[1].Kind != "视频" || items[1].Summary != "新视频" || items[1].CreatorName != "视频 UP" {
		t.Fatalf("item = %#v", items[1])
	}
}

func TestRefreshSignsTheFeedRequest(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON(itemJSON("1", "DYNAMIC_TYPE_WORD", 1, "UP", "", 1700000000, "动态", "", ""))}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatalf("refresh = %v, want no error", err)
	}
	f.mu.Lock()
	paths := append([]string(nil), f.requests...)
	f.mu.Unlock()
	var sawSite, sawNav, sawFeed bool
	for _, p := range paths {
		switch p {
		case "/":
			sawSite = true
		case bilibiliclient.NavPath:
			sawNav = true
		case bilibiliclient.DynamicFeedPath:
			sawFeed = true
		}
	}
	if !sawSite || !sawNav || !sawFeed {
		t.Fatalf("requests = %v, want site, nav keys and feed", paths)
	}
}

func TestRefreshFetchesCreatorAvatar(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON(itemJSON("1", "DYNAMIC_TYPE_WORD", 1, "UP", "/bfs/face/1.png", 1700000000, "动态", "", ""))}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := service.Avatar(1); len(got) == 0 {
		t.Fatal("no avatar was kept for the creator")
	}
}

func TestRefreshWithoutAvatarIsFine(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON(itemJSON("1", "DYNAMIC_TYPE_WORD", 1, "UP", "", 1700000000, "动态", "", ""))}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := service.Avatar(1); got != nil {
		t.Fatalf("avatar = %v, want none", got)
	}
}

func TestRefreshKeepsThePreviousPostWhenTheFeedIsEmpty(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON(itemJSON("1", "DYNAMIC_TYPE_AV", 1, "UP", "", 1700000000, "", "BV1", "新视频"))}
	path := filepath.Join(t.TempDir(), "bilibili_followed.json")
	service := newTestServiceWithCache(t, f, Settings{Enabled: true, UIDs: []int64{1}, DynamicCount: 1}, NewCache(path))
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.feeds["1"] = feedJSON("")
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, _, _, err := service.View()
	if err != nil || len(items) != 1 || items[0].Summary != "新视频" || items[0].Live {
		t.Fatalf("items = %#v, err = %v", items, err)
	}
	stored, _, ok := NewCache(path).Load([]int64{1})
	if !ok || len(stored) != 1 || stored[0].Summary != "新视频" {
		t.Fatalf("record = %#v, ok = %v", stored, ok)
	}
}

func TestRefreshAcceptsAnEmptyFeedAfterRetries(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON("")}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatalf("an empty feed = %v, want no error", err)
	}
	items, _, _, err := service.View()
	if err != nil || len(items) != 0 {
		t.Fatalf("items = %#v, err = %v", items, err)
	}
	if f.count() != bilibiliclient.FeedAttempts {
		t.Fatalf("the feed was asked %d times, want %d", f.count(), bilibiliclient.FeedAttempts)
	}
}

func TestRefreshReportsMissingKeys(t *testing.T) {
	f := newFeedServer(t)
	f.navBody = `{"code":-101,"data":{}}`
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	err := service.Refresh(context.Background())
	if !errors.Is(err, domain.ErrProviderBadResponse) {
		t.Fatalf("error = %v, want ErrProviderBadResponse", err)
	}
	if !strings.Contains(err.Error(), "WBI") {
		t.Fatalf("error = %v, want it to name the missing keys", err)
	}
}

func TestRefreshRefusesAnHTTPBlock(t *testing.T) {
	f := newFeedServer(t)
	f.feedStatus = http.StatusPreconditionFailed
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	err := service.Refresh(context.Background())
	if !errors.Is(err, domain.ErrProviderBadResponse) {
		t.Fatalf("error = %v, want ErrProviderBadResponse", err)
	}
	if !strings.Contains(err.Error(), "412") {
		t.Fatalf("error = %v, want it to carry the status", err)
	}
}

func TestRefreshShowsLiveEvenWhenTheCreatorHasPosts(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON(itemJSON("1", "DYNAMIC_TYPE_AV", 1, "UP", "", 1700000000, "", "BV1", "刚发的视频"))}
	f.liveRooms = map[string]string{
		"1": `{"title":"正在直播","room_id":7,"uid":1,"online":12,"live_status":1,"live_time":1699999000,"uname":"UP","face":""}`,
	}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}, DynamicCount: 1})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, _, _, _ := service.View()
	if len(items) != 1 || !items[0].Live || items[0].Summary != "正在直播" || items[0].URL != "https://live.bilibili.com/7" {
		t.Fatalf("items = %#v", items)
	}
}

func TestRefreshShowsALiveCreatorWithNoPosts(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON("")}
	f.liveRooms = map[string]string{
		"1": `{"title":"市场又发生什么了？","room_id":4629447,"uid":1,"online":205770,"live_status":1,"live_time":1792567080,"uname":"某 UP","face":"https://i0.hdslb.com/bfs/face/1.png"}`,
	}
	service := newTestService(t, f, Settings{Enabled: true, UIDs: []int64{1}})
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, _, _, _ := service.View()
	if len(items) != 1 || !items[0].Live || items[0].CreatorName != "某 UP" || items[0].PublishedAt.Unix() != 1792567080 {
		t.Fatalf("items = %#v", items)
	}
}

// 新增 UID 时，RefreshIfNeeded 只增量拉取缺失的新 UID，绝不重复请求已在缓存周期内的旧 UP。
func TestRefreshIfNeededOnlyFetchesNewlyAddedUID(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{
		"13046": feedJSON(itemJSON("1", "DYNAMIC_TYPE_WORD", 13046, "12dora", "/bfs/face/13046.png", 1700000000, "动态1", "", "")),
		"70093": feedJSON(itemJSON("2", "DYNAMIC_TYPE_WORD", 70093, "少年Pi", "/bfs/face/70093.png", 1700000100, "动态2", "", "")),
	}
	path := filepath.Join(t.TempDir(), "bilibili_followed.json")
	service := newTestServiceWithCache(t, f, Settings{Enabled: true, UIDs: []int64{13046}, RefreshMinutes: 5, DynamicCount: 1}, NewCache(path))
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.countForUID("13046") != 1 {
		t.Fatalf("initial feed calls for 13046 = %d, want 1", f.countForUID("13046"))
	}

	// 用户在刷新间隔内新增第二个 UID。
	if err := service.Configure(context.Background(), true, []int64{13046, 70093}, 5, 1, false, false); err != nil {
		t.Fatal(err)
	}
	if err := service.RefreshIfNeeded(context.Background()); err != nil {
		t.Fatal(err)
	}

	// 旧 UP 13046 不能被重复请求；新 UP 70093 只被请求一次。
	if f.countForUID("13046") != 1 {
		t.Fatalf("existing cached UID 13046 was re-requested: calls = %d, want 1", f.countForUID("13046"))
	}
	if f.countForUID("70093") != 1 {
		t.Fatalf("newly added UID 70093 feed calls = %d, want 1", f.countForUID("70093"))
	}
	prof, ok := service.Creator(70093)
	if !ok || prof.Name != "少年Pi" {
		t.Fatalf("Creator(70093) = %+v, ok=%v", prof, ok)
	}
	if len(service.Avatar(70093)) == 0 {
		t.Fatal("expected avatar cached for newly added UID 70093")
	}

	// 再次调用 RefreshIfNeeded（例如反复打开设置页）不应发起任何额外请求。
	beforeLive := f.liveCount()
	if err := service.RefreshIfNeeded(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.liveCount() != beforeLive || f.countForUID("13046") != 1 || f.countForUID("70093") != 1 {
		t.Fatalf("cached RefreshIfNeeded made redundant requests: live=%d 13046=%d 70093=%d", f.liveCount(), f.countForUID("13046"), f.countForUID("70093"))
	}
}

// 即使 UP 未开播且没有公开动态，也能从直播资料或名片兜底接口缓存昵称与头像供设置卡片展示。
func TestCreatorProfileCachedEvenWithoutDynamics(t *testing.T) {
	f := newFeedServer(t)
	f.feeds = map[string]string{"1": feedJSON("")}
	f.liveRooms = map[string]string{
		"1": `{"live_status":0,"uid":1,"uname":"安静UP","face":"/bfs/face/1.png"}`,
	}
	path := filepath.Join(t.TempDir(), "bilibili_followed.json")
	service := newTestServiceWithCache(t, f, Settings{Enabled: true, UIDs: []int64{1}}, NewCache(path))
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	prof, ok := service.Creator(1)
	if !ok || prof.Name != "安静UP" {
		t.Fatalf("Creator(1) = %+v, ok=%v", prof, ok)
	}
	if len(service.Avatar(1)) == 0 {
		t.Fatal("expected avatar for quiet creator")
	}

	// 重启后从磁盘恢复名片与头像，不需重新请求网络。
	reloaded := newTestServiceWithCache(t, f, Settings{Enabled: true, UIDs: []int64{1}}, NewCache(path))
	prof2, ok2 := reloaded.Creator(1)
	if !ok2 || prof2.Name != "安静UP" || len(reloaded.Avatar(1)) == 0 {
		t.Fatalf("reloaded Creator(1) = %+v ok=%v avatar=%d", prof2, ok2, len(reloaded.Avatar(1)))
	}
}

func TestParseUID(t *testing.T) {
	for _, raw := range []string{"672328094", "https://space.bilibili.com/672328094?spm_id_from=333", "space.bilibili.com/672328094"} {
		if got, err := ParseUID(raw); err != nil || got != 672328094 {
			t.Fatalf("ParseUID(%q) = %d, %v", raw, got, err)
		}
	}
	if _, err := ParseUID("space.bilibili.com/not-a-number"); err == nil {
		t.Fatal("invalid UID accepted")
	}
}
