// Package ui 负责动画更新的展示状态与视图辅助。
package ui

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/platform/logonce"
	"boku/internal/presentation"
)

type Service interface {
	Enabled() bool
	Username() string
	RefreshMinutes() int
	Configure(context.Context, bool, string, int) error
	View() ([]domain.EpisodeRelease, time.Time, bool, error)
	Refresh(context.Context) error
	RefreshIfNeeded(context.Context) error
	Cover(int64) []byte
}

type SecretWriter interface {
	Set(context.Context, string, string, string) error
}

type ViewModel struct {
	service                                           Service
	covers                                            map[int64]*ui.Bitmap
	design                                            presentation.ReadingDesign
	host                                              presentation.Host
	secrets                                           SecretWriter
	animeUsername, animeRefreshInput, animeTokenInput string
}

func New(service Service) *ViewModel {
	v := &ViewModel{service: service, covers: make(map[int64]*ui.Bitmap)}
	if service != nil {
		v.animeUsername = service.Username()
		v.animeRefreshInput = strconv.Itoa(service.RefreshMinutes())
	}
	return v
}

func (v *ViewModel) AttachHost(host presentation.Host, secrets SecretWriter) {
	v.host, v.secrets = host, secrets
}

func (v *ViewModel) Cover(subjectID int64) *ui.Bitmap { return v.covers[subjectID] }

func (v *ViewModel) CacheCovers(items []domain.EpisodeRelease) {
	if v == nil || v.service == nil {
		return
	}
	for _, item := range items {
		if _, exists := v.covers[item.SubjectID]; exists {
			continue
		}
		data := v.service.Cover(item.SubjectID)
		if len(data) == 0 {
			continue
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			if logonce.Should(CoverKey(item.SubjectID), err.Error()) {
				slog.Warn("an animation cover could not be decoded", "event", "anime_cover_undecodable", "subject", item.SubjectID, "bytes", len(data), "error", err)
			}
			continue
		}
		v.covers[item.SubjectID] = bitmap
	}
}

var shanghaiZone = time.FixedZone("CST", 8*60*60)

func shanghaiDay(at time.Time) time.Time {
	t := at.In(shanghaiZone)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, shanghaiZone)
}

// TodayItems 从今日 + 未来 7 天列表中筛选仅在今天（上海日历日）播出的剧集，供 320pt 托盘悬浮窗使用。
func TodayItems(items []domain.EpisodeRelease, now time.Time) []domain.EpisodeRelease {
	today := shanghaiDay(now)
	out := make([]domain.EpisodeRelease, 0, len(items))
	for _, item := range items {
		if item.AirDate.IsZero() || shanghaiDay(item.AirDate).Equal(today) {
			out = append(out, item)
		}
	}
	return out
}

// ScheduleLabel 返回剧集相对今日（上海日历日）的短日期标签与是否为今日更新。
func ScheduleLabel(airDate, now time.Time) (label string, isToday bool) {
	if airDate.IsZero() {
		return "今天", true
	}
	today := shanghaiDay(now)
	day := shanghaiDay(airDate)
	diff := int(day.Sub(today) / (24 * time.Hour))
	switch diff {
	case 0:
		return "今天", true
	case 1:
		return "明天", false
	case 2:
		return "后天", false
	default:
		weekdays := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		return fmt.Sprintf("%s %s", day.Format("01-02"), weekdays[day.Weekday()]), false
	}
}

type SubjectUpdate struct {
	SubjectID   int64
	SubjectName string
	AirDate     time.Time
	Episodes    []domain.EpisodeRelease
}

type subjectDayKey struct {
	subjectID int64
	day       string
}

func Group(items []domain.EpisodeRelease) []SubjectUpdate {
	byKey := make(map[subjectDayKey]int)
	updates := make([]SubjectUpdate, 0, len(items))
	for _, item := range items {
		dayKey := ""
		if !item.AirDate.IsZero() {
			dayKey = shanghaiDay(item.AirDate).Format(time.DateOnly)
		}
		key := subjectDayKey{subjectID: item.SubjectID, day: dayKey}
		index, ok := byKey[key]
		if !ok {
			index = len(updates)
			byKey[key] = index
			updates = append(updates, SubjectUpdate{
				SubjectID:   item.SubjectID,
				SubjectName: item.SubjectName,
				AirDate:     item.AirDate,
			})
		}
		updates[index].Episodes = append(updates[index].Episodes, item)
	}
	return updates
}

func EpisodeSummary(items []domain.EpisodeRelease) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		episode := fmt.Sprintf("第 %g 集", item.EpisodeSort)
		if name := strings.TrimSpace(item.EpisodeName); name != "" {
			episode += " · " + name
		}
		parts = append(parts, episode)
	}
	return strings.Join(parts, "、")
}

func CoverKey(subjectID int64) string { return "anime-cover-" + strconv.FormatInt(subjectID, 10) }
