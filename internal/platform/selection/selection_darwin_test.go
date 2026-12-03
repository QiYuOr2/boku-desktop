//go:build darwin

package selection

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"boku/internal/domain"
)

// TestByHand 读取前台应用的选中文本。需要桌面会话、已选中的文本和辅助功能权限，
// 因此不属于常规测试；用 BOKU_SELECTION_PROBE=1 手动运行。
func TestByHand(t *testing.T) {
	if os.Getenv("BOKU_SELECTION_PROBE") == "" {
		t.Skip("set BOKU_SELECTION_PROBE=1 and select some text in another application")
	}
	// 只用辅助功能：复制回退需要运行中的应用和它的剪贴板，测试进程没有。
	// 真实应用通过快捷键走那条路径。
	text, err := New(Options{}).SelectedText(context.Background())
	if err != nil {
		t.Fatalf("read the selection: %v", err)
	}
	if text == "" {
		t.Fatal("the platform answered nothing")
	}
	t.Logf("selected text: %q", text)
}

func TestAccessibilityFrameworksLoad(t *testing.T) {
	if !loadAX() {
		t.Fatal("the Accessibility framework did not load")
	}
	if !loadCoreGraphics() {
		t.Fatal("Core Graphics did not load")
	}
	if axIsProcessTrustedWithOptionsFunc == nil {
		t.Fatal("AXIsProcessTrustedWithOptions did not load")
	}
	if axCopyParameterizedAttributeValue == nil || axSetAttributeValue == nil {
		t.Fatal("the Accessibility fallback functions did not load")
	}
	if axFocusedApplication == 0 || axSelectedTextRange == 0 || axStringForRange == 0 || axManualAccessibility == 0 {
		t.Fatal("the Accessibility fallback attributes did not load")
	}
	if axTrustedCheckOptionPrompt == 0 || cfBooleanTrue == 0 ||
		cfDictionaryCreate == nil || cfDictionaryKeyCallBacks == 0 || cfDictionaryValueCallBacks == 0 {
		t.Fatal("the Accessibility prompt dictionary is incomplete")
	}
	if cgEventSourceCreate == nil || cgEventGetFlags == nil {
		t.Fatal("the Core Graphics event source functions did not load")
	}
}

func TestKeyboardEventAppliesExplicitFlags(t *testing.T) {
	if !loadCoreGraphics() {
		t.Skip("Core Graphics is not available")
	}
	source := cgEventSourceCreate(kCGEventSourceStatePrivate)
	if source == 0 {
		t.Fatal("CGEventSourceCreate(kCGEventSourceStatePrivate) returned nil")
	}
	defer cfRelease(source)

	cleared := newKeyboardEvent(source, keyCodeC, false, 0)
	if cleared == 0 {
		t.Fatal("newKeyboardEvent returned nil for zero flags")
	}
	defer cfRelease(cleared)
	if got := cgEventGetFlags(cleared); got != 0 {
		t.Errorf("CGEventGetFlags(cleared) = %#x, want 0", got)
	}

	command := newKeyboardEvent(source, keyCodeC, true, kCGEventFlagMaskCommand)
	if command == 0 {
		t.Fatal("newKeyboardEvent returned nil for Command+C")
	}
	defer cfRelease(command)
	if got := cgEventGetFlags(command); got&kCGEventFlagMaskCommand == 0 || got&^uint64(kCGEventFlagMaskCommand) != 0 {
		t.Errorf("CGEventGetFlags(command) = %#x, want only Command (%#x)", got, uint64(kCGEventFlagMaskCommand))
	}
}

func TestModifierKeyCodesIncludeLeftAndRight(t *testing.T) {
	want := []uint16{
		keyCodeShift, keyCodeRightShift,
		keyCodeControl, keyCodeRightControl,
		keyCodeOption, keyCodeRightOption,
		keyCodeCommand, keyCodeRightCommand,
	}
	if len(modifierKeyCodes) != len(want) {
		t.Fatalf("len(modifierKeyCodes) = %d, want %d", len(modifierKeyCodes), len(want))
	}
	for i, key := range want {
		if modifierKeyCodes[i] != key {
			t.Errorf("modifierKeyCodes[%d] = %#x, want %#x", i, modifierKeyCodes[i], key)
		}
	}
}

func TestUntrustedSelectionSkipsAXRetries(t *testing.T) {
	device := Device{}
	if device.SelectionAccessGranted() {
		t.Skip("process is trusted for Accessibility")
	}
	start := time.Now()
	_, err := device.SelectedText(context.Background())
	if !errors.Is(err, domain.ErrSelectionUnavailable) {
		t.Fatalf("SelectedText error = %v, want ErrSelectionUnavailable", err)
	}
	if waited := time.Since(start); waited >= DefaultRetryGap {
		t.Errorf("untrusted SelectedText waited %v, want less than one retry gap (%v)", waited, DefaultRetryGap)
	}
}

func TestCoreFoundationStringRoundTrip(t *testing.T) {
	if !loadAX() {
		t.Skip("the Accessibility framework is not available")
	}
	value := newCFString("hello 世界")
	if value == 0 {
		t.Fatal("CFStringCreateWithCString answered nothing")
	}
	defer cfRelease(value)
	if got := cfString(value); got != "hello 世界" {
		t.Errorf("cfString = %q, want the string that was made", got)
	}
}

// 无权限或无选中时必须返回空而不是崩溃：属性可能不是字符串类型的 CFTypeRef。
func TestReadingTheSelectionAnswersNothingRatherThanPanicking(t *testing.T) {
	if !loadAX() {
		t.Skip("the Accessibility framework is not available")
	}
	_ = readSelectionAX()
}
