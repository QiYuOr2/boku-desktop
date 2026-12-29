package clipboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"boku/internal/domain"
	"boku/internal/kit"
	"boku/internal/platform/httpc"
)

const (
	syncDeviceCredentialKey = "bokuSync.deviceCredential"
	syncClipboardTimeout    = 20 * time.Second
	syncImageUploadTimeout  = 60 * time.Second
	syncClipboardMaxBytes   = 4 * 1024 * 1024
)

// RawRequester 是剪贴板云同步对 platform/httpc 的窄接口。
type RawRequester interface {
	Raw(ctx context.Context, method, endpoint string, headers map[string]string, body []byte, opts httpc.RawOptions) (httpc.RawResponse, error)
}

// SSERequester 是剪贴板云同步对长连接 SSE 的窄接口。
type SSERequester interface {
	StreamSSE(ctx context.Context, endpoint string, headers map[string]string, onEvent func(event, data string)) error
}

// CloudSync 复用 Boku 同步服务的地址与设备凭据，负责跨端剪贴板 / 闪传条目的上传、拉取与 SSE 监听。
type CloudSync struct {
	getEndpoint func() (string, bool)
	secrets     domain.SecretStore
	http        RawRequester
	sse         SSERequester
}

func NewCloudSync(getEndpoint func() (string, bool), secrets domain.SecretStore, http RawRequester, sse SSERequester) *CloudSync {
	return &CloudSync{
		getEndpoint: getEndpoint,
		secrets:     secrets,
		http:        http,
		sse:         sse,
	}
}

type wireClipboardImageMeta struct {
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
}

type wireClipboardItem struct {
	ID           string                  `json:"id"`
	Kind         string                  `json:"kind"`
	ContentHash  string                  `json:"contentHash"`
	Text         string                  `json:"text,omitempty"`
	Display      string                  `json:"display,omitempty"`
	Image        *wireClipboardImageMeta `json:"image,omitempty"`
	SourceDevice string                  `json:"sourceDevice,omitempty"`
	CopiedAt     time.Time               `json:"copiedAt"`
	ExpiresAt    time.Time               `json:"expiresAt"`
}

type wireClipboardCreateRequest struct {
	ID          string                  `json:"id"`
	Kind        string                  `json:"kind"`
	ContentHash string                  `json:"contentHash"`
	Text        string                  `json:"text,omitempty"`
	Display     string                  `json:"display,omitempty"`
	Image       *wireClipboardImageMeta `json:"image,omitempty"`
	CopiedAt    time.Time               `json:"copiedAt"`
	MaxItems    int                     `json:"maxItems,omitempty"`
}

type wireClipboardPruneRequest struct {
	MaxItems int `json:"maxItems"`
}

type wireSignedUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

type wireClipboardCreateResponse struct {
	Status string            `json:"status"`
	Item   wireClipboardItem `json:"item"`
	Upload *wireSignedUpload `json:"upload,omitempty"`
}

type wireClipboardItemsResponse struct {
	Items []wireClipboardItem `json:"items"`
}

type wireClipboardImageURLResponse struct {
	ItemID    string    `json:"itemId"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
	SHA256    string    `json:"sha256"`
	Size      int64     `json:"size"`
	MimeType  string    `json:"mimeType"`
}

// Ready 报告是否已配置云同步服务地址与设备凭据。
func (c *CloudSync) Ready(ctx context.Context) bool {
	_, _, ok := c.ready(ctx)
	return ok
}

// PushEntry 将单条剪贴板记录推送至云端（支持 text/url/json/code 与 image；本地文件路径不支持跨机传输）。
func (c *CloudSync) PushEntry(ctx context.Context, entry domain.ClipboardEntry, imageBytes []byte) error {
	return c.PushEntryWithOptions(ctx, entry, imageBytes, 0, nil)
}

// PushEntryWithOptions 推送剪贴板记录，携带客户端保留范围 maxItems（10/30/50）与图片上传进度回调。
func (c *CloudSync) PushEntryWithOptions(ctx context.Context, entry domain.ClipboardEntry, imageBytes []byte, maxItems int, onProgress func(done, total int64)) error {
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return fmt.Errorf("%w: cloud sync is not configured", domain.ErrCredentialMissing)
	}
	if entry.Kind == domain.ClipKindFile {
		return fmt.Errorf("%w: local file paths cannot be synced across devices", domain.ErrUnsupportedClipboardFormat)
	}
	id := strings.ToLower(strings.TrimSpace(entry.ID))
	if !isCanonicalUUID(id) {
		generated, err := domain.NewID()
		if err != nil {
			return err
		}
		id = generated
	}
	copiedAt := entry.CopiedAt
	if copiedAt.IsZero() {
		copiedAt = time.Now().UTC()
	}

	req := wireClipboardCreateRequest{
		ID:          id,
		Kind:        string(entry.Kind),
		ContentHash: entryHash(entry),
		Display:     entry.Display,
		CopiedAt:    copiedAt.UTC(),
	}
	if maxItems > 0 && maxItems <= MaxHistorySize {
		req.MaxItems = maxItems
	}
	if entry.Kind == domain.ClipKindImage {
		if len(imageBytes) == 0 {
			return fmt.Errorf("%w: clipboard image bytes are missing", domain.ErrUnsupportedClipboardFormat)
		}
		if len(imageBytes) > domain.MaxClipImageBytes {
			return fmt.Errorf("%w: clipboard image exceeds 16 MiB", domain.ErrInvalidArgument)
		}
		sum := sha256.Sum256(imageBytes)
		shaHex := hex.EncodeToString(sum[:])
		if req.ContentHash == "" {
			req.ContentHash = "img:" + shaHex
		}
		req.Image = &wireClipboardImageMeta{
			SHA256:   shaHex,
			Size:     int64(len(imageBytes)),
			MimeType: detectClipboardImageMIME(imageBytes),
		}
	} else {
		text := entry.Content
		if strings.TrimSpace(text) == "" {
			return fmt.Errorf("%w: clipboard text is empty", domain.ErrInvalidArgument)
		}
		if len(text) > domain.MaxClipTextBytes {
			text = truncateUTF8Bytes(text, domain.MaxClipTextBytes)
		}
		req.Text = text
		if req.Display == "" {
			req.Display = entry.Line()
		}
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	resp, err := c.http.Raw(ctx, "POST", baseURL+"/v1/clipboard/items", map[string]string{
		"Authorization": "Bearer " + cred,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
	}, body, httpc.RawOptions{Timeout: syncClipboardTimeout, MaxBytes: syncClipboardMaxBytes})
	if err != nil {
		return err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return formatClipboardSyncError("clipboard sync push", resp.Status, resp.Body)
	}
	var created wireClipboardCreateResponse
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return fmt.Errorf("clipboard sync push decode: %w", err)
	}
	if created.Status == "upload_required" {
		if created.Upload == nil || created.Upload.URL == "" || created.Upload.Method == "" {
			return fmt.Errorf("clipboard sync push: missing signed upload url")
		}
		upResp, err := c.http.Raw(ctx, created.Upload.Method, created.Upload.URL, created.Upload.Headers, imageBytes, httpc.RawOptions{
			Timeout:          syncImageUploadTimeout,
			MaxBytes:         64 << 10,
			OnUploadProgress: onProgress,
		})
		if err != nil {
			return err
		}
		if upResp.Status < 200 || upResp.Status > 299 {
			return fmt.Errorf("clipboard image upload: HTTP %d", upResp.Status)
		}
		completeURL := baseURL + "/v1/clipboard/items/" + url.PathEscape(created.Item.ID) + "/complete"
		if req.MaxItems > 0 {
			completeURL += fmt.Sprintf("?maxItems=%d", req.MaxItems)
		}
		compResp, err := c.http.Raw(ctx, "POST", completeURL, map[string]string{
			"Authorization": "Bearer " + cred,
			"Accept":        "application/json",
		}, nil, httpc.RawOptions{Timeout: syncClipboardTimeout, MaxBytes: syncClipboardMaxBytes})
		if err != nil {
			return err
		}
		if compResp.Status < 200 || compResp.Status > 299 {
			return formatClipboardSyncError("clipboard image complete", compResp.Status, compResp.Body)
		}
	} else if entry.Kind == domain.ClipKindImage && onProgress != nil {
		total := int64(len(imageBytes))
		onProgress(total, total)
	}
	return nil
}

// Prune 通知服务端立即按客户端保留上限（10/30/50）裁剪云端记录与对应 R2 图片。
func (c *CloudSync) Prune(ctx context.Context, maxItems int) error {
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return nil
	}
	if maxItems <= 0 || maxItems > MaxHistorySize {
		maxItems = MaxHistorySize
	}
	body, err := json.Marshal(wireClipboardPruneRequest{MaxItems: maxItems})
	if err != nil {
		return err
	}
	resp, err := c.http.Raw(ctx, "POST", baseURL+"/v1/clipboard/prune", map[string]string{
		"Authorization": "Bearer " + cred,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
	}, body, httpc.RawOptions{Timeout: syncClipboardTimeout, MaxBytes: syncClipboardMaxBytes})
	if err != nil {
		return err
	}
	if resp.Status == 404 {
		return nil
	}
	if resp.Status < 200 || resp.Status > 299 {
		return formatClipboardSyncError("clipboard sync prune", resp.Status, resp.Body)
	}
	return nil
}

// Pull 从云端拉取最近 limit 条跨端剪贴板记录，并按需下载缺失的图片字节。
// hasImage 用于跳过本机已缓存的图片，避免重复下载。
func (c *CloudSync) Pull(ctx context.Context, limit int, hasImage func(ref string) bool) ([]domain.ClipboardEntry, map[string][]byte, error) {
	return c.PullWithProgress(ctx, limit, hasImage, nil)
}

// PullWithProgress 拉取云端剪贴板记录，并在下载缺失图片时通过 onDownloadProgress 报告实时字节进度。
func (c *CloudSync) PullWithProgress(ctx context.Context, limit int, hasImage func(ref string) bool, onDownloadProgress func(done, total int64)) ([]domain.ClipboardEntry, map[string][]byte, error) {
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return nil, nil, nil
	}
	if limit <= 0 || limit > MaxHistorySize {
		limit = MaxHistorySize
	}
	endpoint := fmt.Sprintf("%s/v1/clipboard/items?limit=%d", baseURL, limit)
	resp, err := c.http.Raw(ctx, "GET", endpoint, map[string]string{
		"Authorization": "Bearer " + cred,
		"Accept":        "application/json",
	}, nil, httpc.RawOptions{Timeout: syncClipboardTimeout, MaxBytes: syncClipboardMaxBytes})
	if err != nil {
		return nil, nil, err
	}
	if resp.Status == 404 {
		// 兼容尚未升级剪贴板中转接口的旧版 sync-server，不将云同步状态标为异常。
		return nil, nil, nil
	}
	if resp.Status < 200 || resp.Status > 299 {
		return nil, nil, formatClipboardSyncError("clipboard sync pull", resp.Status, resp.Body)
	}
	var decoded wireClipboardItemsResponse
	if err := json.Unmarshal(resp.Body, &decoded); err != nil {
		return nil, nil, fmt.Errorf("clipboard sync pull decode: %w", err)
	}
	entries := make([]domain.ClipboardEntry, 0, len(decoded.Items))
	images := make(map[string][]byte)
	for _, item := range decoded.Items {
		kind := domain.ClipKind(item.Kind)
		if !kind.Valid() || kind == domain.ClipKindFile || strings.TrimSpace(item.ID) == "" || item.CopiedAt.IsZero() {
			continue
		}
		entry := domain.ClipboardEntry{
			ID:          strings.ToLower(strings.TrimSpace(item.ID)),
			Kind:        kind,
			ContentHash: strings.TrimSpace(item.ContentHash),
			Display:     item.Display,
			CopiedAt:    item.CopiedAt.UTC(),
			CreatedAt:   item.CopiedAt.UTC(),
		}
		if kind == domain.ClipKindImage {
			if item.Image == nil || item.Image.SHA256 == "" || item.Image.Size <= 0 {
				continue
			}
			ref := item.Image.SHA256
			entry.ImageRef = ref
			entry.ImageBytes = int(item.Image.Size)
			if entry.Display == "" {
				entry.Display = "[图片]"
			}
			entry.Content = entry.Display
			if entry.ContentHash == "" {
				entry.ContentHash = "img:" + ref
			}
			alreadyCached := hasImage != nil && hasImage(ref)
			if !alreadyCached {
				if _, loaded := images[ref]; !loaded {
					data, err := c.downloadImage(ctx, baseURL, cred, entry.ID, item.Image.SHA256, item.Image.Size, onDownloadProgress)
					if err != nil {
						slog.Warn("download remote clipboard image failed", "event", "clipboard_image_download_failed", "error", err)
					} else {
						images[ref] = data
					}
				}
			}
		} else {
			if strings.TrimSpace(item.Text) == "" {
				continue
			}
			entry.Content = item.Text
			if entry.Display == "" {
				entry.Display = entry.Line()
			}
			// 统一归一化为本地文本哈希规则，避免与其他端（如未带 sha256: 前缀的历史条目）复制时产生重复记录。
			entry.ContentHash = kit.ClipContentHash(kit.ClipText(entry.Content))
		}
		entries = append(entries, entry)
	}
	return entries, images, nil
}

func (c *CloudSync) downloadImage(ctx context.Context, baseURL, cred, itemID, expectedSHA string, expectedSize int64, onProgress func(done, total int64)) ([]byte, error) {
	if onProgress != nil {
		onProgress(0, expectedSize)
	}
	urlEndpoint := baseURL + "/v1/clipboard/items/" + url.PathEscape(itemID) + "/image-url"
	resp, err := c.http.Raw(ctx, "GET", urlEndpoint, map[string]string{
		"Authorization": "Bearer " + cred,
		"Accept":        "application/json",
	}, nil, httpc.RawOptions{Timeout: syncClipboardTimeout, MaxBytes: 64 << 10})
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return nil, formatClipboardSyncError("clipboard image url", resp.Status, resp.Body)
	}
	var info wireClipboardImageURLResponse
	if err := json.Unmarshal(resp.Body, &info); err != nil || info.URL == "" {
		return nil, fmt.Errorf("clipboard image url decode failed")
	}
	var wrappedProgress func(done, total int64)
	if onProgress != nil {
		wrappedProgress = func(done, total int64) {
			if total <= 0 {
				total = expectedSize
			}
			onProgress(done, total)
		}
	}
	dl, err := c.http.Raw(ctx, "GET", info.URL, nil, nil, httpc.RawOptions{
		Timeout:            syncImageUploadTimeout,
		MaxBytes:           domain.MaxClipImageBytes + 1,
		OnDownloadProgress: wrappedProgress,
	})
	if err != nil {
		return nil, err
	}
	if dl.Status < 200 || dl.Status > 299 {
		return nil, fmt.Errorf("clipboard image download: HTTP %d", dl.Status)
	}
	if int64(len(dl.Body)) != expectedSize {
		return nil, fmt.Errorf("clipboard image size mismatch: got %d want %d", len(dl.Body), expectedSize)
	}
	sum := sha256.Sum256(dl.Body)
	if hex.EncodeToString(sum[:]) != expectedSHA {
		return nil, fmt.Errorf("clipboard image sha256 mismatch")
	}
	return dl.Body, nil
}

// WatchEvents 保持单条 SSE 长连接；服务端广播 updated 时回调 onUpdate。
// 断线自动指数退避重连，未配置云同步时静默等待不发起请求。
func (c *CloudSync) WatchEvents(ctx context.Context, onUpdate func()) {
	if c == nil || c.sse == nil {
		return
	}
	backoff := 3 * time.Second
	const maxBackoff = 60 * time.Second
	for ctx.Err() == nil {
		baseURL, cred, ok := c.ready(ctx)
		if !ok {
			if !sleepCtx(ctx, 20*time.Second) {
				return
			}
			continue
		}
		connectedAt := time.Now()
		err := c.sse.StreamSSE(ctx, baseURL+"/v1/clipboard/events", map[string]string{
			"Authorization": "Bearer " + cred,
		}, func(event, _ string) {
			if event == "updated" && onUpdate != nil {
				onUpdate()
			}
		})
		if ctx.Err() != nil {
			return
		}
		if time.Since(connectedAt) > 30*time.Second {
			backoff = 3 * time.Second
		}
		if err != nil {
			slog.Debug("clipboard sse stream disconnected", "error", err)
		}
		if !sleepCtx(ctx, backoff) {
			return
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (c *CloudSync) ready(ctx context.Context) (string, string, bool) {
	if c == nil || c.getEndpoint == nil || c.secrets == nil || c.http == nil {
		return "", "", false
	}
	baseURL, ok := c.getEndpoint()
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !ok || baseURL == "" {
		return "", "", false
	}
	sec, err := c.secrets.Get(ctx, syncDeviceCredentialKey)
	if err != nil {
		if !errors.Is(err, domain.ErrSecretNotFound) {
			slog.Warn("read sync device credential for clipboard sync", "err", err)
		}
		return "", "", false
	}
	cred := strings.TrimSpace(sec.Text())
	if cred == "" {
		return "", "", false
	}
	return baseURL, cred, true
}

func detectClipboardImageMIME(data []byte) string {
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}
	return "image/png"
}

func formatClipboardSyncError(action string, status int, body []byte) error {
	var decoded struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &decoded); err == nil && strings.TrimSpace(decoded.Error.Code) != "" {
		return fmt.Errorf("%s: HTTP %d (%s)", action, status, strings.TrimSpace(decoded.Error.Code))
	}
	return fmt.Errorf("%s: HTTP %d", action, status)
}

func truncateUTF8Bytes(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

func isCanonicalUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < 36; i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return false
			}
		}
	}
	return true
}
