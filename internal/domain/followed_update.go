package domain

import "time"

// FollowedCreator 是某个被关注创作者的基础资料缓存，供设置页在暂无动态时也能展示名片。
type FollowedCreator struct {
	ID        int64
	Name      string
	AvatarURL string
}

// FollowedUpdate 是某个被显式关注的创作者最近的一条公开动态。
// 该功能把 provider 响应中的名称映射成这个中性形状。
type FollowedUpdate struct {
	CreatorID    int64
	CreatorName  string
	AvatarURL    string
	Kind         string
	Summary      string
	URL          string
	PublishedAt  time.Time
	Live         bool
	LiveRoomID   int64
	LiveTitle    string
	LiveAudience string
}
