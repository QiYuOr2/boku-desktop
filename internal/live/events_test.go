package live

import "testing"

func TestParseLineKeepsTheEventText(t *testing.T) {
	event, ok := ParseLine(`{"type":"partial","utterance_id":1,"text":"こんにちは","t0":1}`)
	if !ok || event.Kind != "partial" || event.Text != "こんにちは" || !event.hasT0 || event.T0 != 1 || event.hasT1 {
		t.Fatalf("%+v %v", event, ok)
	}
	event, ok = ParseLine(`{"type":"final","text":"こんにちは。","t0":0,"t1":1.5}`)
	if !ok || event.Kind != "final" || event.Text != "こんにちは。" || !event.hasT0 || !event.hasT1 || event.T1 != 1.5 {
		t.Fatalf("final %+v", event)
	}
	event, ok = ParseLine(`{"type":"silence","t":1.2}`)
	if !ok || event.Kind != "silence" || !event.hasT || event.T != 1.2 {
		t.Fatalf("silence %+v %v", event, ok)
	}
	event, ok = ParseLine(`{"type":"final","text":"こんにちは。"}`)
	if !ok || event.hasT0 || event.hasT1 || event.hasT {
		t.Fatalf("untimed final %+v", event)
	}
}

func TestParseLineDropsAnythingElse(t *testing.T) {
	for _, line := range []string{"", "loading model", "{", `{"type":"word","text":"x"}`, `{"text":"x"}`} {
		if _, ok := ParseLine(line); ok {
			t.Fatalf("accepted %q", line)
		}
	}
}
