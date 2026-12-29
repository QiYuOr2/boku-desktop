package tokensci

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "providers", "tokensci", name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestParseAndSummarizePeriods(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	ds, err := ParseDailyResponse(readFixture(t, "daily_ok.json"), "https://tokens.ci/api/v1/users/octocat/daily?period=all", 200, now)
	if err != nil {
		t.Fatalf("ParseDailyResponse = %v", err)
	}
	models, err := ParseModelsResponse(readFixture(t, "models_ok.json"), "https://tokens.ci/api/v1/users/octocat/models?period=all", 200)
	if err != nil {
		t.Fatalf("ParseModelsResponse = %v", err)
	}
	ds.Models = models
	if ds.Username != "octocat" || len(ds.Days) != 4 || len(ds.Models) != 3 {
		t.Fatalf("got username=%q days=%d models=%d, want octocat / 4 / 3", ds.Username, len(ds.Days), len(ds.Models))
	}

	// 月（近 30 天：2026-11-29 .. 2026-12-28）包含 12-10 和 12-28 两天。
	month := Summarize(ds, PeriodMonth, now)
	if len(month.Bars) != 30 {
		t.Fatalf("month bars = %d, want 30", len(month.Bars))
	}
	if month.TotalTokens != 1_400_000_000 || month.TotalCostMinor != 59234 || month.ActiveDays != 2 {
		t.Fatalf("month summary = %+v", month)
	}
	if !month.Bars[29].Highlight {
		t.Error("today bar should be highlighted")
	}

	// 年（近 52 周热力图：2026-01-05 .. 2026-12-28）包含 2026-06-15、12-10、12-28，不含 2025-11-10。
	year := Summarize(ds, PeriodYear, now)
	if year.TotalTokens != 2_250_000_000 || year.TotalCostMinor != 90259 || year.ActiveDays != 3 {
		t.Fatalf("year summary = %+v", year)
	}
	if len(year.HeatWeeks) != 52 || len(year.HeatWeeks[51]) != 7 {
		t.Fatalf("year heat weeks shape = %d×%d, want 52×7", len(year.HeatWeeks), len(year.HeatWeeks[0]))
	}
	// 2026-12-28 是周一，最后一周第 0 格应是当天且为最高档（900M），周二..周日为未来空白格。
	lastWeek := year.HeatWeeks[51]
	if lastWeek[0].Date != "2026-12-28" || lastWeek[0].Level != 4 {
		t.Fatalf("today heat cell = %+v, want 2026-12-28 level 4", lastWeek[0])
	}
	if !lastWeek[1].Future {
		t.Fatalf("tomorrow heat cell should be marked Future: %+v", lastWeek[1])
	}

	// 全部（4 天全计入，并附按 Token 降序排列的模型排名与占比）。
	all := Summarize(ds, PeriodAll, now)
	if all.TotalTokens != 2_370_000_000 || all.TotalCostMinor != 94809 || all.ActiveDays != 4 {
		t.Fatalf("all summary = %+v", all)
	}
	if all.StartDate != "2025-11-10" || all.EndDate != "2026-12-28" {
		t.Fatalf("all range = %s..%s", all.StartDate, all.EndDate)
	}
	if len(all.Models) != 3 {
		t.Fatalf("all models = %d, want 3", len(all.Models))
	}
	if all.Models[0].Model != "claude-opus-4-6" || all.Models[0].SharePct != 57 {
		t.Fatalf("top model = %+v, want claude-opus-4-6 57%%", all.Models[0])
	}
	if all.Models[1].Model != "gpt-5.4" || all.Models[2].Model != "gemini-3.1-pro" {
		t.Fatalf("model order unexpected: %+v", all.Models)
	}
}

func TestParseModelsResponseRejectsMalformedPayloads(t *testing.T) {
	cases := []struct {
		name    string
		payload []byte
	}{
		{"fixture malformed", readFixture(t, "models_malformed.json")},
		{"invalid json", []byte(`{not-json`)},
		{"missing username", []byte(`{"models":[]}`)},
		{"missing models", []byte(`{"username":"octocat"}`)},
		{"negative cost", []byte(`{"username":"octocat","models":[{"model":"gpt-5","tokens":10,"cost":-1}]}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseModelsResponse(tc.payload, "https://tokens.ci/api/v1/users/octocat/models?period=all", 200)
			if !errors.Is(err, domain.ErrProviderBadResponse) {
				t.Fatalf("err = %v, want ErrProviderBadResponse", err)
			}
		})
	}
}

func TestParseDailyResponseRejectsMalformedPayloads(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name    string
		payload []byte
	}{
		{"fixture malformed", readFixture(t, "daily_malformed.json")},
		{"invalid json", []byte(`{not-json`)},
		{"missing username", []byte(`{"daily":[]}`)},
		{"missing daily", []byte(`{"username":"octocat"}`)},
		{"negative tokens", []byte(`{"username":"octocat","daily":[{"date":"2026-12-28","tokens":-1}]}`)},
		{"negative cost", []byte(`{"username":"octocat","daily":[{"date":"2026-12-28","tokens":10,"cost":-0.5}]}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseDailyResponse(tc.payload, "https://tokens.ci/api/v1/users/octocat/daily?period=all", 200, now)
			if !errors.Is(err, domain.ErrProviderBadResponse) {
				t.Fatalf("err = %v, want ErrProviderBadResponse", err)
			}
		})
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := FormatTokens(144_087_465_473); got != "144B" {
		t.Errorf("FormatTokens(144B) = %q, want 144B", got)
	}
	if got := FormatTokens(42_257_631_932); got != "42.3B" {
		t.Errorf("FormatTokens(42.3B) = %q, want 42.3B", got)
	}
	if got := FormatTokens(856_200_000); got != "856M" {
		t.Errorf("FormatTokens(856M) = %q, want 856M", got)
	}
	if got := FormatTokens(1_540_000); got != "1.54M" {
		t.Errorf("FormatTokens(1.54M) = %q, want 1.54M", got)
	}
	if got := FormatTokens(850); got != "850" {
		t.Errorf("FormatTokens(850) = %q, want 850", got)
	}
	if got := FormatUSDMinor(1720465); got != "$17,204.65" {
		t.Errorf("FormatUSDMinor = %q, want $17,204.65", got)
	}
	if got := FormatUSDMinor(42); got != "$0.42" {
		t.Errorf("FormatUSDMinor = %q, want $0.42", got)
	}
}
