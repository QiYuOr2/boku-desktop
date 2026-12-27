package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

const (
	syncDeviceCredentialKey = "bokuSync.deviceCredential"
	syncSnapshotTimeout     = 15 * time.Second
	syncSnapshotMaxBytes    = 4 * 1024 * 1024
)

var syncCanonicalUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// RawRequester 是面板云同步向 platform/httpc 发起请求的窄接口。
type RawRequester interface {
	Raw(ctx context.Context, method, endpoint string, headers map[string]string, body []byte, opts httpc.RawOptions) (httpc.RawResponse, error)
}

// CloudSync 复用 Boku 同步服务的设备凭据与服务端地址，同步面板快照：
//   - PushSnapshot 仅上传状态为 ok/partial 且包含非空观测值的有效快照（服务端同时追加进历史账本）；
//   - PullSnapshots 拉取每张面板最新有效快照，严格过滤空白或 error 响应，绝不覆盖更新的本地数据。
type CloudSync struct {
	getEndpoint func() (string, bool)
	secrets     domain.SecretStore
	http        RawRequester
}

func NewCloudSync(getEndpoint func() (string, bool), secrets domain.SecretStore, http RawRequester) *CloudSync {
	return &CloudSync{
		getEndpoint: getEndpoint,
		secrets:     secrets,
		http:        http,
	}
}

type wireSnapshotObservation struct {
	MetricKey  string    `json:"metricKey"`
	Kind       string    `json:"kind"`
	Number     *int64    `json:"number,omitempty"`
	Text       *string   `json:"text,omitempty"`
	ObservedAt time.Time `json:"observedAt"`
}

type wirePanelSnapshot struct {
	PanelID      string                    `json:"panelId"`
	ProviderID   string                    `json:"providerId"`
	ObservedAt   time.Time                 `json:"observedAt"`
	Status       string                    `json:"status"`
	Currency     string                    `json:"currency,omitempty"`
	Message      string                    `json:"message,omitempty"`
	Observations []wireSnapshotObservation `json:"observations"`
}

type wireSnapshotPutRequest struct {
	ProviderID   string                    `json:"providerId"`
	ObservedAt   time.Time                 `json:"observedAt"`
	Status       string                    `json:"status"`
	Currency     string                    `json:"currency,omitempty"`
	Message      string                    `json:"message,omitempty"`
	Observations []wireSnapshotObservation `json:"observations"`
}

type wireSnapshotsResponse struct {
	Snapshots []wirePanelSnapshot `json:"snapshots"`
}

// PushSnapshot 把一条有效快照推送到同步服务端（服务端同时记入历史账本，且拒绝旧快照覆盖新快照）。
// 未配置同步服务、未登录、或快照无效/为空/为 error 时静默跳过。
func (c *CloudSync) PushSnapshot(ctx context.Context, snap domain.Snapshot) error {
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return nil
	}
	panelID := strings.ToLower(strings.TrimSpace(snap.PanelID))
	if !syncCanonicalUUID.MatchString(panelID) {
		return nil
	}
	req, valid := encodeWireSnapshotPut(snap)
	if !valid {
		return nil
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	endpoint := baseURL + "/v1/snapshots/" + url.PathEscape(panelID)
	resp, err := c.http.Raw(ctx, "PUT", endpoint, map[string]string{
		"Authorization": "Bearer " + cred,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
	}, body, httpc.RawOptions{
		Timeout:  syncSnapshotTimeout,
		MaxBytes: syncSnapshotMaxBytes,
	})
	if err != nil {
		return err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return formatPanelSyncHTTPError("panel sync push", resp.Status, resp.Body)
	}
	return nil
}

// PullSnapshots 从同步服务端拉取当前账号所有面板的最新有效快照。
// 未配置同步服务或未登录时返回 nil, nil。
func (c *CloudSync) PullSnapshots(ctx context.Context) ([]domain.Snapshot, error) {
	baseURL, cred, ok := c.ready(ctx)
	if !ok {
		return nil, nil
	}
	endpoint := baseURL + "/v1/snapshots"
	resp, err := c.http.Raw(ctx, "GET", endpoint, map[string]string{
		"Authorization": "Bearer " + cred,
		"Accept":        "application/json",
	}, nil, httpc.RawOptions{
		Timeout:  syncSnapshotTimeout,
		MaxBytes: syncSnapshotMaxBytes,
	})
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return nil, formatPanelSyncHTTPError("panel sync pull", resp.Status, resp.Body)
	}
	var decoded wireSnapshotsResponse
	if err := json.Unmarshal(resp.Body, &decoded); err != nil {
		return nil, fmt.Errorf("panel sync pull decode: %w", err)
	}
	out := make([]domain.Snapshot, 0, len(decoded.Snapshots))
	for _, item := range decoded.Snapshots {
		if snap, ok := decodeWireSnapshot(item); ok {
			out = append(out, snap)
		}
	}
	return out, nil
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
			slog.Warn("read sync device credential for panel sync", "err", err)
		}
		return "", "", false
	}
	cred := strings.TrimSpace(sec.Text())
	if cred == "" {
		return "", "", false
	}
	return baseURL, cred, true
}

func formatPanelSyncHTTPError(action string, status int, body []byte) error {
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

func encodeWireSnapshotPut(snap domain.Snapshot) (wireSnapshotPutRequest, bool) {
	if snap.Status == domain.StatusError || len(snap.Observations) == 0 || snap.ObservedAt.IsZero() {
		return wireSnapshotPutRequest{}, false
	}
	if err := snap.Validate(); err != nil {
		return wireSnapshotPutRequest{}, false
	}
	obs := make([]wireSnapshotObservation, 0, len(snap.Observations))
	hasContent := false
	for _, o := range snap.Observations {
		w := wireSnapshotObservation{
			MetricKey:  o.MetricKey,
			ObservedAt: o.ObservedAt.UTC(),
		}
		switch {
		case isNumberValue(o.Value):
			v, _ := o.Value.Number()
			w.Kind = "number"
			w.Number = &v
			hasContent = true
		case isDurationValue(o.Value):
			v, _ := o.Value.DurationSeconds()
			w.Kind = "duration"
			w.Number = &v
			hasContent = true
		case isTextValue(o.Value):
			v, _ := o.Value.Text()
			w.Kind = "text"
			w.Text = &v
			if strings.TrimSpace(v) != "" {
				hasContent = true
			}
		default:
			continue
		}
		obs = append(obs, w)
	}
	if len(obs) == 0 || !hasContent {
		return wireSnapshotPutRequest{}, false
	}
	return wireSnapshotPutRequest{
		ProviderID:   snap.ProviderID,
		ObservedAt:   snap.ObservedAt.UTC(),
		Status:       string(snap.Status),
		Currency:     snap.Currency,
		Message:      snap.Message,
		Observations: obs,
	}, true
}

func decodeWireSnapshot(item wirePanelSnapshot) (domain.Snapshot, bool) {
	status := domain.SnapshotStatus(item.Status)
	if status != domain.StatusOK && status != domain.StatusPartial {
		return domain.Snapshot{}, false
	}
	if item.ObservedAt.IsZero() || len(item.Observations) == 0 {
		return domain.Snapshot{}, false
	}
	obs := make([]domain.Observation, 0, len(item.Observations))
	hasContent := false
	for _, o := range item.Observations {
		if strings.TrimSpace(o.MetricKey) == "" || o.ObservedAt.IsZero() {
			return domain.Snapshot{}, false
		}
		var val domain.Value
		switch o.Kind {
		case "number":
			if o.Number == nil || o.Text != nil {
				return domain.Snapshot{}, false
			}
			val = domain.NumberValue(*o.Number)
			hasContent = true
		case "duration":
			if o.Number == nil || o.Text != nil {
				return domain.Snapshot{}, false
			}
			val = domain.DurationValue(*o.Number)
			hasContent = true
		case "text":
			if o.Text == nil || o.Number != nil {
				return domain.Snapshot{}, false
			}
			val = domain.TextValue(*o.Text)
			if strings.TrimSpace(*o.Text) != "" {
				hasContent = true
			}
		default:
			return domain.Snapshot{}, false
		}
		obs = append(obs, domain.Observation{
			MetricKey:  o.MetricKey,
			Value:      val,
			ObservedAt: o.ObservedAt.UTC(),
		})
	}
	if len(obs) == 0 || !hasContent {
		return domain.Snapshot{}, false
	}
	snap := domain.Snapshot{
		PanelID:      strings.ToLower(strings.TrimSpace(item.PanelID)),
		ProviderID:   strings.TrimSpace(item.ProviderID),
		ObservedAt:   item.ObservedAt.UTC(),
		Status:       status,
		Currency:     item.Currency,
		Message:      item.Message,
		Observations: obs,
	}
	if err := snap.Validate(); err != nil {
		return domain.Snapshot{}, false
	}
	return snap, true
}
