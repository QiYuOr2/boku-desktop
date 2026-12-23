package bilibili

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"sort"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/atomicfile"
)

// cacheVersion 是关注 UP 缓存的磁盘格式版本：v2 支持 avatars 与 profiles 字段以跨重启保留
// UP 头像及基础名片资料，同时向后兼容读取 v1 文件。
const cacheVersion = 2

// Cache 保存每个关注 UP 最近一次已知状态的磁盘记录。
//
// 它与设置刻意分离：UP 的最新动态与名片是抓取来的数据，不是用户选择。
// 不再关注的 UP 会从文件中删除：缓存只为关注列表作答，保留其余会在磁盘上留下用户已
// 移除对象的数据。
type Cache struct{ path string }

func NewCache(path string) *Cache { return &Cache{path: path} }

type cachedRow struct {
	CreatorID    int64     `json:"creatorId"`
	CreatorName  string    `json:"creatorName"`
	AvatarURL    string    `json:"avatarUrl"`
	Kind         string    `json:"kind"`
	Summary      string    `json:"summary"`
	URL          string    `json:"url"`
	PublishedAt  time.Time `json:"publishedAt"`
	Live         bool      `json:"live"`
	LiveRoomID   int64     `json:"liveRoomId"`
	LiveTitle    string    `json:"liveTitle"`
	LiveAudience string    `json:"liveAudience"`
}

type cachedProfile struct {
	CreatorID   int64  `json:"creatorId"`
	CreatorName string `json:"creatorName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type cachedRows struct {
	Version   int                     `json:"version"`
	FetchedAt time.Time               `json:"fetchedAt"`
	Creators  []cachedRow             `json:"creators"`
	Profiles  map[int64]cachedProfile `json:"profiles,omitempty"`
	Avatars   map[int64][]byte        `json:"avatars,omitempty"`
}

func rowFromUpdate(update domain.FollowedUpdate) cachedRow {
	return cachedRow{
		CreatorID:    update.CreatorID,
		CreatorName:  update.CreatorName,
		AvatarURL:    update.AvatarURL,
		Kind:         update.Kind,
		Summary:      update.Summary,
		URL:          update.URL,
		PublishedAt:  update.PublishedAt.UTC(),
		Live:         update.Live,
		LiveRoomID:   update.LiveRoomID,
		LiveTitle:    update.LiveTitle,
		LiveAudience: update.LiveAudience,
	}
}

func (r cachedRow) update() domain.FollowedUpdate {
	return domain.FollowedUpdate{
		CreatorID:    r.CreatorID,
		CreatorName:  r.CreatorName,
		AvatarURL:    r.AvatarURL,
		Kind:         r.Kind,
		Summary:      r.Summary,
		URL:          r.URL,
		PublishedAt:  r.PublishedAt.UTC(),
		Live:         r.Live,
		LiveRoomID:   r.LiveRoomID,
		LiveTitle:    r.LiveTitle,
		LiveAudience: r.LiveAudience,
	}
}

// Load 读取给定 UID 存储的每个 UP 的最后一行动态。
func (c *Cache) Load(uids []int64) ([]domain.FollowedUpdate, time.Time, bool) {
	updates, _, _, fetchedAt, ok := c.LoadSnapshot(uids)
	return updates, fetchedAt, ok
}

// LoadWithAvatars 同时读取每个关注 UP 的最后一行及已缓存的头像字节（兼容 v1 与 v2 文件）。
func (c *Cache) LoadWithAvatars(uids []int64) ([]domain.FollowedUpdate, map[int64][]byte, time.Time, bool) {
	updates, _, avatars, fetchedAt, ok := c.LoadSnapshot(uids)
	return updates, avatars, fetchedAt, ok
}

// LoadSnapshot 读取缓存中的动态行、UP 名片资料与头像字节（兼容 v1 与 v2 文件）。
// 单张损坏头像会被忽略，不影响对应 UP 的文字行展示。
func (c *Cache) LoadSnapshot(uids []int64) ([]domain.FollowedUpdate, map[int64]domain.FollowedCreator, map[int64][]byte, time.Time, bool) {
	if c == nil || strings.TrimSpace(c.path) == "" {
		return nil, nil, nil, time.Time{}, false
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil, nil, nil, time.Time{}, false
	}
	var saved cachedRows
	if err := json.Unmarshal(data, &saved); err != nil || (saved.Version != 1 && saved.Version != cacheVersion) {
		return nil, nil, nil, time.Time{}, false
	}
	followed := make(map[int64]bool, len(uids))
	for _, uid := range uids {
		followed[uid] = true
	}
	updates := make([]domain.FollowedUpdate, 0, len(saved.Creators))
	profiles := make(map[int64]domain.FollowedCreator, len(uids))
	for uid, prof := range saved.Profiles {
		id := prof.CreatorID
		if id <= 0 {
			id = uid
		}
		name := strings.TrimSpace(prof.CreatorName)
		if id <= 0 || !followed[id] || name == "" {
			continue
		}
		profiles[id] = domain.FollowedCreator{
			ID:        id,
			Name:      name,
			AvatarURL: strings.TrimSpace(prof.AvatarURL),
		}
	}
	for _, row := range saved.Creators {
		if row.CreatorID <= 0 || strings.TrimSpace(row.CreatorName) == "" || strings.TrimSpace(row.Summary) == "" {
			continue
		}
		if !followed[row.CreatorID] {
			continue
		}
		u := row.update()
		updates = append(updates, u)
		if _, exists := profiles[u.CreatorID]; !exists {
			profiles[u.CreatorID] = domain.FollowedCreator{
				ID:        u.CreatorID,
				Name:      strings.TrimSpace(u.CreatorName),
				AvatarURL: strings.TrimSpace(u.AvatarURL),
			}
		}
	}
	avatars := make(map[int64][]byte, len(saved.Avatars))
	for uid, raw := range saved.Avatars {
		if !followed[uid] || len(raw) == 0 {
			continue
		}
		if _, _, err := image.DecodeConfig(bytes.NewReader(raw)); err != nil {
			continue
		}
		avatars[uid] = append([]byte(nil), raw...)
	}
	sortRows(updates)
	return updates, profiles, avatars, saved.FetchedAt.UTC(), true
}

// Save 每个 UP 写一行，顺序与 flyout 显示一致。
func (c *Cache) Save(updates []domain.FollowedUpdate, now time.Time) error {
	return c.SaveSnapshot(updates, nil, nil, now)
}

// SaveWithAvatars 持久化关注 UP 最新行与已下载的头像字节。
func (c *Cache) SaveWithAvatars(updates []domain.FollowedUpdate, avatars map[int64][]byte, now time.Time) error {
	return c.SaveSnapshot(updates, nil, avatars, now)
}

// SaveSnapshot 持久化关注 UP 最新动态行、基础名片资料与已下载的头像字节。
func (c *Cache) SaveSnapshot(updates []domain.FollowedUpdate, profiles map[int64]domain.FollowedCreator, avatars map[int64][]byte, now time.Time) error {
	if c == nil || strings.TrimSpace(c.path) == "" {
		return nil
	}
	rows := make([]cachedRow, 0, len(updates))
	seen := make(map[int64]bool, len(updates))
	knownUIDs := make(map[int64]bool, len(updates)+len(profiles))
	for _, update := range updates {
		knownUIDs[update.CreatorID] = true
		if seen[update.CreatorID] {
			for i := range rows {
				if rows[i].CreatorID == update.CreatorID {
					rows[i] = rowFromUpdate(update)
					break
				}
			}
			continue
		}
		seen[update.CreatorID] = true
		rows = append(rows, rowFromUpdate(update))
	}

	savedProfiles := make(map[int64]cachedProfile, len(profiles)+len(rows))
	for uid, prof := range profiles {
		id := prof.ID
		if id <= 0 {
			id = uid
		}
		name := strings.TrimSpace(prof.Name)
		if id <= 0 || name == "" {
			continue
		}
		knownUIDs[id] = true
		savedProfiles[id] = cachedProfile{
			CreatorID:   id,
			CreatorName: name,
			AvatarURL:   strings.TrimSpace(prof.AvatarURL),
		}
	}
	for _, row := range rows {
		if _, exists := savedProfiles[row.CreatorID]; !exists && strings.TrimSpace(row.CreatorName) != "" {
			savedProfiles[row.CreatorID] = cachedProfile{
				CreatorID:   row.CreatorID,
				CreatorName: strings.TrimSpace(row.CreatorName),
				AvatarURL:   strings.TrimSpace(row.AvatarURL),
			}
		}
	}
	if len(savedProfiles) == 0 {
		savedProfiles = nil
	}

	savedAvatars := make(map[int64][]byte, len(knownUIDs))
	for uid := range knownUIDs {
		if raw := avatars[uid]; len(raw) > 0 {
			savedAvatars[uid] = append([]byte(nil), raw...)
		}
	}
	if len(savedAvatars) == 0 {
		savedAvatars = nil
	}

	data, err := json.Marshal(cachedRows{
		Version:   cacheVersion,
		FetchedAt: now.UTC(),
		Creators:  rows,
		Profiles:  savedProfiles,
		Avatars:   savedAvatars,
	})
	if err != nil {
		return fmt.Errorf("encode followed-UP cache: %w", err)
	}
	if err := atomicfile.Write(c.path, append(data, '\n')); err != nil {
		return fmt.Errorf("write followed-UP cache: %w", err)
	}
	return nil
}

// Forget 从文件中删除不在 uids 里的 UP（同时清理动态行、名片与头像）。
func (c *Cache) Forget(uids []int64) error {
	if c == nil || strings.TrimSpace(c.path) == "" {
		return nil
	}
	data, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read followed-UP cache: %w", err)
	}
	var saved cachedRows
	if err := json.Unmarshal(data, &saved); err != nil || (saved.Version != 1 && saved.Version != cacheVersion) {
		return c.remove()
	}
	followed := make(map[int64]bool, len(uids))
	for _, uid := range uids {
		followed[uid] = true
	}
	kept := make([]cachedRow, 0, len(saved.Creators))
	for _, row := range saved.Creators {
		if followed[row.CreatorID] {
			kept = append(kept, row)
		}
	}
	keptProfiles := make(map[int64]cachedProfile, len(saved.Profiles))
	for uid, prof := range saved.Profiles {
		id := prof.CreatorID
		if id <= 0 {
			id = uid
		}
		if followed[id] && strings.TrimSpace(prof.CreatorName) != "" {
			keptProfiles[id] = prof
		}
	}
	if len(kept) == 0 && len(keptProfiles) == 0 {
		return c.remove()
	}
	if len(keptProfiles) == 0 {
		keptProfiles = nil
	}
	keptAvatars := make(map[int64][]byte, len(saved.Avatars))
	for uid, raw := range saved.Avatars {
		if followed[uid] && len(raw) > 0 {
			keptAvatars[uid] = raw
		}
	}
	if len(keptAvatars) == 0 {
		keptAvatars = nil
	}
	encoded, err := json.Marshal(cachedRows{
		Version:   cacheVersion,
		FetchedAt: saved.FetchedAt.UTC(),
		Creators:  kept,
		Profiles:  keptProfiles,
		Avatars:   keptAvatars,
	})
	if err != nil {
		return fmt.Errorf("encode followed-UP cache: %w", err)
	}
	if err := atomicfile.Write(c.path, append(encoded, '\n')); err != nil {
		return fmt.Errorf("write followed-UP cache: %w", err)
	}
	return nil
}

func (c *Cache) remove() error {
	if err := os.Remove(c.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove followed-UP cache: %w", err)
	}
	return nil
}

// sortRows 按 flyout 的显示顺序排序：直播在前，然后按时间倒序。
func sortRows(updates []domain.FollowedUpdate) {
	sort.SliceStable(updates, func(i, j int) bool {
		if updates[i].Live != updates[j].Live {
			return updates[i].Live
		}
		return updates[i].PublishedAt.After(updates[j].PublishedAt)
	})
}
