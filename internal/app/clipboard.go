package app

import (
	"github.com/egoist/mygo/ui"

	"boku/internal/presentation"
)

func (s *State) clipboardRegion(c *ui.Context) { s.clipboardUI.QuickView(c, s.clipboardDesign()) }

func (s *State) openHistory() {
	if s.clipboard == nil {
		return
	}
	s.openMainPage(presentation.PageTools)
}
