package app

import (
	"testing"

	"github.com/egoist/mygo"
)

// 只有用户能切走再切回的那类窗口才让 App 出现在 Cmd+Tab 中；
// 快捷窗口、翻译卡片和闪念输入行都是临时性的，不计入。
func TestActivationPolicyFollowsTheWindows(t *testing.T) {
	if got := activationPolicyFor(false); got != mygo.ActivationPolicyAccessory {
		t.Errorf("activationPolicyFor(false) = %q, want %q", got, mygo.ActivationPolicyAccessory)
	}
	if got := activationPolicyFor(true); got != mygo.ActivationPolicyRegular {
		t.Errorf("activationPolicyFor(true) = %q, want %q", got, mygo.ActivationPolicyRegular)
	}
}
