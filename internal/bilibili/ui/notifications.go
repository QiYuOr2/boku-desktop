package ui

import (
	"boku/internal/domain"
	"fmt"
	"strings"
)

func (s *ViewModel) noticeState(uid int64) *creatorNoticeState {
	if s.noticed == nil {
		s.noticed = make(map[int64]*creatorNoticeState)
	}
	st, ok := s.noticed[uid]
	if !ok {
		st = &creatorNoticeState{seenDynamicURLs: make(map[string]struct{})}
		s.noticed[uid] = st
	}
	return st
}

func (s *ViewModel) rememberUpdate(item domain.FollowedUpdate) {
	st := s.noticeState(item.CreatorID)
	if item.Live {
		if key := liveSessionKey(item); key != "" {
			st.lastLiveKey = key
		}
		return
	}
	if url := strings.TrimSpace(item.URL); url != "" {
		st.seenDynamicURLs[url] = struct{}{}
	}
	if !item.PublishedAt.IsZero() && item.PublishedAt.After(st.lastDynamicAt) {
		st.lastDynamicAt = item.PublishedAt
	}
}

func liveSessionKey(item domain.FollowedUpdate) string {
	// B 站每个 UP 的 room_id 终身不变，只有带上开播时间戳（live_time -> PublishedAt）
	// 才能唯一标识同一场直播；缺少时间戳时不做跨场次拦截。
	if !item.Live || item.PublishedAt.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d:%d", item.LiveRoomID, item.PublishedAt.Unix())
}

func (s *ViewModel) NoteChanges(previous, current []domain.FollowedUpdate, notify func(string, string, string)) {
	if s.service == nil {
		return
	}
	s.host.OnMain(func() {
		// 后台定时器刷新完成后立刻在主线程解码最新头像并重绘，确保看板与托盘浮窗无需重开就能显示头像。
		s.CacheAvatars()
		s.host.Refresh()
		if len(previous) == 0 {
			for _, item := range current {
				s.rememberUpdate(item)
			}
			return
		}
		liveNotice, dynamicNotice := s.service.Notifications()
		old := make(map[int64]domain.FollowedUpdate, len(previous))
		for _, item := range previous {
			if _, seen := old[item.CreatorID]; !seen {
				old[item.CreatorID] = item
				s.rememberUpdate(item)
			}
		}
		seen := make(map[int64]bool, len(current))
		for _, item := range current {
			if seen[item.CreatorID] {
				continue
			}
			seen[item.CreatorID] = true
			before, ok := old[item.CreatorID]
			if !ok {
				s.rememberUpdate(item)
				continue
			}
			st := s.noticeState(item.CreatorID)
			if item.Live {
				key := liveSessionKey(item)
				// 同一场直播（相同 room_id + 开播时间戳）只提醒一次，防止直播状态接口抖动造成重复开播提醒。
				if notify != nil && liveNotice && !before.Live && (key == "" || key != st.lastLiveKey) {
					notify(fmt.Sprintf("boku-bilibili-live-%d-%d", item.CreatorID, item.LiveRoomID), item.CreatorName+" 开播了", item.LiveTitle)
				}
				s.rememberUpdate(item)
				continue
			}

			url := strings.TrimSpace(item.URL)
			_, alreadySeen := st.seenDynamicURLs[url]
			strictlyNewer := true
			if !st.lastDynamicAt.IsZero() && !item.PublishedAt.IsZero() && !item.PublishedAt.After(st.lastDynamicAt) {
				strictlyNewer = false
			}
			if !before.Live && !before.PublishedAt.IsZero() && !item.PublishedAt.IsZero() && !item.PublishedAt.After(before.PublishedAt) {
				strictlyNewer = false
			}
			// 直播下播后回落到历史动态时，若尚无历史动态基线，视为建立基线而不误报「发布了新动态」。
			returnedFromLiveWithoutBaseline := before.Live && st.lastDynamicAt.IsZero()

			if notify != nil && dynamicNotice && url != "" && url != strings.TrimSpace(before.URL) && !alreadySeen && strictlyNewer && !returnedFromLiveWithoutBaseline {
				notify("boku-bilibili-dynamic-"+fmt.Sprint(item.CreatorID), item.CreatorName+" 发布了新动态", item.Summary)
			}
			s.rememberUpdate(item)
		}
	})
}
