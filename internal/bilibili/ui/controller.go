package ui

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"boku/pkg/bilibiliclient"
)

func (s *ViewModel) status(text string) { s.host.Status(text); s.host.Refresh() }

func (s *ViewModel) addBilibiliUID(enabled bool) {
	id, err := bilibiliclient.ParseUID(s.bilibiliUIDInput)
	if err != nil {
		s.status("B站设置未保存：请输入有效 UID 或空间链接。")
		return
	}
	ids := s.service.UIDs()
	for _, old := range ids {
		if old == id {
			return
		}
	}
	s.bilibiliUIDInput = ""
	s.saveBilibili(enabled, append(ids, id))
}

func (s *ViewModel) removeBilibiliUID(enabled bool, id int64) {
	ids := make([]int64, 0)
	for _, old := range s.service.UIDs() {
		if old != id {
			ids = append(ids, old)
		}
	}
	s.saveBilibili(enabled, ids)
}

func (s *ViewModel) saveBilibili(enabled bool, ids []int64) {
	minutes, err := strconv.Atoi(strings.TrimSpace(s.bilibiliRefreshInput))
	if err != nil || minutes < 1 || minutes > 60 {
		s.status("B站设置未保存：刷新间隔必须是 1–60 的整数。")
		return
	}
	dynamics, err := strconv.Atoi(strings.TrimSpace(s.bilibiliDynamicInput))
	if err != nil || dynamics < 1 || dynamics > 5 {
		s.status("B站设置未保存：动态条数必须是 1–5 的整数。")
		return
	}
	live, dynamic := s.bilibiliLiveNotice, s.bilibiliDynamicNotice
	service, host := s.service, s.host
	ids = append([]int64(nil), ids...)
	go func() {
		err := service.Configure(context.Background(), enabled, ids, minutes, dynamics, live, dynamic)
		if err == nil && len(ids) > 0 {
			if enabled {
				err = service.RefreshIfNeeded(context.Background())
			} else {
				// 悬浮窗关闭时仅补全尚未缓存过名片的新增 UID，不重复请求已有缓存。
				_ = service.EnsureProfiles(context.Background(), ids)
			}
		}
		host.OnMain(func() {
			if err != nil {
				s.status("B站设置未保存：" + s.design.FriendlyError(err))
			}
			s.bilibiliRefreshInput = strconv.Itoa(service.RefreshMinutes())
			s.bilibiliDynamicInput = strconv.Itoa(service.DynamicCount())
			s.CacheAvatars()
			host.FitQuick()
			host.Refresh()
		})
	}()
}

func (s *ViewModel) RefreshAsync(force bool) {
	if s == nil || s.service == nil {
		return
	}
	service, host := s.service, s.host
	go func() {
		var err error
		if force {
			err = service.Refresh(context.Background())
		} else {
			err = service.RefreshIfNeeded(context.Background())
		}
		if err != nil {
			slog.Warn("Bilibili UPs could not be refreshed", "error", err)
		}
		host.OnMain(func() { s.CacheAvatars(); host.FitQuick() })
	}()
	host.Refresh()
}
