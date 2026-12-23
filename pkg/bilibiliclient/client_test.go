package bilibiliclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const navKeysPayload = `{"code":-101,"message":"账号未登录","data":{"wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`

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

func TestFetchLiveStatusesBatchesUIDsAndPreservesOfflineProfile(t *testing.T) {
	var seenUIDs []string
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != LiveStatusPath {
			t.Errorf("unexpected path %s", r.URL.Path)
			return
		}
		calls++
		seenUIDs = append([]string(nil), r.URL.Query()["uids[]"]...)
		_, _ = w.Write([]byte(`{"code":0,"data":{
			"13046":{"title":"午间直播","room_id":77,"uid":13046,"online":1234,"live_status":1,"live_time":1700000000,"uname":"12dora","face":"http://i0.hdslb.com/bfs/face/13046.png"},
			"70093":{"title":"上次直播","room_id":88,"uid":70093,"online":0,"live_status":0,"live_time":0,"uname":"少年Pi","face":"https://i0.hdslb.com/bfs/face/70093.png"}
		}}`))
	}))
	defer srv.Close()

	client := New(Options{
		HTTPClient:  srv.Client(),
		APIBaseURL:  srv.URL,
		LiveBaseURL: srv.URL,
		WebBaseURL:  srv.URL + "/",
		Now:         func() time.Time { return time.Unix(1800000000, 0) },
		RetryPause:  -1,
	})

	statuses, err := client.FetchLiveStatuses(context.Background(), []int64{13046, 70093, 13046})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(seenUIDs) != 2 {
		t.Fatalf("calls=%d seenUIDs=%v, want 1 batch call for 2 unique UIDs", calls, seenUIDs)
	}
	live := statuses[13046]
	if !live.Live || live.RoomID != 77 || live.Profile.Name != "12dora" || live.URL != "https://live.bilibili.com/77" {
		t.Fatalf("live status = %+v", live)
	}
	offline := statuses[70093]
	if offline.Live || offline.Profile.Name != "少年Pi" || offline.Profile.AvatarURL != "https://i0.hdslb.com/bfs/face/70093.png" {
		t.Fatalf("offline status should keep profile, got %+v", offline)
	}
}

func TestDecodeLiveStatusesHandlesEmptyArrayAndMalformedResponses(t *testing.T) {
	got, err := DecodeLiveStatuses([]int64{1}, []byte(`{"code":0,"data":[]}`), time.Unix(1800000000, 0))
	if err != nil || len(got) != 0 {
		t.Fatalf("empty array data = %+v, err=%v", got, err)
	}
	if _, err := DecodeLiveStatuses([]int64{1}, []byte(`not json`), time.Now()); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("malformed json err = %v, want ErrBadResponse", err)
	}
	if _, err := DecodeLiveStatuses([]int64{1}, []byte(`{"code":0,"data":{"1":{"live_status":1,"room_id":0}}}`), time.Now()); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("invalid room_id err = %v, want ErrBadResponse", err)
	}
}

func TestFetchCreatorCardAndMalformedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("mid") {
		case "13046":
			_, _ = w.Write([]byte(`{"code":0,"message":"0","data":{"card":{"mid":"13046","name":"12dora","face":"https://i0.hdslb.com/bfs/face/13046.png"}}}`))
		case "999":
			_, _ = w.Write([]byte(`{"code":-404,"message":"啥都木有"}`))
		default:
			_, _ = w.Write([]byte(`{broken`))
		}
	}))
	defer srv.Close()

	client := New(Options{HTTPClient: srv.Client(), APIBaseURL: srv.URL, RetryPause: -1})
	profile, err := client.FetchCreatorCard(context.Background(), 13046)
	if err != nil {
		t.Fatal(err)
	}
	if profile.UID != 13046 || profile.Name != "12dora" || profile.AvatarURL != "https://i0.hdslb.com/bfs/face/13046.png" {
		t.Fatalf("profile = %+v", profile)
	}
	if _, err := client.FetchCreatorCard(context.Background(), 999); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("code -404 err = %v, want ErrBadResponse", err)
	}
	if _, err := client.FetchCreatorCard(context.Background(), 1); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("malformed err = %v, want ErrBadResponse", err)
	}
}

func TestFetchDynamicsRecoversFrom352AndEmptyFeed(t *testing.T) {
	var mu sync.Mutex
	feedCalls, navCalls := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Add("Set-Cookie", "buvid3=test-buvid; Path=/")
			_, _ = w.Write([]byte("<html></html>"))
		case NavPath:
			mu.Lock()
			navCalls++
			mu.Unlock()
			_, _ = w.Write([]byte(navKeysPayload))
		case DynamicFeedPath:
			mu.Lock()
			feedCalls++
			n := feedCalls
			mu.Unlock()
			if r.URL.Query().Get("w_rid") == "" || !strings.Contains(r.Header.Get("Cookie"), "buvid3=") {
				_, _ = w.Write([]byte(`{"code":-412,"message":"request was banned"}`))
				return
			}
			switch n {
			case 1:
				_, _ = w.Write([]byte(`{"code":-352,"message":"risk control"}`))
			case 2:
				_, _ = w.Write([]byte(`{"code":0,"message":"0","data":{"items":[]}}`))
			default:
				_, _ = w.Write([]byte(feedJSON(itemJSON("10", "DYNAMIC_TYPE_WORD", 1, "UP", "", 1700000000, "你好", "", ""))))
			}
		}
	}))
	defer srv.Close()

	client := New(Options{
		HTTPClient:  srv.Client(),
		APIBaseURL:  srv.URL,
		LiveBaseURL: srv.URL,
		WebBaseURL:  srv.URL + "/",
		Now:         func() time.Time { return time.Unix(1800000000, 0) },
		RetryPause:  -1,
	})

	items, err := client.FetchDynamics(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("FetchDynamics = %v", err)
	}
	if len(items) != 1 || items[0].Summary != "你好" {
		t.Fatalf("items = %#v", items)
	}
	mu.Lock()
	defer mu.Unlock()
	if navCalls != 2 || feedCalls != 3 {
		t.Fatalf("navCalls=%d feedCalls=%d, want 2 nav calls and 3 feed calls", navCalls, feedCalls)
	}
}

func TestFetchAvatarValidatesImageBytesIncludingWebP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bfs/face/ok.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(testPNG)
		case "/bfs/face/ok.webp":
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write([]byte("RIFF\x14\x00\x00\x00WEBPVP8 \x08\x00\x00\x00\x00\x00\x00\x00"))
		default:
			_, _ = w.Write([]byte("not an image"))
		}
	}))
	defer srv.Close()

	client := New(Options{HTTPClient: srv.Client(), APIBaseURL: srv.URL, RetryPause: -1})
	raw, err := client.FetchAvatar(context.Background(), "/bfs/face/ok.png")
	if err != nil || len(raw) == 0 {
		t.Fatalf("FetchAvatar png = %d bytes, err=%v", len(raw), err)
	}
	webpRaw, err := client.FetchAvatar(context.Background(), "/bfs/face/ok.webp")
	if err != nil || len(webpRaw) == 0 {
		t.Fatalf("FetchAvatar webp = %d bytes, err=%v", len(webpRaw), err)
	}
	if _, err := client.FetchAvatar(context.Background(), "/bfs/face/broken.txt"); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("FetchAvatar non-image err = %v, want ErrBadResponse", err)
	}
}

func TestParseUIDAndNormalizeAvatarURL(t *testing.T) {
	for _, raw := range []string{"672328094", "https://space.bilibili.com/672328094?spm_id_from=333", "space.bilibili.com/672328094"} {
		if got, err := ParseUID(raw); err != nil || got != 672328094 {
			t.Fatalf("ParseUID(%q) = %d, %v", raw, got, err)
		}
	}
	if _, err := ParseUID("space.bilibili.com/not-a-number"); err == nil {
		t.Fatal("invalid UID accepted")
	}

	cases := []struct{ in, want string }{
		{"http://i0.hdslb.com/a.png", "https://i0.hdslb.com/a.png"},
		{"//i0.hdslb.com/a.png", "https://i0.hdslb.com/a.png"},
		{"/bfs/face/1.png", "https://api.example.test/bfs/face/1.png"},
		{"https://i0.hdslb.com/a.png", "https://i0.hdslb.com/a.png"},
		{"", ""},
	}
	for _, c := range cases {
		if got := NormalizeAvatarURL(c.in, "https://api.example.test"); got != c.want {
			t.Errorf("NormalizeAvatarURL(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFeedRejectionNamesTheBlock(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{-412, "blocked"},
		{RiskControlCode, "signature"},
		{-509, "-509"},
	}
	for _, c := range cases {
		if got := FeedRejection(c.code, ""); !strings.Contains(got, c.want) {
			t.Errorf("FeedRejection(%d) = %q, want it to mention %q", c.code, got, c.want)
		}
	}
}
