package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/atomicfile"
)

const (
	// HistoryFileName 是面板（额度、余额、电费等）逐条追加的本地历史读数账本，供后续统计与图表直接拉取。
	HistoryFileName = "panel_history.json"
	historyVersion  = 1
)

// HistoryRecord 是一条不可原地覆盖的面板读数记录（类似 Apple 端 smartenergy-usage.json 的账本模型）。
type HistoryRecord struct {
	ID           string              `json:"id"`
	PanelID      string              `json:"panelId"`
	ProviderID   string              `json:"providerId"`
	ObservedAt   time.Time           `json:"observedAt"`
	Status       string              `json:"status"`
	Currency     string              `json:"currency,omitempty"`
	Message      string              `json:"message,omitempty"`
	Observations []cachedObservation `json:"observations"`
}

type historyDocument struct {
	Version int             `json:"version"`
	Records []HistoryRecord `json:"records"`
}

// HistoryStore 管理本地追加式面板读数账本：
//   - 绝不用空白或 error 快照污染账本；
//   - 按 (panelId, observedAt) 幂等去重，已写入的历史点永不被原地覆盖；
//   - 若同一面板在同一自然小时内连续三条读数指标值完全一致，保留该小时首尾两条即可无损还原趋势；
//   - 若磁盘文件损坏或版本高于本客户端，仅记录日志且绝不覆写原文件。
type HistoryStore struct {
	mu   sync.Mutex
	path string
}

func NewHistoryStore(path string) *HistoryStore {
	return &HistoryStore{path: strings.TrimSpace(path)}
}

// Record 把一条有效快照追加进本地历史账本。非法、error 或空 observations 直接忽略。
func (h *HistoryStore) Record(snap domain.Snapshot) error {
	if h == nil || h.path == "" {
		return nil
	}
	rec, ok := historyRecordFromSnapshot(snap)
	if !ok {
		return nil
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	records, err := h.readLocked()
	if err != nil {
		return err
	}
	if !mergeHistoryRecord(&records, rec) {
		return nil
	}
	return h.writeLocked(records)
}

// Records 按时间升序返回指定面板（空串表示全部面板）的历史读数记录。
func (h *HistoryStore) Records(panelID string) ([]HistoryRecord, error) {
	if h == nil || h.path == "" {
		return nil, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	records, err := h.readLocked()
	if err != nil {
		return nil, err
	}
	panelID = strings.TrimSpace(panelID)
	if panelID == "" {
		return append([]HistoryRecord(nil), records...), nil
	}
	out := make([]HistoryRecord, 0)
	for _, r := range records {
		if r.PanelID == panelID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (h *HistoryStore) readLocked() ([]HistoryRecord, error) {
	data, err := os.ReadFile(h.path)
	if errors.Is(err, os.ErrNotExist) {
		return []HistoryRecord{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read panel history: %w", err)
	}
	var doc historyDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode panel history: %w", err)
	}
	if doc.Version != historyVersion {
		return nil, fmt.Errorf("panel history: unsupported version %d", doc.Version)
	}
	if doc.Records == nil {
		return []HistoryRecord{}, nil
	}
	return doc.Records, nil
}

func (h *HistoryStore) writeLocked(records []HistoryRecord) error {
	encoded, err := json.Marshal(historyDocument{
		Version: historyVersion,
		Records: records,
	})
	if err != nil {
		return fmt.Errorf("encode panel history: %w", err)
	}
	if err := atomicfile.Write(h.path, append(encoded, '\n')); err != nil {
		return fmt.Errorf("write panel history: %w", err)
	}
	return nil
}

func historyRecordFromSnapshot(snap domain.Snapshot) (HistoryRecord, bool) {
	if snap.Status == domain.StatusError || len(snap.Observations) == 0 || snap.ObservedAt.IsZero() {
		return HistoryRecord{}, false
	}
	if err := snap.Validate(); err != nil {
		return HistoryRecord{}, false
	}
	item := encodeCachedSnapshot(cached{snapshot: snap, fetchedAt: snap.ObservedAt.UTC()})
	if len(item.Observations) == 0 {
		return HistoryRecord{}, false
	}
	id, err := domain.NewIDAt(snap.ObservedAt.UTC())
	if err != nil {
		slog.Warn("generate panel history id failed", "err", err)
		return HistoryRecord{}, false
	}
	return HistoryRecord{
		ID:           id,
		PanelID:      item.PanelID,
		ProviderID:   item.ProviderID,
		ObservedAt:   item.ObservedAt.UTC(),
		Status:       item.Status,
		Currency:     item.Currency,
		Message:      item.Message,
		Observations: item.Observations,
	}, true
}

func mergeHistoryRecord(records *[]HistoryRecord, next HistoryRecord) bool {
	list := *records
	for _, existing := range list {
		if existing.PanelID == next.PanelID && existing.ObservedAt.Equal(next.ObservedAt) {
			return false
		}
	}

	// 同一面板在同一自然小时内出现连续三条观测值完全一致的读数时，只保留首尾两条。
	var samePanel []int
	for i, r := range list {
		if r.PanelID == next.PanelID {
			samePanel = append(samePanel, i)
		}
	}
	if len(samePanel) >= 2 {
		prev2 := list[samePanel[len(samePanel)-2]]
		prev1Idx := samePanel[len(samePanel)-1]
		prev1 := list[prev1Idx]
		if canCoalesceHistory(prev2, prev1, next) {
			list[prev1Idx] = next
			*records = list
			return true
		}
	}

	list = append(list, next)
	sort.SliceStable(list, func(i, j int) bool {
		if !list[i].ObservedAt.Equal(list[j].ObservedAt) {
			return list[i].ObservedAt.Before(list[j].ObservedAt)
		}
		return list[i].PanelID < list[j].PanelID
	})
	*records = list
	return true
}

func canCoalesceHistory(prev2, prev1, next HistoryRecord) bool {
	if prev2.ObservedAt.After(prev1.ObservedAt) || prev1.ObservedAt.After(next.ObservedAt) {
		return false
	}
	if !sameNaturalHour(prev2.ObservedAt, next.ObservedAt) {
		return false
	}
	return sameObservationValues(prev2.Observations, prev1.Observations) &&
		sameObservationValues(prev1.Observations, next.Observations)
}

func sameNaturalHour(a, b time.Time) bool {
	au, bu := a.UTC(), b.UTC()
	return au.Year() == bu.Year() && au.YearDay() == bu.YearDay() && au.Hour() == bu.Hour()
}

func sameObservationValues(a, b []cachedObservation) bool {
	if len(a) != len(b) {
		return false
	}
	byKey := make(map[string]cachedObservation, len(a))
	for _, obs := range a {
		byKey[obs.MetricKey] = obs
	}
	for _, obs := range b {
		other, ok := byKey[obs.MetricKey]
		if !ok || other.Kind != obs.Kind || other.Number != obs.Number || other.Text != obs.Text {
			return false
		}
	}
	return true
}
