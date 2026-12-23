package panel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/atomicfile"
)

const (
	// CacheFileName 是所有余额与额度面板的本地快照缓存文件名，存在用户数据目录下。
	CacheFileName = "panel_snapshots.json"
	cacheVersion  = 1
)

// Cache 持久化每个面板最近一次成功获取的快照，冷启动时立刻呈现上次读数，避免满屏 loading。
// 它是可再生的展示缓存：文件缺失、损坏或版本不符均按缓存未命中处理，绝不影响启动。
type Cache struct{ path string }

func NewCache(path string) *Cache { return &Cache{path: strings.TrimSpace(path)} }

type cachedSnapshotFile struct {
	Version   int                           `json:"version"`
	Snapshots map[string]cachedSnapshotItem `json:"snapshots"`
}

type cachedSnapshotItem struct {
	PanelID      string              `json:"panelId"`
	ProviderID   string              `json:"providerId"`
	FetchedAt    time.Time           `json:"fetchedAt"`
	ObservedAt   time.Time           `json:"observedAt"`
	Status       string              `json:"status"`
	Currency     string              `json:"currency,omitempty"`
	Message      string              `json:"message,omitempty"`
	Observations []cachedObservation `json:"observations"`
}

type cachedObservation struct {
	MetricKey  string    `json:"metricKey"`
	Kind       string    `json:"kind"` // "number" | "duration" | "text"
	Number     int64     `json:"number,omitempty"`
	Text       string    `json:"text,omitempty"`
	ObservedAt time.Time `json:"observedAt"`
}

// Load 读取磁盘上所有结构完整的面板快照。读取失败或版本不符一律返回 nil。
func (c *Cache) Load() map[string]cached {
	if c == nil || c.path == "" {
		return nil
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil
	}
	var saved cachedSnapshotFile
	if err := json.Unmarshal(data, &saved); err != nil || saved.Version != cacheVersion || len(saved.Snapshots) == 0 {
		return nil
	}
	out := make(map[string]cached, len(saved.Snapshots))
	for id, item := range saved.Snapshots {
		snap, ok := decodeCachedSnapshot(item)
		if !ok || strings.TrimSpace(id) == "" || item.FetchedAt.IsZero() {
			continue
		}
		out[id] = cached{
			snapshot:  snap,
			fetchedAt: item.FetchedAt.UTC(),
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Save 原子写回当前内存中的所有有效面板快照。
func (c *Cache) Save(entries map[string]cached) error {
	if c == nil || c.path == "" {
		return nil
	}
	if len(entries) == 0 {
		if err := os.Remove(c.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove empty panel snapshot cache: %w", err)
		}
		return nil
	}
	snapshots := make(map[string]cachedSnapshotItem, len(entries))
	for id, entry := range entries {
		if strings.TrimSpace(id) == "" || entry.fetchedAt.IsZero() {
			continue
		}
		snapshots[id] = encodeCachedSnapshot(entry)
	}
	encoded, err := json.Marshal(cachedSnapshotFile{
		Version:   cacheVersion,
		Snapshots: snapshots,
	})
	if err != nil {
		return fmt.Errorf("encode panel snapshot cache: %w", err)
	}
	if err := atomicfile.Write(c.path, append(encoded, '\n')); err != nil {
		return fmt.Errorf("write panel snapshot cache: %w", err)
	}
	return nil
}

func encodeCachedSnapshot(entry cached) cachedSnapshotItem {
	obs := make([]cachedObservation, 0, len(entry.snapshot.Observations))
	for _, o := range entry.snapshot.Observations {
		item := cachedObservation{
			MetricKey:  o.MetricKey,
			ObservedAt: o.ObservedAt.UTC(),
		}
		switch {
		case isNumberValue(o.Value):
			v, _ := o.Value.Number()
			item.Kind = "number"
			item.Number = v
		case isDurationValue(o.Value):
			v, _ := o.Value.DurationSeconds()
			item.Kind = "duration"
			item.Number = v
		case isTextValue(o.Value):
			v, _ := o.Value.Text()
			item.Kind = "text"
			item.Text = v
		default:
			continue
		}
		obs = append(obs, item)
	}
	return cachedSnapshotItem{
		PanelID:      entry.snapshot.PanelID,
		ProviderID:   entry.snapshot.ProviderID,
		FetchedAt:    entry.fetchedAt.UTC(),
		ObservedAt:   entry.snapshot.ObservedAt.UTC(),
		Status:       string(entry.snapshot.Status),
		Currency:     entry.snapshot.Currency,
		Message:      entry.snapshot.Message,
		Observations: obs,
	}
}

func decodeCachedSnapshot(item cachedSnapshotItem) (domain.Snapshot, bool) {
	obs := make([]domain.Observation, 0, len(item.Observations))
	for _, o := range item.Observations {
		var val domain.Value
		switch o.Kind {
		case "number":
			val = domain.NumberValue(o.Number)
		case "duration":
			val = domain.DurationValue(o.Number)
		case "text":
			val = domain.TextValue(o.Text)
		default:
			return domain.Snapshot{}, false
		}
		obs = append(obs, domain.Observation{
			MetricKey:  o.MetricKey,
			Value:      val,
			ObservedAt: o.ObservedAt.UTC(),
		})
	}
	snap := domain.Snapshot{
		PanelID:      item.PanelID,
		ProviderID:   item.ProviderID,
		ObservedAt:   item.ObservedAt.UTC(),
		Status:       domain.SnapshotStatus(item.Status),
		Currency:     item.Currency,
		Message:      item.Message,
		Observations: obs,
	}
	if err := snap.Validate(); err != nil {
		return domain.Snapshot{}, false
	}
	return snap, true
}

func isNumberValue(v domain.Value) bool {
	_, ok := v.Number()
	return ok
}

func isDurationValue(v domain.Value) bool {
	_, ok := v.DurationSeconds()
	return ok
}

func isTextValue(v domain.Value) bool {
	_, ok := v.Text()
	return ok
}
