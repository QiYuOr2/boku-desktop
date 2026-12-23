package bilibiliclient

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// CreatorProfile 是从 B 站公开接口提取的轻量 UP 基础资料。
type CreatorProfile struct {
	UID       int64
	Name      string
	AvatarURL string
}

// HasInfo 报告是否至少拿到了可展示的昵称。
func (p CreatorProfile) HasInfo() bool {
	return p.UID > 0 && strings.TrimSpace(p.Name) != ""
}

// LiveRoomStatus 描述一位 UP 的直播间状态及其随响应带回的基础资料（即使未开播也保留昵称与头像）。
type LiveRoomStatus struct {
	Profile   CreatorProfile
	Live      bool
	RoomID    int64
	Title     string
	Online    int64
	StartedAt time.Time
	URL       string
}

// FetchLiveStatuses 在单次 HTTP 请求内批量查询多位 UP 的直播状态与资料。
func (c *Client) FetchLiveStatuses(ctx context.Context, uids []int64) (map[int64]LiveRoomStatus, error) {
	cleaned := uniquePositiveUIDs(uids)
	if len(cleaned) == 0 {
		return map[int64]LiveRoomStatus{}, nil
	}
	parts := make([]string, 0, len(cleaned))
	for _, uid := range cleaned {
		parts = append(parts, "uids[]="+strconv.FormatInt(uid, 10))
	}
	endpoint := c.liveBaseURL + LiveStatusPath + "?" + strings.Join(parts, "&")
	result, err := c.get(ctx, endpoint, BrowserHeaders())
	if err != nil {
		return nil, err
	}
	c.session.absorbCookies(result.Cookies)
	return DecodeLiveStatuses(cleaned, result.Payload, c.now())
}

// FetchLiveStatus 查询单个 UP 的直播状态与资料。
func (c *Client) FetchLiveStatus(ctx context.Context, uid int64) (LiveRoomStatus, error) {
	statuses, err := c.FetchLiveStatuses(ctx, []int64{uid})
	if err != nil {
		return LiveRoomStatus{}, err
	}
	return statuses[uid], nil
}

type liveStatusEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

type liveStatusRoom struct {
	Title      string `json:"title"`
	RoomID     int64  `json:"room_id"`
	UID        int64  `json:"uid"`
	Online     int64  `json:"online"`
	LiveStatus int    `json:"live_status"`
	LiveTime   int64  `json:"live_time"`
	Uname      string `json:"uname"`
	Face       string `json:"face"`
}

// DecodeLiveStatuses 解码 get_status_info_by_uids 的原始 JSON 响应。
func DecodeLiveStatuses(uids []int64, payload []byte, now time.Time) (map[int64]LiveRoomStatus, error) {
	var answer liveStatusEnvelope
	if err := json.Unmarshal(payload, &answer); err != nil {
		return nil, bad("live status is not an object", payload)
	}
	if answer.Code != 0 {
		return nil, badRejected("live status API", rejected("live status API", answer.Code, ""), answer.Code, payload)
	}
	rooms := make(map[string]liveStatusRoom)
	rawData := strings.TrimSpace(string(answer.Data))
	if rawData != "" && rawData != "null" && rawData != "[]" {
		if err := json.Unmarshal(answer.Data, &rooms); err != nil {
			return nil, bad("live status data is not a map", payload)
		}
	}
	out := make(map[int64]LiveRoomStatus, len(uids))
	for _, uid := range uids {
		room, ok := rooms[strconv.FormatInt(uid, 10)]
		if !ok {
			continue
		}
		status := LiveRoomStatus{
			Profile: CreatorProfile{
				UID:       uid,
				Name:      strings.TrimSpace(room.Uname),
				AvatarURL: strings.TrimSpace(room.Face),
			},
		}
		if room.LiveStatus == 1 {
			if room.RoomID <= 0 {
				return nil, bad("live room id is invalid", payload)
			}
			started := now.UTC()
			if room.LiveTime > 0 {
				started = time.Unix(room.LiveTime, 0).UTC()
			}
			status.Live = true
			status.RoomID = room.RoomID
			status.Title = strings.TrimSpace(room.Title)
			status.Online = room.Online
			status.StartedAt = started
			status.URL = LiveRoomURL(room.RoomID)
		}
		out[uid] = status
	}
	return out, nil
}

func uniquePositiveUIDs(uids []int64) []int64 {
	if len(uids) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(uids))
	out := make([]int64, 0, len(uids))
	for _, uid := range uids {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		out = append(out, uid)
	}
	return out
}
