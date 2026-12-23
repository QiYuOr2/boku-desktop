package presentation

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSplitSVGPathLayersPreservesRootAttributesAndParses(t *testing.T) {
	raw := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M11 3.75H8V20.25H11"/><path d="M10 12L21.25 12"/></svg>`)
	layers, err := splitSVGPathLayers(raw)
	if err != nil {
		t.Fatalf("splitSVGPathLayers: %v", err)
	}
	if len(layers) != 2 {
		t.Fatalf("len(layers) = %d, want 2", len(layers))
	}
	for i, layer := range layers {
		if _, err := ui.ParseSVG(layer); err != nil {
			t.Fatalf("layer %d ParseSVG failed: %v\n%s", i, err, string(layer))
		}
	}
}

func TestSplitSVGPathLayersRejectsInvalidOrEmpty(t *testing.T) {
	if _, err := splitSVGPathLayers([]byte(`<svg viewBox="0 0 24 24"></svg>`)); err == nil {
		t.Fatal("expected error for empty svg")
	}
	if _, err := splitSVGPathLayers([]byte(`not xml`)); err == nil {
		t.Fatal("expected error for invalid xml")
	}
}
