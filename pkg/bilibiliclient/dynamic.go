package bilibiliclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DynamicPost 描述从 B 站空间动态流解码出的一条公开动态。
type DynamicPost struct {
	ID          string
	Author      CreatorProfile
	Kind        string
	Summary     string
	URL         string
	PublishedAt time.Time
}

// FetchDynamics 获取指定 UP 主最新的若干条公开动态（自动跳过置顶帖）。
func (c *Client) FetchDynamics(ctx context.Context, uid int64, count int) ([]DynamicPost, error) {
	if uid <= 0 {
		return nil, fmt.Errorf("%w: bilibili UID must be positive", ErrInvalidArgument)
	}
	payload, err := c.fetchFeed(ctx, uid)
	if err != nil {
		return nil, err
	}
	return DecodeDynamics(uid, payload, count)
}

func (c *Client) fetchFeed(ctx context.Context, uid int64) ([]byte, error) {
	c.session.ensureCookies(ctx)
	params := map[string]string{
		"host_mid": strconv.FormatInt(uid, 10),
		"platform": "web",
		"features": "itemOpusStyle",
	}
	var lastErr error
	var lastEmpty []byte
	for attempt := 0; attempt < FeedAttempts; attempt++ {
		if attempt > 0 && c.retryPause > 0 {
			if err := sleepContext(ctx, c.retryPause); err != nil {
				return nil, err
			}
		}
		endpoint, ok := c.session.signedURL(ctx, c.apiBaseURL, DynamicFeedPath, params)
		if !ok {
			return nil, badRejected("dynamic API", "the WBI keys could not be read", 0, nil)
		}
		result, err := c.get(ctx, endpoint, c.session.headers())
		if err != nil {
			lastErr = err
			if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrBadResponse) {
				return nil, err
			}
			continue
		}
		c.session.absorbCookies(result.Cookies)
		code, message, empty := inspectFeed(result.Payload)
		if code == RiskControlCode {
			c.session.invalidateKeys()
			lastErr = badRejected("dynamic API", fmt.Sprintf("code %d", code), code, result.Payload)
			continue
		}
		if code != 0 {
			return nil, badRejected("dynamic API", FeedRejection(code, message), code, result.Payload)
		}
		if empty {
			lastErr, lastEmpty = nil, result.Payload
			continue
		}
		return result.Payload, nil
	}
	if lastEmpty != nil {
		return lastEmpty, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, nil
}

func inspectFeed(payload []byte) (code int, message string, empty bool) {
	var page struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Items []json.RawMessage `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &page); err != nil {
		return 0, "", false
	}
	return page.Code, page.Message, len(page.Data.Items) == 0
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("%w: %v", ErrTimeout, ctx.Err())
	case <-timer.C:
		return nil
	}
}

type dynamicPage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Items []dynamicItem `json:"items"`
	} `json:"data"`
}

type dynamicItem struct {
	ID      string          `json:"id_str"`
	Type    string          `json:"type"`
	Modules dynamicItemBody `json:"modules"`
}

type dynamicItemBody struct {
	Author  dynamicAuthor  `json:"module_author"`
	Dynamic dynamicContent `json:"module_dynamic"`
	Tag     *struct {
		Text string `json:"text"`
	} `json:"module_tag"`
}

func (v dynamicItem) pinned() bool {
	return v.Modules.Tag != nil && strings.TrimSpace(v.Modules.Tag.Text) != ""
}

type dynamicAuthor struct {
	MID   flexInt64 `json:"mid"`
	Name  string    `json:"name"`
	Face  string    `json:"face"`
	PubTS flexInt64 `json:"pub_ts"`
}

type flexInt64 int64

func (v *flexInt64) UnmarshalJSON(data []byte) error {
	text := strings.Trim(strings.TrimSpace(string(data)), `"`)
	if text == "" || text == "null" {
		*v = 0
		return nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		*v = 0
		return nil
	}
	*v = flexInt64(n)
	return nil
}

type dynamicContent struct {
	Desc struct {
		Text string `json:"text"`
	} `json:"desc"`
	Major struct {
		Archive dynamicEntry `json:"archive"`
		Opus    dynamicEntry `json:"opus"`
		Article dynamicEntry `json:"article"`
		Draw    dynamicEntry `json:"draw"`
		Live    dynamicEntry `json:"live"`
		Common  dynamicEntry `json:"common"`
		PGC     dynamicEntry `json:"pgc"`
	} `json:"major"`
}

type dynamicEntry struct {
	BVID    string `json:"bvid"`
	Title   string `json:"title"`
	JumpURL string `json:"jump_url"`
	Summary struct {
		Text string `json:"text"`
	} `json:"summary"`
	Desc string `json:"desc"`
}

func (c dynamicContent) preview() string {
	if text := oneLine(c.Desc.Text); text != "" {
		return text
	}
	entries := []dynamicEntry{c.Major.Opus, c.Major.Archive, c.Major.Article, c.Major.Draw, c.Major.Live, c.Major.PGC, c.Major.Common}
	for _, entry := range entries {
		if text := entry.preview(); text != "" {
			return text
		}
	}
	switch {
	case c.Major.Live.JumpURL != "":
		return "正在直播"
	case c.Major.Archive.BVID != "":
		return "发布了新视频"
	case c.Major.Article.JumpURL != "":
		return "发布了新专栏"
	case c.Major.Opus.JumpURL != "" || c.Major.Draw.JumpURL != "":
		return "发布了图片动态"
	}
	return ""
}

func (e dynamicEntry) preview() string {
	if text := oneLine(e.Summary.Text); text != "" {
		return text
	}
	if text := oneLine(e.Title); text != "" {
		return text
	}
	return oneLine(e.Desc)
}

// DecodeDynamics 将 space feed 原始 JSON 解码为至多 count 条非置顶动态。
func DecodeDynamics(uid int64, payload []byte, count int) ([]DynamicPost, error) {
	var page dynamicPage
	if err := json.Unmarshal(payload, &page); err != nil {
		return nil, bad("dynamic is not an object", payload)
	}
	if page.Code != 0 {
		return nil, badRejected("dynamic API", FeedRejection(page.Code, page.Message), page.Code, payload)
	}
	if len(page.Data.Items) == 0 {
		return nil, nil
	}
	posts := make([]dynamicItem, 0, len(page.Data.Items))
	for _, item := range page.Data.Items {
		if item.pinned() {
			continue
		}
		posts = append(posts, item)
	}
	if len(posts) == 0 {
		return nil, nil
	}
	if count < 1 {
		count = 1
	}
	if count > len(posts) {
		count = len(posts)
	}
	items := make([]DynamicPost, 0, count)
	for _, v := range posts[:count] {
		a := v.Modules.Author
		if int64(a.MID) != uid || strings.TrimSpace(a.Name) == "" || a.PubTS <= 0 || strings.TrimSpace(v.ID) == "" {
			return nil, bad("dynamic has no valid author", payload)
		}
		content := v.Modules.Dynamic
		summary := content.preview()
		if summary == "" {
			summary = "发布了新动态"
		}
		jump := "https://t.bilibili.com/" + v.ID
		for _, candidate := range []string{content.Major.Archive.JumpURL, content.Major.Opus.JumpURL, content.Major.Article.JumpURL, content.Major.Live.JumpURL} {
			if candidate = strings.TrimSpace(candidate); candidate != "" {
				jump = absoluteURL(candidate)
				break
			}
		}
		if jump == "https://t.bilibili.com/"+v.ID {
			if bvid := strings.TrimSpace(content.Major.Archive.BVID); bvid != "" {
				jump = "https://www.bilibili.com/video/" + bvid
			}
		}
		items = append(items, DynamicPost{
			ID: v.ID,
			Author: CreatorProfile{
				UID:       uid,
				Name:      strings.TrimSpace(a.Name),
				AvatarURL: strings.TrimSpace(a.Face),
			},
			Kind:        dynamicKind(v.Type, content),
			Summary:     summary,
			URL:         jump,
			PublishedAt: time.Unix(int64(a.PubTS), 0).UTC(),
		})
	}
	return items, nil
}

func dynamicKind(rawType string, content dynamicContent) string {
	switch {
	case strings.Contains(rawType, "AV") || content.Major.Archive.BVID != "":
		return "视频"
	case content.Major.Live.JumpURL != "":
		return "直播"
	case strings.Contains(rawType, "ARTICLE") || content.Major.Article.JumpURL != "":
		return "专栏"
	case content.Major.Opus.JumpURL != "" || content.Major.Draw.JumpURL != "":
		return "图文"
	case strings.Contains(rawType, "FORWARD"):
		return "转发"
	}
	return "动态"
}

func absoluteURL(raw string) string {
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(StripEmotes(text)), " ")
}

// StripEmotes 删除 B 站方括号表情占位符。
func StripEmotes(text string) string {
	if !strings.Contains(text, "[") {
		return text
	}
	var out strings.Builder
	for {
		open := strings.IndexByte(text, '[')
		if open < 0 {
			out.WriteString(text)
			break
		}
		end := strings.IndexByte(text[open:], ']')
		if end < 0 {
			out.WriteString(text)
			break
		}
		out.WriteString(text[:open])
		text = text[open+end+1:]
	}
	return out.String()
}
