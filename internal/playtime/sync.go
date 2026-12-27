package playtime

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/atomicfile"
	"boku/internal/platform/httpc"
)

const (
	SyncStateFileName         = "playtime_sync_state.json"
	playtimeSyncStateVersion  = 1
	syncDeviceCredentialKey   = "bokuSync.deviceCredential"
	syncEntityPlaytimeSession = "playtime_session"
	// 协议上限为 100；缩小单批条数以控制跨地域数据库单次事务延迟，并按批落盘避免超时整批回滚。
	syncPushBatchSize = 10
	syncPullLimit     = 200
	syncHTTPTimeout   = 30 * time.Second
	syncHTTPMaxBytes  = 4 * 1024 * 1024
)

var (
	canonicalUUIDRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// 固定命名空间，用于把历史非 UUID 格式会话 ID 确定性映射为小写 UUIDv5，保证幂等重试。
	playtimeUUIDNamespace = [16]byte{0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
)

// RawRequester 是游戏时长云同步向 platform/httpc 发起请求的窄接口。
type RawRequester interface {
	Raw(ctx context.Context, method, endpoint string, headers map[string]string, body []byte, opts httpc.RawOptions) (httpc.RawResponse, error)
}

// CloudSync 复用 Boku 同步服务同步已完成的游戏时长会话：
//   - 仅上传已结束且时长 > 0 的会话（绝不上传进行中或空白会话）；
//   - 拉取远端会话时仅按纯合并方式写入本地，绝不删除或覆盖已有本地会话。
type CloudSync struct {
	mu          sync.Mutex
	statePath   string
	getEndpoint func() (string, bool)
	secrets     domain.SecretStore
	http        RawRequester
}

func NewCloudSync(statePath string, getEndpoint func() (string, bool), secrets domain.SecretStore, http RawRequester) *CloudSync {
	return &CloudSync{
		statePath:   strings.TrimSpace(statePath),
		getEndpoint: getEndpoint,
		secrets:     secrets,
		http:        http,
	}
}

type playtimeSyncState struct {
	Version   int             `json:"version"`
	Cursor    string          `json:"cursor,omitempty"`
	PushedIDs map[string]bool `json:"pushedIds,omitempty"`
}

type wirePlaytimePayload struct {
	AppID           string    `json:"appId"`
	Name            string    `json:"name"`
	StartedAt       time.Time `json:"startedAt"`
	EndedAt         time.Time `json:"endedAt"`
	DurationSeconds int64     `json:"durationSeconds"`
	Devices         string    `json:"devices,omitempty"`
}

type wireMutation struct {
	MutationID  string          `json:"mutationId"`
	EntityType  string          `json:"entityType"`
	EntityID    string          `json:"entityId"`
	Operation   string          `json:"operation"`
	BaseVersion int64           `json:"baseVersion"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

type wirePushRequest struct {
	Mutations []wireMutation `json:"mutations"`
}

type wirePushResult struct {
	MutationID string `json:"mutationId"`
	Status     string `json:"status"`
}

type wirePushResponse struct {
	Results []wirePushResult `json:"results"`
}

type wireChange struct {
	Cursor     string          `json:"cursor"`
	EntityType string          `json:"entityType"`
	EntityID   string          `json:"entityId"`
	Version    int64           `json:"version"`
	Operation  string          `json:"operation"`
	Payload    json.RawMessage `json:"payload"`
}

type wirePullResponse struct {
	Changes    []wireChange `json:"changes"`
	NextCursor string       `json:"nextCursor"`
	HasMore    bool         `json:"hasMore"`
}

// SyncNow 推送本地尚未上传的已完成游戏会话，并拉取合入远端已完成会话。
// 返回本次推送条数与合并新增条数；未配置同步服务或未登录时直接返回 0, 0, nil。
func (c *CloudSync) SyncNow(ctx context.Context, recorder *Recorder) (pushed int, pulled int, err error) {
	if c == nil || recorder == nil {
		return 0, 0, nil
	}
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return 0, 0, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	started := time.Now()
	state := c.loadStateLocked()
	if state.PushedIDs == nil {
		state.PushedIDs = map[string]bool{}
	}

	// 1. 推送本地未上传的已完成会话
	var pending []Session
	for _, s := range recorder.Sessions() {
		if !isCompletedSession(s) {
			continue
		}
		entityID := syncEntityID(s.ID)
		if state.PushedIDs[entityID] {
			continue
		}
		pending = append(pending, s)
	}

	for start := 0; start < len(pending); start += syncPushBatchSize {
		end := start + syncPushBatchSize
		if end > len(pending) {
			end = len(pending)
		}
		batch := pending[start:end]
		mutations := make([]wireMutation, 0, len(batch))
		mutToEntity := make(map[string]string, len(batch))
		for _, s := range batch {
			entityID := syncEntityID(s.ID)
			mutID := deterministicUUIDv5("boku:playtime:upsert:" + entityID)
			dur := int64(s.EndedAt.UTC().Sub(s.StartedAt.UTC()).Seconds())
			if dur <= 0 {
				continue
			}
			rawPayload, mErr := json.Marshal(wirePlaytimePayload{
				AppID:           strings.TrimSpace(s.AppID),
				Name:            strings.TrimSpace(s.Name),
				StartedAt:       s.StartedAt.UTC(),
				EndedAt:         s.EndedAt.UTC(),
				DurationSeconds: dur,
				Devices:         s.Devices,
			})
			if mErr != nil {
				continue
			}
			mutations = append(mutations, wireMutation{
				MutationID:  mutID,
				EntityType:  syncEntityPlaytimeSession,
				EntityID:    entityID,
				Operation:   "upsert",
				BaseVersion: 0,
				Payload:     rawPayload,
			})
			mutToEntity[mutID] = entityID
		}
		if len(mutations) == 0 {
			continue
		}
		batchStart := time.Now()
		results, pushErr := c.pushBatch(ctx, baseURL, cred, mutations)
		if pushErr != nil {
			slog.Warn("playtime sync push failed",
				"event", "playtime_sync_push_failed",
				"batch", len(mutations),
				"offset", start,
				"pending", len(pending),
				"duration", time.Since(batchStart),
				"error", pushErr,
			)
			c.persistStateLocked(state)
			return pushed, pulled, pushErr
		}
		for _, r := range results {
			entityID, known := mutToEntity[r.MutationID]
			if !known {
				continue
			}
			// 已完成游戏会话不可变：applied / duplicate / conflict 均说明云端已有该条记录。
			if r.Status == "applied" || r.Status == "duplicate" || r.Status == "conflict" {
				state.PushedIDs[entityID] = true
				if r.Status == "applied" {
					pushed++
				}
			}
		}
		// 每批成功后立即落盘，避免后续批次中断时丢失本批已确认的进度。
		c.persistStateLocked(state)
	}

	// 2. 分页拉取远端已完成游戏会话并纯合并进本地（绝不删除或覆盖已有会话）
	cursor := state.Cursor
	for {
		pullStart := time.Now()
		page, pullErr := c.pullPage(ctx, baseURL, cred, cursor)
		if pullErr != nil {
			slog.Warn("playtime sync pull failed",
				"event", "playtime_sync_pull_failed",
				"duration", time.Since(pullStart),
				"error", pullErr,
			)
			c.persistStateLocked(state)
			return pushed, pulled, pullErr
		}
		var remote []Session
		for _, ch := range page.Changes {
			if ch.EntityType != syncEntityPlaytimeSession || ch.Operation != "upsert" {
				continue
			}
			var p wirePlaytimePayload
			if err := json.Unmarshal(ch.Payload, &p); err != nil {
				continue
			}
			if strings.TrimSpace(p.AppID) == "" || strings.TrimSpace(p.Name) == "" ||
				p.StartedAt.IsZero() || p.EndedAt.IsZero() || !p.EndedAt.After(p.StartedAt) || p.DurationSeconds <= 0 {
				continue
			}
			entityID := strings.ToLower(ch.EntityID)
			state.PushedIDs[entityID] = true
			remote = append(remote, Session{
				ID:         entityID,
				AppID:      strings.TrimSpace(p.AppID),
				Name:       strings.TrimSpace(p.Name),
				StartedAt:  p.StartedAt.UTC(),
				EndedAt:    p.EndedAt.UTC(),
				LastSeenAt: p.EndedAt.UTC(),
				Devices:    p.Devices,
			})
		}
		if len(remote) > 0 {
			pulled += recorder.MergeRemote(remote)
		}
		if page.NextCursor != "" {
			cursor = page.NextCursor
			state.Cursor = cursor
		}
		if !page.HasMore {
			break
		}
	}

	c.persistStateLocked(state)
	if len(pending) > 0 || pushed > 0 || pulled > 0 {
		slog.Info("playtime sync completed",
			"event", "playtime_sync_completed",
			"pending", len(pending),
			"pushed", pushed,
			"pulled", pulled,
			"duration", time.Since(started),
		)
	}
	return pushed, pulled, nil
}

func (c *CloudSync) pushBatch(ctx context.Context, baseURL, cred string, mutations []wireMutation) ([]wirePushResult, error) {
	body, err := json.Marshal(wirePushRequest{Mutations: mutations})
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Raw(ctx, "POST", baseURL+"/v1/sync/push", map[string]string{
		"Authorization": "Bearer " + cred,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
	}, body, httpc.RawOptions{
		Timeout:  syncHTTPTimeout,
		MaxBytes: syncHTTPMaxBytes,
	})
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return nil, formatSyncHTTPError("playtime sync push", resp.Status, resp.Body)
	}
	var decoded wirePushResponse
	if err := json.Unmarshal(resp.Body, &decoded); err != nil {
		return nil, fmt.Errorf("playtime sync push decode: %w", err)
	}
	return decoded.Results, nil
}

func (c *CloudSync) pullPage(ctx context.Context, baseURL, cred, cursor string) (wirePullResponse, error) {
	q := url.Values{}
	q.Set("limit", strconv.Itoa(syncPullLimit))
	q.Set("entityType", syncEntityPlaytimeSession)
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	endpoint := baseURL + "/v1/sync/pull?" + q.Encode()
	resp, err := c.http.Raw(ctx, "GET", endpoint, map[string]string{
		"Authorization": "Bearer " + cred,
		"Accept":        "application/json",
	}, nil, httpc.RawOptions{
		Timeout:  syncHTTPTimeout,
		MaxBytes: syncHTTPMaxBytes,
	})
	if err != nil {
		return wirePullResponse{}, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return wirePullResponse{}, formatSyncHTTPError("playtime sync pull", resp.Status, resp.Body)
	}
	var decoded wirePullResponse
	if err := json.Unmarshal(resp.Body, &decoded); err != nil {
		return wirePullResponse{}, fmt.Errorf("playtime sync pull decode: %w", err)
	}
	return decoded, nil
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
			slog.Warn("read sync device credential for playtime sync", "err", err)
		}
		return "", "", false
	}
	cred := strings.TrimSpace(sec.Text())
	if cred == "" {
		return "", "", false
	}
	return baseURL, cred, true
}

func (c *CloudSync) loadStateLocked() playtimeSyncState {
	if c.statePath == "" {
		return playtimeSyncState{Version: playtimeSyncStateVersion, PushedIDs: map[string]bool{}}
	}
	data, err := os.ReadFile(c.statePath)
	if err != nil {
		return playtimeSyncState{Version: playtimeSyncStateVersion, PushedIDs: map[string]bool{}}
	}
	var state playtimeSyncState
	if err := json.Unmarshal(data, &state); err != nil || state.Version != playtimeSyncStateVersion {
		return playtimeSyncState{Version: playtimeSyncStateVersion, PushedIDs: map[string]bool{}}
	}
	if state.PushedIDs == nil {
		state.PushedIDs = map[string]bool{}
	}
	return state
}

func (c *CloudSync) persistStateLocked(state playtimeSyncState) {
	if err := c.saveStateLocked(state); err != nil {
		slog.Warn("playtime sync state could not be saved", "event", "playtime_sync_state_unwritable", "error", err)
	}
}

func (c *CloudSync) saveStateLocked(state playtimeSyncState) error {
	if c.statePath == "" {
		return nil
	}
	state.Version = playtimeSyncStateVersion
	encoded, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return atomicfile.Write(c.statePath, append(encoded, '\n'))
}

func formatSyncHTTPError(action string, status int, body []byte) error {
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

func isCompletedSession(s Session) bool {
	if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.AppID) == "" || strings.TrimSpace(s.Name) == "" {
		return false
	}
	if s.StartedAt.IsZero() || s.EndedAt.IsZero() || !s.EndedAt.After(s.StartedAt) {
		return false
	}
	return int64(s.EndedAt.UTC().Sub(s.StartedAt.UTC()).Seconds()) > 0
}

func syncEntityID(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if canonicalUUIDRe.MatchString(lower) {
		return lower
	}
	return deterministicUUIDv5("boku:playtime:session:" + raw)
}

func deterministicUUIDv5(name string) string {
	h := sha1.New()
	h.Write(playtimeUUIDNamespace[:])
	h.Write([]byte(name))
	var sum [16]byte
	copy(sum[:], h.Sum(nil)[:16])
	sum[6] = (sum[6] & 0x0f) | 0x50 // version 5
	sum[8] = (sum[8] & 0x3f) | 0x80 // RFC 4122 variant
	var buf [36]byte
	hex.Encode(buf[0:8], sum[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], sum[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], sum[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], sum[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], sum[10:16])
	return string(buf[:])
}
