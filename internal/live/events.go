package live

import (
	"encoding/json"
	"strings"
)

const (
	eventPartial = "partial"
	eventFinal   = "final"
	eventSilence = "silence"
)

// asrEvent 表示一行 CrispASR --stream-json 输出。
//
// 不是 partial、final 或 silence 的行一律忽略。partial.text 已是当前完整句子，
// 而 final.text 是唯一会被翻译的字符串。t0/t1 为语音起止时间（音频时钟，秒），
// silence.t 为检测到静音的时刻。
type asrEvent struct {
	Kind  string
	Text  string
	T0    float64
	T1    float64
	T     float64
	hasT0 bool
	hasT1 bool
	hasT  bool
}

func ParseLine(line string) (asrEvent, bool) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] != '{' {
		return asrEvent{}, false
	}
	var event struct {
		Type string   `json:"type"`
		Text string   `json:"text"`
		T0   *float64 `json:"t0"`
		T1   *float64 `json:"t1"`
		T    *float64 `json:"t"`
	}
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		return asrEvent{}, false
	}
	parsed := asrEvent{Kind: event.Type, Text: event.Text}
	if event.T0 != nil {
		parsed.T0 = *event.T0
		parsed.hasT0 = true
	}
	if event.T1 != nil {
		parsed.T1 = *event.T1
		parsed.hasT1 = true
	}
	if event.T != nil {
		parsed.T = *event.T
		parsed.hasT = true
	}
	switch parsed.Kind {
	case eventPartial, eventFinal, eventSilence:
		return parsed, true
	default:
		return asrEvent{}, false
	}
}
