//go:build !windows

package antigravity

import "os/exec"

func configureHiddenProcess(*exec.Cmd) {}
