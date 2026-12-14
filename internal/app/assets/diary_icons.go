package assets

import _ "embed"

// 日记详情页与编辑器使用的 kubai-icons 线性图标（24×24，currentColor 描边）。
var (
	//go:embed diary-back.svg
	diaryBackSVG []byte
	//go:embed diary-edit.svg
	diaryEditSVG []byte
	//go:embed diary-trash.svg
	diaryTrashSVG []byte
	//go:embed diary-sidebar-close.svg
	diarySidebarCloseSVG []byte
	//go:embed diary-sidebar-open.svg
	diarySidebarOpenSVG []byte
	//go:embed diary-calendar.svg
	diaryCalendarSVG []byte
	//go:embed diary-location.svg
	diaryLocationSVG []byte
	//go:embed diary-weather.svg
	diaryWeatherSVG []byte
	//go:embed diary-tag.svg
	diaryTagSVG []byte

	//go:embed ed-bold.svg
	edBoldSVG []byte
	//go:embed ed-italic.svg
	edItalicSVG []byte
	//go:embed ed-strike.svg
	edStrikeSVG []byte
	//go:embed ed-heading.svg
	edHeadingSVG []byte
	//go:embed ed-list.svg
	edListSVG []byte
	//go:embed ed-quote.svg
	edQuoteSVG []byte
	//go:embed ed-palette.svg
	edPaletteSVG []byte
	//go:embed ed-image.svg
	edImageSVG []byte
)

func DiaryBack() []byte         { return diaryBackSVG }
func DiaryEdit() []byte         { return diaryEditSVG }
func DiaryTrash() []byte        { return diaryTrashSVG }
func DiarySidebarClose() []byte { return diarySidebarCloseSVG }
func DiarySidebarOpen() []byte  { return diarySidebarOpenSVG }
func DiaryCalendar() []byte     { return diaryCalendarSVG }
func DiaryLocation() []byte     { return diaryLocationSVG }
func DiaryWeather() []byte      { return diaryWeatherSVG }
func DiaryTag() []byte          { return diaryTagSVG }

func EditorBold() []byte    { return edBoldSVG }
func EditorItalic() []byte  { return edItalicSVG }
func EditorStrike() []byte  { return edStrikeSVG }
func EditorHeading() []byte { return edHeadingSVG }
func EditorList() []byte    { return edListSVG }
func EditorQuote() []byte   { return edQuoteSVG }
func EditorPalette() []byte { return edPaletteSVG }
func EditorImage() []byte   { return edImageSVG }
