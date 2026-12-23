package bilibiliclient

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	browserUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36"
	browserSecChUa   = `"Not;A=Brand";v="99", "Google Chrome";v="138", "Chromium";v="138"`
)

type session struct {
	client     *Client
	webBaseURL string
	navURL     string
	now        func() time.Time

	mu       sync.Mutex
	cookies  map[string]string
	keys     wbiKeys
	keysTime time.Time
}

func newSession(client *Client, webBaseURL, navURL string, now func() time.Time) *session {
	return &session{
		client:     client,
		webBaseURL: webBaseURL,
		navURL:     navURL,
		now:        now,
		cookies:    make(map[string]string),
	}
}

// BrowserHeaders 返回每个 B 站公开 Web API 请求携带的标准浏览器身份头。
func BrowserHeaders() map[string]string {
	return map[string]string{
		"User-Agent":         browserUserAgent,
		"Accept":             "application/json, text/plain, */*",
		"Origin":             "https://www.bilibili.com",
		"Referer":            "https://www.bilibili.com/",
		"sec-ch-ua":          browserSecChUa,
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": `"Linux"`,
		"sec-fetch-dest":     "empty",
		"sec-fetch-mode":     "cors",
		"sec-fetch-site":     "same-site",
		"priority":           "u=1, i",
	}
}

func (s *session) headers() map[string]string {
	h := BrowserHeaders()
	s.mu.Lock()
	cookie := s.cookieHeaderLocked()
	s.mu.Unlock()
	if cookie != "" {
		h["Cookie"] = cookie
	}
	return h
}

func (s *session) cookieHeaderLocked() string {
	if len(s.cookies) == 0 {
		return ""
	}
	names := make([]string, 0, len(s.cookies))
	for name := range s.cookies {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, name+"="+s.cookies[name])
	}
	return strings.Join(parts, "; ")
}

func (s *session) ensureCookies(ctx context.Context) {
	s.mu.Lock()
	have := len(s.cookies) > 0
	s.mu.Unlock()
	if have {
		return
	}
	result, err := s.client.get(ctx, s.webBaseURL, BrowserHeaders())
	if err != nil {
		return
	}
	s.absorbCookies(result.Cookies)
}

func (s *session) absorbCookies(pairs []string) {
	if len(pairs) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, pair := range pairs {
		name, value, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if name == "" || value == "" || !anonymousCookie(name) {
			continue
		}
		s.cookies[name] = value
	}
}

func anonymousCookie(name string) bool {
	switch name {
	case "buvid3", "buvid4", "b_nut", "buvid_fp", "_uuid", "b_lsid":
		return true
	}
	return false
}

func (s *session) wbiKeysFor(ctx context.Context) (wbiKeys, bool) {
	s.mu.Lock()
	keys, at := s.keys, s.keysTime
	s.mu.Unlock()
	if keys.valid() && s.now().Sub(at) < 6*time.Hour {
		return keys, true
	}
	fresh, err := s.fetchWBIKeys(ctx)
	if err != nil {
		return keys, keys.valid()
	}
	s.mu.Lock()
	s.keys, s.keysTime = fresh, s.now()
	s.mu.Unlock()
	return fresh, true
}

func (s *session) invalidateKeys() {
	s.mu.Lock()
	s.keys, s.keysTime = wbiKeys{}, time.Time{}
	s.mu.Unlock()
}

type navResponse struct {
	Code int `json:"code"`
	Data struct {
		WBIImg struct {
			ImgURL string `json:"img_url"`
			SubURL string `json:"sub_url"`
		} `json:"wbi_img"`
	} `json:"data"`
}

func (s *session) fetchWBIKeys(ctx context.Context) (wbiKeys, error) {
	result, err := s.client.get(ctx, s.navURL, s.headers())
	if err != nil {
		return wbiKeys{}, err
	}
	s.absorbCookies(result.Cookies)
	var nav navResponse
	if err := json.Unmarshal(result.Payload, &nav); err != nil {
		return wbiKeys{}, fmt.Errorf("the nav answer is not an object: %w", err)
	}
	keys := wbiKeys{imgKey: keyFromURL(nav.Data.WBIImg.ImgURL), subKey: keyFromURL(nav.Data.WBIImg.SubURL)}
	if !keys.valid() {
		return wbiKeys{}, fmt.Errorf("the nav answer carries no WBI keys")
	}
	return keys, nil
}

func keyFromURL(raw string) string {
	if i := strings.LastIndex(raw, "/"); i >= 0 {
		raw = raw[i+1:]
	}
	if i := strings.LastIndex(raw, "."); i >= 0 {
		raw = raw[:i]
	}
	return raw
}

func (s *session) signedURL(ctx context.Context, base, path string, params map[string]string) (string, bool) {
	keys, ok := s.wbiKeysFor(ctx)
	if !ok {
		return "", false
	}
	return base + path + "?" + signWBI(params, keys, s.now()), true
}
