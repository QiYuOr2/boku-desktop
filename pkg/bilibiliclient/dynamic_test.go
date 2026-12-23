package bilibiliclient

import (
	"errors"
	"strconv"
	"strings"
	"testing"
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

func feedItem(body string) string {
	return `{"code":0,"message":"0","data":{"items":[{"id_str":"1","type":"DYNAMIC_TYPE_WORD","modules":{` +
		`"module_author":{"mid":1,"name":"UP","face":"","pub_ts":1700000000},` + body + `}}]}}`
}

func TestEveryKindHasAPreview(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		want    string
		wantNot string
	}{
		{
			name: "video title",
			body: `"module_dynamic":{"desc":null,"major":{"archive":{"bvid":"BV1x","title":"视频标题","jump_url":"//www.bilibili.com/video/BV1x"}}}`,
			want: "视频标题",
		},
		{
			name: "opus summary",
			body: `"module_dynamic":{"desc":null,"major":{"opus":{"jump_url":"//www.bilibili.com/opus/1","title":"","summary":{"text":"今天天气很好"}}}}`,
			want: "今天天气很好",
		},
		{
			name: "desc beats archive title",
			body: `"module_dynamic":{"desc":{"text":"说点什么"},"major":{"archive":{"bvid":"BV1x","title":"视频标题","jump_url":"//www.bilibili.com/video/BV1x"}}}`,
			want: "说点什么",
		},
		{
			name: "emotes-only opus",
			body: `"module_dynamic":{"desc":null,"major":{"opus":{"jump_url":"//www.bilibili.com/opus/1","summary":{"text":"[表情包_捏捏][表情包_捏捏]"}}}}`,
			want: "发布了图片动态",
		},
		{
			name: "live card title",
			body: `"module_dynamic":{"desc":null,"major":{"live":{"title":"正在直播：一起玩游戏","jump_url":"//live.bilibili.com/1"}}}`,
			want: "正在直播：一起玩游戏",
		},
		{
			name: "article title",
			body: `"module_dynamic":{"desc":null,"major":{"article":{"title":"专栏标题","jump_url":"//www.bilibili.com/read/cv1"}}}`,
			want: "专栏标题",
		},
		{
			name:    "emote placeholders stripped",
			body:    `"module_dynamic":{"desc":{"text":"[tv_微笑]今天真开心[tv_点赞]"},"major":null}`,
			want:    "今天真开心",
			wantNot: "[tv_微笑]",
		},
		{
			name: "forward text",
			body: `"module_dynamic":{"desc":{"text":"转发一下"},"major":null}`,
			want: "转发一下",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := DecodeDynamics(1, []byte(feedItem(tc.body)), 1)
			if err != nil {
				t.Fatalf("decode = %v", err)
			}
			if len(items) != 1 {
				t.Fatalf("items = %d, want 1", len(items))
			}
			if got := items[0].Summary; got != tc.want {
				t.Errorf("preview = %q, want %q", got, tc.want)
			}
			if tc.wantNot != "" && strings.Contains(items[0].Summary, tc.wantNot) {
				t.Errorf("preview = %q, want it free of %q", items[0].Summary, tc.wantNot)
			}
		})
	}
}

func TestPreviewLinksPointAtTheEntry(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"video", `"module_dynamic":{"major":{"archive":{"bvid":"BV1x","title":"t","jump_url":"//www.bilibili.com/video/BV1x"}}}`, "https://www.bilibili.com/video/BV1x"},
		{"opus", `"module_dynamic":{"major":{"opus":{"jump_url":"//www.bilibili.com/opus/9"}}}`, "https://www.bilibili.com/opus/9"},
		{"article", `"module_dynamic":{"major":{"article":{"jump_url":"//www.bilibili.com/read/cv9"}}}`, "https://www.bilibili.com/read/cv9"},
		{"live", `"module_dynamic":{"major":{"live":{"jump_url":"//live.bilibili.com/9"}}}`, "https://live.bilibili.com/9"},
		{"fallback", `"module_dynamic":{}`, "https://t.bilibili.com/1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := DecodeDynamics(1, []byte(feedItem(tc.body)), 1)
			if err != nil {
				t.Fatal(err)
			}
			if got := items[0].URL; got != tc.want {
				t.Errorf("url = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicKindLabelsThePost(t *testing.T) {
	cases := []struct{ name, rawType, body, want string }{
		{"video", "DYNAMIC_TYPE_AV", `"module_dynamic":{"major":{"archive":{"bvid":"BV1x"}}}`, "视频"},
		{"opus", "DYNAMIC_TYPE_DRAW", `"module_dynamic":{"major":{"opus":{"jump_url":"x"}}}`, "图文"},
		{"article", "DYNAMIC_TYPE_ARTICLE", `"module_dynamic":{"major":{"article":{"jump_url":"x"}}}`, "专栏"},
		{"forward", "DYNAMIC_TYPE_FORWARD", `"module_dynamic":{"desc":{"text":"t"}}`, "转发"},
		{"word", "DYNAMIC_TYPE_WORD", `"module_dynamic":{"desc":{"text":"t"}}`, "动态"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := `{"code":0,"data":{"items":[{"id_str":"1","type":"` + tc.rawType + `","modules":{"module_author":{"mid":1,"name":"UP","pub_ts":1700000000},` + tc.body + `}}]}}`
			items, err := DecodeDynamics(1, []byte(payload), 1)
			if err != nil {
				t.Fatal(err)
			}
			if got := items[0].Kind; got != tc.want {
				t.Errorf("kind = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPinnedPostsAreSkipped(t *testing.T) {
	pinned := `{"id_str":"pin","type":"DYNAMIC_TYPE_DRAW","modules":{"module_author":{"mid":1,"name":"UP","pub_ts":1600000000},"module_tag":{"text":"置顶"},"module_dynamic":{"major":{"opus":{"jump_url":"//www.bilibili.com/opus/1","summary":{"text":"很早的置顶动态"}}}}}}`
	fresh := itemJSON("fresh", "DYNAMIC_TYPE_AV", 1, "UP", "", 1700000000, "", "BV1", "新视频")
	items, err := DecodeDynamics(1, []byte(feedJSON(pinned+","+fresh)), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Summary != "新视频" {
		t.Fatalf("items = %#v, want fresh video", items)
	}
}

func TestDecodeDynamicsMalformedAndEdgeCases(t *testing.T) {
	if _, err := DecodeDynamics(1, []byte("{broken"), 1); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("malformed json err = %v, want ErrBadResponse", err)
	}
	if _, err := DecodeDynamics(1, []byte(feedJSON(itemJSON("1", "DYNAMIC_TYPE_WORD", 2, "别人", "", 1700000000, "动态", "", ""))), 1); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("wrong author err = %v, want ErrBadResponse", err)
	}
	strTS := `{"code":0,"message":"0","data":{"items":[{"id_str":"1","type":"DYNAMIC_TYPE_WORD","modules":{"module_author":{"mid":"1","name":"UP","face":"","pub_ts":"1700000000"},"module_dynamic":{"desc":{"text":"动态"}}}}]}}`
	items, err := DecodeDynamics(1, []byte(strTS), 1)
	if err != nil || len(items) != 1 || items[0].PublishedAt.Unix() != 1700000000 {
		t.Fatalf("string ts items=%#v err=%v", items, err)
	}
	badTS := `{"code":0,"message":"0","data":{"items":[{"id_str":"1","type":"DYNAMIC_TYPE_WORD","modules":{"module_author":{"mid":1,"name":"UP","face":"","pub_ts":"yesterday"},"module_dynamic":{"desc":{"text":"动态"}}}}]}}`
	if _, err := DecodeDynamics(1, []byte(badTS), 1); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("bad ts err = %v, want ErrBadResponse", err)
	}
}

func TestStripEmotes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"[tv_微笑]你好", "你好"},
		{"你好[tv_微笑]", "你好"},
		{"a[b]c[d]e", "ace"},
		{"没有表情", "没有表情"},
		{"[未闭合", "[未闭合"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := StripEmotes(tc.in); got != tc.want {
			t.Errorf("StripEmotes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
