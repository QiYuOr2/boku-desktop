// Package bilibiliclient 是一个零外部依赖（仅使用 Go 标准库）的 Bilibili 公开 Web API 请求库。
//
// 封装能力：
//   - 匿名浏览器身份（buvid3/buvid4 等设备 cookie）与一致指纹请求头
//   - WBI 密钥缓存、查询参数签名与 -352 风控自愈
//   - 批量直播间状态与基础资料查询（/room/v1/Room/get_status_info_by_uids）
//   - UP 空间公开动态流（/x/polymer/web-dynamic/v1/feed/space，含空列表重试与置顶过滤）
//   - UP 公开名片查询（/x/web-interface/card）与头像下载校验
//
// 本包不依赖任何业务框架或第三方模块，可直接复用于任意 Go 项目。
package bilibiliclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultAPIBaseURL  = "https://api.bilibili.com"
	DefaultLiveBaseURL = "https://api.live.bilibili.com"
	DefaultWebBaseURL  = "https://www.bilibili.com/"
	DefaultTimeout     = 10 * time.Second
	DefaultMaxBytes    = 1 << 20 // 1 MiB
	defaultRetryPause  = 400 * time.Millisecond

	// DynamicFeedPath 是 space feed，唯一能在未登录下返回 UP 最新动态的接口（受 WBI 签名保护）。
	DynamicFeedPath = "/x/polymer/web-dynamic/v1/feed/space"

	// LiveStatusPath 支持通过多个 uids[] 参数在一次请求内批量查询多位 UP 的开播状态与基础资料。
	LiveStatusPath = "/room/v1/Room/get_status_info_by_uids"

	// CreatorCardPath 是轻量公开名片接口，用于在 UP 既未开通直播间又暂无公开动态时补全昵称与头像。
	CreatorCardPath = "/x/web-interface/card"

	// NavPath 是 WBI 密钥所在，无需会话即可应答。
	NavPath = "/x/web-interface/nav"

	// RiskControlCode 是 B 站的「签名被拒」码。密钥大约每天轮换，客户端会用新密钥重试一次。
	RiskControlCode = -352

	// FeedAttempts 限制空动态列表在被采信前重试多少次。
	FeedAttempts = 3
)

var (
	// ErrInvalidArgument 表示调用方传入了无效参数（如非正数 UID 或空地址）。
	ErrInvalidArgument = errors.New("bilibiliclient: invalid argument")
	// ErrBadResponse 表示上游返回了无法解析、结构不符或被业务码拒绝的应答。
	ErrBadResponse = errors.New("bilibiliclient: bad response")
	// ErrUnauthorized 表示上游返回 401/403 鉴权拒绝。
	ErrUnauthorized = errors.New("bilibiliclient: unauthorized")
	// ErrRateLimited 表示上游返回 429 限流。
	ErrRateLimited = errors.New("bilibiliclient: rate limited")
	// ErrUnavailable 表示网络不可达或上游 5xx。
	ErrUnavailable = errors.New("bilibiliclient: unavailable")
	// ErrTimeout 表示请求超时或上下文被取消。
	ErrTimeout = errors.New("bilibiliclient: timeout")
)

// BadResponseError 携带结构化的上游异常信息（响应片段裁剪至 ≤512 字节）。
type BadResponseError struct {
	Endpoint   string
	StatusCode int
	Code       int
	Reason     string
	Snippet    string
}

func (e *BadResponseError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("bilibili: %s (HTTP %d)", e.Reason, e.StatusCode)
	}
	return fmt.Sprintf("bilibili: %s", e.Reason)
}

func (e *BadResponseError) Unwrap() error { return ErrBadResponse }

// Options 配置一个独立的零依赖 Bilibili API 客户端。
type Options struct {
	// HTTPClient 为底层传输层，可注入自定义代理/Transport；为 nil 时使用默认 http.Client。
	HTTPClient  *http.Client
	APIBaseURL  string
	LiveBaseURL string
	WebBaseURL  string
	NavURL      string
	Timeout     time.Duration
	MaxBytes    int64
	Now         func() time.Time
	// RetryPause 控制空动态重试之间的停顿；未设置时默认 400ms，设为负数表示不等待（便于测试）。
	RetryPause time.Duration
}

// Client 是可并发复用的 Bilibili 公开 API 客户端，内部维护匿名会话与 WBI 密钥缓存。
type Client struct {
	http        *http.Client
	apiBaseURL  string
	liveBaseURL string
	timeout     time.Duration
	maxBytes    int64
	now         func() time.Time
	retryPause  time.Duration
	session     *session
}

// New 创建一个零依赖的 Bilibili API 客户端。传入零值 Options{} 即可开箱使用。
func New(opts Options) *Client {
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{}
	}
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = DefaultAPIBaseURL
	}
	liveBase := strings.TrimRight(strings.TrimSpace(opts.LiveBaseURL), "/")
	if liveBase == "" {
		liveBase = DefaultLiveBaseURL
	}
	webBase := strings.TrimSpace(opts.WebBaseURL)
	if webBase == "" {
		webBase = DefaultWebBaseURL
	}
	navURL := strings.TrimSpace(opts.NavURL)
	if navURL == "" {
		navURL = apiBase + NavPath
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	retryPause := opts.RetryPause
	switch {
	case retryPause == 0:
		retryPause = defaultRetryPause
	case retryPause < 0:
		retryPause = 0
	}
	c := &Client{
		http:        hc,
		apiBaseURL:  apiBase,
		liveBaseURL: liveBase,
		timeout:     timeout,
		maxBytes:    maxBytes,
		now:         now,
		retryPause:  retryPause,
	}
	c.session = newSession(c, webBase, navURL, func() time.Time { return c.now() })
	return c
}

type rawResponse struct {
	StatusCode int
	Payload    []byte
	Cookies    []string
}

func (c *Client) get(ctx context.Context, endpoint string, headers map[string]string) (rawResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return rawResponse{}, fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || reqCtx.Err() != nil {
			return rawResponse{}, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return rawResponse{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, c.maxBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || reqCtx.Err() != nil {
			return rawResponse{}, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return rawResponse{}, fmt.Errorf("%w: read response body: %v", ErrUnavailable, err)
	}
	if int64(len(body)) > c.maxBytes {
		return rawResponse{}, badWithStatus(endpoint, resp.StatusCode, "response exceeded size limit", body)
	}
	cookies := make([]string, 0, len(resp.Cookies()))
	for _, ck := range resp.Cookies() {
		cookies = append(cookies, ck.Name+"="+ck.Value)
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return rawResponse{}, fmt.Errorf("%w: HTTP %d", ErrUnauthorized, resp.StatusCode)
	case resp.StatusCode == http.StatusTooManyRequests:
		return rawResponse{}, fmt.Errorf("%w: HTTP 429", ErrRateLimited)
	case resp.StatusCode >= 500:
		return rawResponse{}, fmt.Errorf("%w: HTTP %d", ErrUnavailable, resp.StatusCode)
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return rawResponse{}, badWithStatus(endpoint, resp.StatusCode, fmt.Sprintf("HTTP %d", resp.StatusCode), body)
	}
	return rawResponse{StatusCode: resp.StatusCode, Payload: body, Cookies: cookies}, nil
}

// SpaceURL 返回 UP 主 B 站个人空间主页地址。
func SpaceURL(uid int64) string {
	return fmt.Sprintf("https://space.bilibili.com/%d", uid)
}

// LiveRoomURL 返回 B 站直播间地址。
func LiveRoomURL(roomID int64) string {
	return fmt.Sprintf("https://live.bilibili.com/%d", roomID)
}

// ParseUID 解析用户输入的纯数字 UID 或 B 站个人空间链接。
func ParseUID(raw string) (int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, fmt.Errorf("%w: bilibili UID is empty", ErrInvalidArgument)
	}
	for _, prefix := range []string{"https://", "http://"} {
		trimmed = strings.TrimPrefix(trimmed, prefix)
	}
	trimmed = strings.TrimPrefix(trimmed, "space.bilibili.com/")
	if idx := strings.IndexAny(trimmed, "/?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	id, err := strconv.ParseInt(strings.TrimSpace(trimmed), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: invalid bilibili UID %q", ErrInvalidArgument, raw)
	}
	return id, nil
}

// NormalizeAvatarURL 把 B 站接口返回的头像地址标准化为可请求的 HTTPS URL。
func (c *Client) NormalizeAvatarURL(raw string) string {
	return NormalizeAvatarURL(raw, c.apiBaseURL)
}

// NormalizeAvatarURL 把协议相对、主机相对或明文 http:// 头像地址转为完整可抓取地址。
func NormalizeAvatarURL(raw, apiBaseURL string) string {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return ""
	case strings.HasPrefix(raw, "//"):
		return "https:" + raw
	case strings.HasPrefix(raw, "/"):
		return strings.TrimRight(apiBaseURL, "/") + raw
	case strings.HasPrefix(raw, "http://"):
		return "https://" + strings.TrimPrefix(raw, "http://")
	}
	return raw
}

// FeedRejection 把 B 站的业务码变成可读拒绝原因：-412 为风控拦截，-352 为签名被拒。
func FeedRejection(code int, message string) string {
	switch code {
	case -412:
		return fmt.Sprintf("code %d (the request was blocked)", code)
	case RiskControlCode:
		return fmt.Sprintf("code %d (the signature was not accepted)", code)
	}
	if message = strings.TrimSpace(message); message != "" && message != "0" {
		return fmt.Sprintf("code %d: %s", code, message)
	}
	return fmt.Sprintf("code %d", code)
}

func rejected(what string, code int, message string) string {
	if message = strings.TrimSpace(message); message != "" && message != "0" {
		return fmt.Sprintf("%s returned code %d: %s", what, code, message)
	}
	return fmt.Sprintf("%s returned code %d", what, code)
}

func snippet(payload []byte) string {
	const limit = 512
	if len(payload) == 0 {
		return ""
	}
	if len(payload) > limit {
		payload = payload[:limit]
	}
	return strings.TrimSpace(string(payload))
}

func bad(reason string, payload []byte) error {
	return &BadResponseError{
		Reason:  reason,
		Snippet: snippet(payload),
	}
}

func badWithStatus(endpoint string, status int, reason string, payload []byte) error {
	return &BadResponseError{
		Endpoint:   endpoint,
		StatusCode: status,
		Reason:     reason,
		Snippet:    snippet(payload),
	}
}

func badRejected(what, reason string, code int, payload []byte) error {
	return &BadResponseError{
		Code:    code,
		Reason:  what + " returned " + reason,
		Snippet: snippet(payload),
	}
}
