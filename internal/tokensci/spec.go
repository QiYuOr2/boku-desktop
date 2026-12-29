// Package tokensci 接入 Tokens.ci 只读用量接口，在本地按「月 / 年 / 全部」聚合 AI 编程 Token 消耗与估算花费。
package tokensci

import "time"

// Period 是看板卡片支持切换的统计周期。
type Period string

const (
	PeriodMonth Period = "month"
	PeriodYear  Period = "year"
	PeriodAll   Period = "all"
)

func (p Period) Valid() bool {
	return p == PeriodMonth || p == PeriodYear || p == PeriodAll
}

// Breakdown 记录各类型 Token 构成（均为非负整数）。
type Breakdown struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cacheRead"`
	CacheWrite int64 `json:"cacheWrite"`
	Reasoning  int64 `json:"reasoning"`
}

func (b Breakdown) Total() int64 {
	return b.Input + b.Output + b.CacheRead + b.CacheWrite + b.Reasoning
}

// DailyRecord 是 Tokens.ci 单日用量聚合行。
// 金额统一使用整数美元分（CostMinor），遵循仓库金额规则。
type DailyRecord struct {
	Date      string    `json:"date"`
	Tokens    int64     `json:"tokens"`
	CostMinor int64     `json:"costMinor"`
	Breakdown Breakdown `json:"breakdown"`
}

// ModelUsage 记录单个模型的累计 Token 用量与估算花费（整数美元分）。
type ModelUsage struct {
	Model     string `json:"model"`
	Tokens    int64  `json:"tokens"`
	CostMinor int64  `json:"costMinor"`
}

// Dataset 是单次拉取并解析后的全量日级与模型数据集（可离线即时切分月 / 年 / 全部）。
type Dataset struct {
	Username      string        `json:"username"`
	FetchedAt     time.Time     `json:"fetchedAt"`
	Days          []DailyRecord `json:"days"`
	Models        []ModelUsage  `json:"models,omitempty"`
	ModelsFetched bool          `json:"modelsFetched,omitempty"`
}

// BarPoint 描述月视图（30 天日柱）中的单根柱条。
type BarPoint struct {
	Label      string
	Tooltip    string
	Tokens     int64
	CostMinor  int64
	ActiveDays int
	Highlight  bool
}

// HeatCell 描述「年」52 周热力图网格中的单个日历格。
type HeatCell struct {
	Date      string
	Tokens    int64
	CostMinor int64
	Level     int // 0（无记录）.. 4（最高档）
	Tooltip   string
	Future    bool
}

// ModelRank 描述「全部」视图中按用量降序排列的单个模型排名行。
type ModelRank struct {
	Model     string
	Tokens    int64
	CostMinor int64
	SharePct  int // 0..100
	Tooltip   string
}

// PeriodSummary 是某个统计周期（月 / 年 / 全部）的完整展示摘要。
type PeriodSummary struct {
	Period         Period
	TotalTokens    int64
	TotalCostMinor int64
	ActiveDays     int
	DailyAverage   int64
	StartDate      string
	EndDate        string
	Breakdown      Breakdown
	Bars           []BarPoint
	HeatWeeks      [][]HeatCell
	Models         []ModelRank
}
