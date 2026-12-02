package app

import (
	"runtime"

	"github.com/egoist/mygo"
)

// syncActivationPolicy 让 App 在 Dock 与 Cmd+Tab 中的存在感和统一主窗口是否打开保持一致。
//
// 托盘 App 常驻时作为 accessory：无 Dock 图标、无 Cmd+Tab 条目；
// 打开统一主窗口时切为 regular 进入任务切换器，关闭主窗口后销毁并恢复 accessory。
//
// 快捷悬浮窗、划词翻译卡片、实时翻译浮窗与闪念快记条都是瞬时浮层，刻意不计入。
func (s *State) syncActivationPolicy() {
	if runtime.GOOS != "darwin" || s.app == nil {
		return
	}
	s.app.SetActivationPolicy(activationPolicyFor(s.mainWindow != nil))
}

// activationPolicyFor 是规则本身，与窗口分离，使得「主窗口是否把 App 放进 Cmd+Tab」
// 无需会话即可测试。
func activationPolicyFor(mainWindowOpen bool) mygo.ActivationPolicy {
	if mainWindowOpen {
		return mygo.ActivationPolicyRegular
	}
	return mygo.ActivationPolicyAccessory
}
