package anime

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/kit"
)

type collectionPage struct {
	Total int `json:"total"`
	Data  []struct {
		SubjectID int64 `json:"subject_id"`
		Subject   struct {
			Name   string `json:"name"`
			NameCN string `json:"name_cn"`
			Images struct {
				Grid string `json:"grid"`
			} `json:"images"`
		} `json:"subject"`
	} `json:"data"`
}
type episodePage struct {
	Data []struct {
		ID      int64   `json:"id"`
		Type    int     `json:"type"`
		Sort    float64 `json:"sort"`
		Name    string  `json:"name"`
		NameCN  string  `json:"name_cn"`
		AirDate string  `json:"airdate"`
	} `json:"data"`
}

func collections(payload []byte) (collectionPage, error) {
	var out collectionPage
	if err := json.Unmarshal(payload, &out); err != nil {
		return out, bad("collections are not an object", payload)
	}
	if out.Total < 0 {
		return out, bad("collections total is invalid", payload)
	}
	return out, nil
}

func releases(subjectID int64, subjectName, coverURL string, payload []byte, start, end time.Time) ([]domain.EpisodeRelease, error) {
	var page episodePage
	if err := json.Unmarshal(payload, &page); err != nil {
		return nil, bad("episodes are not an object", payload)
	}
	items := make([]domain.EpisodeRelease, 0)
	for _, ep := range page.Data {
		if ep.ID <= 0 || ep.Type != 0 {
			continue
		}
		rawDate := strings.TrimSpace(ep.AirDate)
		if isIncompleteAirDate(rawDate) {
			continue
		}
		date, err := time.ParseInLocation(time.DateOnly, rawDate, start.Location())
		if err != nil {
			return nil, bad("episode airdate is invalid", payload)
		}
		// 厂商只给出日历日期，按上海日历日处理；不要臆造并不存在的播出时刻。
		if date.Before(start) || !date.Before(end) {
			continue
		}
		name := strings.TrimSpace(ep.NameCN)
		if name == "" {
			name = strings.TrimSpace(ep.Name)
		}
		// 已预告的剧集可能还没有标题：保留其档期，展示端可仅靠集数识别。
		items = append(items, domain.EpisodeRelease{SubjectID: subjectID, SubjectName: subjectName, CoverURL: coverURL, EpisodeID: ep.ID, EpisodeName: name, EpisodeSort: ep.Sort, AirDate: date.UTC()})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SubjectName == items[j].SubjectName {
			return items[i].EpisodeSort < items[j].EpisodeSort
		}
		return items[i].SubjectName < items[j].SubjectName
	})
	return items, nil
}

func subjectCover(c collectionPage, subjectID int64) string {
	for _, item := range c.Data {
		if item.SubjectID == subjectID {
			return strings.TrimSpace(item.Subject.Images.Grid)
		}
	}
	return ""
}
func subjectName(c collectionPage, subjectID int64) string {
	for _, item := range c.Data {
		if item.SubjectID == subjectID {
			if name := strings.TrimSpace(item.Subject.NameCN); name != "" {
				return name
			}
			return strings.TrimSpace(item.Subject.Name)
		}
	}
	return ""
}
func bad(reason string, payload []byte) error {
	return &domain.BadResponseError{ProviderID: "bangumi", Reason: reason, Snippet: domain.Snippet(payload)}
}

// isIncompleteAirDate 识别 Bangumi 未定档剧集常见的空值、仅年份/年月（如 "2099"、"2026-12"）
// 或零占位日期（如 "0000-00-00"、"2026-12-00"）。真正的脏数据仍交给日期解析拒绝。
func isIncompleteAirDate(raw string) bool {
	if raw == "" {
		return true
	}
	parts := strings.Split(raw, "-")
	switch len(parts) {
	case 1:
		return kit.IsDigitsN(parts[0], 4)
	case 2:
		return kit.IsDigitsN(parts[0], 4) && kit.IsDigitsN(parts[1], 2) && parts[1] <= "12"
	case 3:
		if !kit.IsDigitsN(parts[0], 4) || !kit.IsDigitsN(parts[1], 2) || !kit.IsDigitsN(parts[2], 2) {
			return false
		}
		if parts[1] > "12" || parts[2] > "31" {
			return false
		}
		return parts[0] == "0000" || parts[1] == "00" || parts[2] == "00"
	default:
		return false
	}
}
