package ui

import (
	"context"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/presentation"
)

type stubNoticeService struct {
	live, dynamic bool
}

func (s stubNoticeService) Enabled() bool               { return true }
func (s stubNoticeService) UIDs() []int64               { return []int64{1, 2} }
func (s stubNoticeService) RefreshMinutes() int         { return 5 }
func (s stubNoticeService) DynamicCount() int           { return 1 }
func (s stubNoticeService) Notifications() (bool, bool) { return s.live, s.dynamic }
func (s stubNoticeService) Configure(context.Context, bool, []int64, int, int, bool, bool) error {
	return nil
}
func (s stubNoticeService) View() ([]domain.FollowedUpdate, time.Time, bool, error) {
	return nil, time.Time{}, false, nil
}
func (s stubNoticeService) Creator(int64) (domain.FollowedCreator, bool) {
	return domain.FollowedCreator{}, false
}
func (s stubNoticeService) EnsureProfiles(context.Context, []int64) error { return nil }
func (s stubNoticeService) Refresh(context.Context) error                 { return nil }
func (s stubNoticeService) RefreshIfNeeded(context.Context) error         { return nil }
func (s stubNoticeService) Avatar(int64) []byte                           { return nil }

func TestRelativeTime(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if got := RelativeTime(now.Add(-5*time.Minute), now); got != "5 分钟前" {
		t.Fatalf("RelativeTime = %q", got)
	}
}

func TestNoteChangesSuppressesLiveReturnOldPostAndDuplicateAlerts(t *testing.T) {
	vm := New(stubNoticeService{live: true, dynamic: true})
	vm.AttachHost(presentation.Host{
		RunOnMain:      func(fn func()) { fn() },
		RequestRefresh: func() {},
	})

	var sent []string
	notify := func(_, title, body string) {
		sent = append(sent, title+": "+body)
	}

	t1 := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	tLive := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 22, 15, 0, 0, 0, time.UTC)

	oldPost := domain.FollowedUpdate{
		CreatorID: 1, CreatorName: "UP1", URL: "https://www.bilibili.com/video/BV_OLD",
		Summary: "旧视频", PublishedAt: t1,
	}
	liveStream := domain.FollowedUpdate{
		CreatorID: 1, CreatorName: "UP1", Live: true, LiveRoomID: 88, LiveTitle: "午间直播",
		URL: "https://live.bilibili.com/88", PublishedAt: tLive,
	}
	newPost := domain.FollowedUpdate{
		CreatorID: 1, CreatorName: "UP1", URL: "https://www.bilibili.com/video/BV_NEW",
		Summary: "新视频", PublishedAt: t2,
	}

	// 1. 首次基线不发通知。
	vm.NoteChanges(nil, []domain.FollowedUpdate{oldPost}, notify)
	if len(sent) != 0 {
		t.Fatalf("baseline sent %v", sent)
	}

	// 2. 开播通知一次。
	vm.NoteChanges([]domain.FollowedUpdate{oldPost}, []domain.FollowedUpdate{liveStream}, notify)
	if len(sent) != 1 || sent[0] != "UP1 开播了: 午间直播" {
		t.Fatalf("after live start got %v", sent)
	}

	// 3. 直播下播回落到旧视频，绝不能误报「发布了新动态」。
	vm.NoteChanges([]domain.FollowedUpdate{liveStream}, []domain.FollowedUpdate{oldPost}, notify)
	if len(sent) != 1 {
		t.Fatalf("live end fallback should not notify, got %v", sent)
	}

	// 4. 同一场直播状态抖动重新返回 Live（相同 room_id + 开播时间），绝不能重复开播提醒。
	vm.NoteChanges([]domain.FollowedUpdate{oldPost}, []domain.FollowedUpdate{liveStream}, notify)
	if len(sent) != 1 {
		t.Fatalf("same live session flicker should not re-notify, got %v", sent)
	}

	// 5. 真正发布了更新的动态，通知一次。
	vm.NoteChanges([]domain.FollowedUpdate{oldPost}, []domain.FollowedUpdate{newPost}, notify)
	if len(sent) != 2 || sent[1] != "UP1 发布了新动态: 新视频" {
		t.Fatalf("new post got %v", sent)
	}

	// 6. 动态回退到更早的旧动态，绝不能再次通知。
	vm.NoteChanges([]domain.FollowedUpdate{newPost}, []domain.FollowedUpdate{oldPost}, notify)
	if len(sent) != 2 {
		t.Fatalf("reverted older post should not notify, got %v", sent)
	}

	// 7. 启动时 UP2 已在直播，随后下播首次看到其历史动态，也不应误报新动态。
	up2Live := domain.FollowedUpdate{
		CreatorID: 2, CreatorName: "UP2", Live: true, LiveRoomID: 99, LiveTitle: "播着呢",
		URL: "https://live.bilibili.com/99", PublishedAt: tLive,
	}
	up2Old := domain.FollowedUpdate{
		CreatorID: 2, CreatorName: "UP2", URL: "https://www.bilibili.com/video/BV_UP2",
		Summary: "三天前视频", PublishedAt: t1,
	}
	vm.NoteChanges(nil, []domain.FollowedUpdate{up2Live}, notify)
	vm.NoteChanges([]domain.FollowedUpdate{up2Live}, []domain.FollowedUpdate{up2Old}, notify)
	if len(sent) != 2 {
		t.Fatalf("returning from initial live without post baseline should not notify, got %v", sent)
	}
}
