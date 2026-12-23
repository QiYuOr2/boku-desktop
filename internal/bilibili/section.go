package bilibili

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"boku/pkg/bilibiliclient"
)

const (
	sectionName      = "bilibili"
	keyEnabled       = "bilibiliEnabled"
	keyUIDs          = "bilibiliUIDs"
	keyRefresh       = "bilibiliRefreshMinutes"
	keyDynamics      = "bilibiliDynamicCount"
	keyLiveNotice    = "bilibiliLiveNotifications"
	keyDynamicNotice = "bilibiliDynamicNotifications"
)

type StoreSettings interface {
	Update(context.Context, string, func() error) error
}

type Settings struct {
	Enabled              bool
	UIDs                 []int64
	RefreshMinutes       int
	DynamicCount         int
	LiveNotifications    bool
	DynamicNotifications bool
}

func Defaults() Settings { return Settings{Enabled: true, RefreshMinutes: 5, DynamicCount: 1} }

func (v Settings) Normalize() Settings {
	seen := make(map[int64]bool)
	ids := make([]int64, 0, len(v.UIDs))
	for _, id := range v.UIDs {
		if id > 0 && !seen[id] && len(ids) < 8 {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	v.UIDs = ids
	if v.RefreshMinutes < 1 || v.RefreshMinutes > 60 {
		v.RefreshMinutes = 5
	}
	if v.DynamicCount < 1 || v.DynamicCount > 5 {
		v.DynamicCount = 1
	}
	return v
}

type Section struct{ settings Settings }

func NewSection() *Section            { return &Section{settings: Defaults()} }
func (s *Section) Name() string       { return sectionName }
func (s *Section) Settings() Settings { return s.settings }
func (s *Section) Set(v Settings)     { s.settings = v.Normalize() }
func (s *Section) Decode(values map[string]json.RawMessage) error {
	v := s.settings
	for _, entry := range []struct {
		key    string
		target any
	}{
		{keyEnabled, &v.Enabled}, {keyUIDs, &v.UIDs}, {keyRefresh, &v.RefreshMinutes}, {keyDynamics, &v.DynamicCount}, {keyLiveNotice, &v.LiveNotifications}, {keyDynamicNotice, &v.DynamicNotifications},
	} {
		if raw, ok := values[entry.key]; ok {
			if err := json.Unmarshal(raw, entry.target); err != nil {
				return fmt.Errorf("%s: %w", entry.key, err)
			}
		}
	}
	s.Set(v)
	return nil
}
func (s *Section) Encode() (map[string]any, error) {
	v := s.settings
	return map[string]any{keyEnabled: v.Enabled, keyUIDs: v.UIDs, keyRefresh: v.RefreshMinutes, keyDynamics: v.DynamicCount, keyLiveNotice: v.LiveNotifications, keyDynamicNotice: v.DynamicNotifications}, nil
}

// ParseUID 接受 UID 本身，也接受从 B 站复制的个人主页 URL。
func ParseUID(raw string) (int64, error) {
	return bilibiliclient.ParseUID(raw)
}
