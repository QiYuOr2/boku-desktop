package live

import (
	"context"
	"strconv"
	"testing"
)

func TestPauseDurationSplitsSentencesAndParagraphs(t *testing.T) {
	ctx := withPauses(context.Background())
	svc := openLive(t)
	publish := func(state lineState) { svc.applyLine(state) }

	handleLine(ctx, `{"type":"final","text":"今日は晴れです。","t0":0,"t1":1}`, nil, nil, publish)
	handleLine(ctx, `{"type":"final","text":"部室に行きます。","t0":1.4,"t1":2}`, nil, nil, publish)
	view := svc.Snapshot()
	if len(view.Lines) != 2 || view.Lines[0].Paragraph || view.Lines[1].Paragraph {
		t.Fatalf("short pause joined a paragraph: %+v", view.Lines)
	}

	handleLine(ctx, `{"type":"silence","t":3.1}`, nil, nil, publish)
	handleLine(ctx, `{"type":"partial","text":"次の段落","t0":3.2,"t1":3.4}`, nil, nil, publish)
	view = svc.Snapshot()
	if view.Draft != "次の段落" || !view.DraftParagraph || len(view.Lines) != 2 {
		t.Fatalf("draft %q paragraph %v lines %+v", view.Draft, view.DraftParagraph, view.Lines)
	}

	handleLine(ctx, `{"type":"final","text":"次の段落です。まだ同じ段。","t0":3.2,"t1":4.5}`, nil, nil, publish)
	view = svc.Snapshot()
	if view.Draft != "" || view.DraftParagraph || len(view.Lines) != 4 {
		t.Fatalf("after final draft %q paragraph %v lines %+v", view.Draft, view.DraftParagraph, view.Lines)
	}
	if view.Lines[2].Source != "次の段落です。" || !view.Lines[2].Paragraph || view.Lines[3].Source != "まだ同じ段。" || view.Lines[3].Paragraph {
		t.Fatalf("%+v", view.Lines)
	}
}

func TestParagraphPauseBoundary(t *testing.T) {
	ctx := withPauses(context.Background())
	svc := openLive(t)
	publish := func(state lineState) { svc.applyLine(state) }
	handleLine(ctx, `{"type":"final","text":"一。","t0":0,"t1":5}`, nil, nil, publish)
	below := strconv.FormatFloat(5+paragraphPause-0.01, 'f', 2, 64)
	handleLine(ctx, `{"type":"final","text":"二。","t0":`+below+`,"t1":6}`, nil, nil, publish)
	if svc.Snapshot().Lines[1].Paragraph {
		t.Fatal("a pause just under a second started a paragraph")
	}
	above := strconv.FormatFloat(6+paragraphPause, 'f', 2, 64)
	handleLine(ctx, `{"type":"final","text":"三。","t0":`+above+`,"t1":8}`, nil, nil, publish)
	lines := svc.Snapshot().Lines
	if len(lines) != 3 || !lines[2].Paragraph {
		t.Fatalf("%+v", lines)
	}
}

func TestSilenceInsideAnOpenSentenceDoesNotStartAParagraph(t *testing.T) {
	ctx := withPauses(context.Background())
	svc := openLive(t)
	publish := func(state lineState) { svc.applyLine(state) }
	handleLine(ctx, `{"type":"final","text":"一。","t0":0,"t1":1}`, nil, nil, publish)
	handleLine(ctx, `{"type":"partial","text":"途中","t0":1.2,"t1":1.4}`, nil, nil, publish)
	handleLine(ctx, `{"type":"silence","t":4}`, nil, nil, publish)
	if view := svc.Snapshot(); view.DraftParagraph {
		t.Fatal("silence during an open sentence started a paragraph")
	}
	handleLine(ctx, `{"type":"final","text":"二。","t0":1.2,"t1":1.8}`, nil, nil, publish)
	lines := svc.Snapshot().Lines
	if len(lines) != 2 || lines[1].Paragraph || lines[1].Source != "二。" {
		t.Fatalf("%+v", lines)
	}
}

func TestEmptyFinalStillKeepsThePause(t *testing.T) {
	ctx := withPauses(context.Background())
	svc := openLive(t)
	publish := func(state lineState) { svc.applyLine(state) }
	handleLine(ctx, `{"type":"final","text":"","t0":0,"t1":1}`, nil, nil, publish)
	handleLine(ctx, `{"type":"silence","t":2.2}`, nil, nil, publish)
	handleLine(ctx, `{"type":"final","text":"三。","t0":2.3,"t1":3}`, nil, nil, publish)
	lines := svc.Snapshot().Lines
	if len(lines) != 1 || !lines[0].Paragraph || lines[0].Source != "三。" {
		t.Fatalf("%+v", lines)
	}
}

func TestUntimedFinalsDoNotInventAParagraph(t *testing.T) {
	ctx := withPauses(context.Background())
	svc := openLive(t)
	publish := func(state lineState) { svc.applyLine(state) }
	handleLine(ctx, `{"type":"final","text":"一。"}`, nil, nil, publish)
	handleLine(ctx, `{"type":"final","text":"二。三。"}`, nil, nil, publish)
	lines := svc.Snapshot().Lines
	if len(lines) != 3 || lines[0].Paragraph || lines[1].Paragraph || lines[2].Paragraph {
		t.Fatalf("%+v", lines)
	}
}
