package presentation

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

// 内置官方 Geist 与 Geist Mono 可变字体（SIL OFL 1.1），保证 Windows / macOS / Linux
// 在未预装 Geist 时也能渲染一致的现代西文与数字字形，不回退到 Segoe UI / Consolas。
var (
	//go:embed fonts/Geist-Variable.ttf
	geistVariableTTF []byte
	//go:embed fonts/GeistMono-Variable.ttf
	geistMonoVariableTTF []byte

	fontsOnce sync.Once
)

// EnsureFonts 将内置的 Geist 与 Geist Mono 注册到 MyGo 文本系统（进程生命周期内只执行一次）。
func EnsureFonts() {
	fontsOnce.Do(func() {
		_ = ui.RegisterFont(geistVariableTTF, "Geist")
		_ = ui.RegisterFont(geistMonoVariableTTF, "Geist Mono")
	})
}
