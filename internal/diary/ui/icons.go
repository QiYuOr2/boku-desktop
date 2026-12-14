package ui

import (
	"boku/internal/app/assets"
	"github.com/egoist/mygo/ui"
)

type diaryIcons struct {
	loaded bool

	back         *ui.SVG
	edit         *ui.SVG
	trash        *ui.SVG
	sidebarClose *ui.SVG
	sidebarOpen  *ui.SVG
	calendar     *ui.SVG
	location     *ui.SVG
	weather      *ui.SVG
	tag          *ui.SVG

	bold    *ui.SVG
	italic  *ui.SVG
	strike  *ui.SVG
	code    *ui.SVG
	heading *ui.SVG
	list    *ui.SVG
	quote   *ui.SVG
	palette *ui.SVG
	image   *ui.SVG
	link    *ui.SVG
}

func (s *State) ensureIcons() *diaryIcons {
	if s.icons.loaded {
		return &s.icons
	}
	s.icons.loaded = true
	parse := func(raw []byte) *ui.SVG {
		svg, err := ui.ParseSVG(raw)
		if err != nil {
			return nil
		}
		return svg
	}
	s.icons.back = parse(assets.DiaryBack())
	s.icons.edit = parse(assets.DiaryEdit())
	s.icons.trash = parse(assets.DiaryTrash())
	s.icons.sidebarClose = parse(assets.DiarySidebarClose())
	s.icons.sidebarOpen = parse(assets.DiarySidebarOpen())
	s.icons.calendar = parse(assets.DiaryCalendar())
	s.icons.location = parse(assets.DiaryLocation())
	s.icons.weather = parse(assets.DiaryWeather())
	s.icons.tag = parse(assets.DiaryTag())

	s.icons.bold = parse(assets.EditorBold())
	s.icons.italic = parse(assets.EditorItalic())
	s.icons.strike = parse(assets.EditorStrike())
	s.icons.code = parse(assets.HistoryCode())
	s.icons.heading = parse(assets.EditorHeading())
	s.icons.list = parse(assets.EditorList())
	s.icons.quote = parse(assets.EditorQuote())
	s.icons.palette = parse(assets.EditorPalette())
	s.icons.image = parse(assets.EditorImage())
	s.icons.link = parse(assets.HistoryLink())
	return &s.icons
}
