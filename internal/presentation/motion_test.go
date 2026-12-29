package presentation

import (
	"testing"
	"time"
)

func TestDirectionalPageTransition(t *testing.T) {
	vDown := DirectionalPageTransition(1, true)
	if vDown.Enter == nil || vDown.Exit == nil {
		t.Fatal("vertical forward transition missing enter/exit motion")
	}
	if vDown.Enter.Y <= 0 || vDown.Exit.Y >= 0 {
		t.Errorf("vertical forward enter.Y=%v exit.Y=%v, want enter>0 exit<0", vDown.Enter.Y, vDown.Exit.Y)
	}

	vUp := DirectionalPageTransition(-1, true)
	if vUp.Enter.Y >= 0 || vUp.Exit.Y <= 0 {
		t.Errorf("vertical backward enter.Y=%v exit.Y=%v, want enter<0 exit>0", vUp.Enter.Y, vUp.Exit.Y)
	}

	hRight := DirectionalPageTransition(1, false)
	if hRight.Enter.X <= 0 || hRight.Exit.X >= 0 {
		t.Errorf("horizontal forward enter.X=%v exit.X=%v, want enter>0 exit<0", hRight.Enter.X, hRight.Exit.X)
	}

	hLeft := DirectionalPageTransition(-1, false)
	if hLeft.Enter.X >= 0 || hLeft.Exit.X <= 0 {
		t.Errorf("horizontal backward enter.X=%v exit.X=%v, want enter<0 exit>0", hLeft.Enter.X, hLeft.Exit.X)
	}
}

func TestStaggerTransitionsClampDelay(t *testing.T) {
	if got := StaggerCardTransition(-3).Animation.Delay; got != 0 {
		t.Errorf("negative card stagger delay = %v, want 0", got)
	}
	wantCardMax := time.Duration(maxStaggerCards) * staggerCardStep
	if got := StaggerCardTransition(99).Animation.Delay; got != wantCardMax {
		t.Errorf("clamped card stagger delay = %v, want %v", got, wantCardMax)
	}

	if got := StaggerListRowTransition(-1).Animation.Delay; got != 0 {
		t.Errorf("negative row stagger delay = %v, want 0", got)
	}
	wantRowMax := time.Duration(maxStaggerRows) * staggerRowStep
	if got := StaggerListRowTransition(50).Animation.Delay; got != wantRowMax {
		t.Errorf("clamped row stagger delay = %v, want %v", got, wantRowMax)
	}
	if !StaggerListRowTransition(0).Exit.Collapse {
		t.Error("list row exit should collapse smoothly")
	}
}

func TestRevealTransitionCollapsesOnEnterAndExit(t *testing.T) {
	tr := RevealTransition()
	if tr.Enter == nil || !tr.Enter.Collapse || tr.Exit == nil || !tr.Exit.Collapse {
		t.Fatalf("reveal transition should collapse on both enter and exit: %+v", tr)
	}
}
