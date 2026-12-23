//go:build !windows && !darwin

package antigravity

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"boku/internal/domain"
)

func findCommand(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	home, _ := os.UserHomeDir()
	var dirs []string
	if prefix := npmPrefixFromRC(home); prefix != "" {
		dirs = append(dirs, filepath.Join(prefix, "bin"))
	}
	if home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".agy", "bin"),
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".volta", "bin"),
			filepath.Join(home, ".bun", "bin"),
			filepath.Join(home, ".npm-global", "bin"),
			filepath.Join(home, ".local", "share", "pnpm"),
		)
	}
	dirs = append(dirs, "/usr/local/bin")
	for _, dir := range dirs {
		if found, ok := findInDir(dir, name); ok {
			return found, nil
		}
	}
	return "", exec.ErrNotFound
}

func findInDir(dir, name string) (string, bool) {
	if strings.TrimSpace(dir) == "" {
		return "", false
	}
	candidate := filepath.Join(dir, name)
	if info, err := os.Stat(candidate); err == nil && isRunnableFile(candidate, info) {
		return candidate, true
	}
	return "", false
}

func isRunnableFile(_ string, info os.FileInfo) bool {
	return info != nil && !info.IsDir() && info.Mode()&0o111 != 0
}

func startLogin(command string) error {
	candidates := [][]string{
		{"x-terminal-emulator", "-e", command, "login"},
		{"gnome-terminal", "--", command, "login"},
		{"konsole", "-e", command, "login"},
		{"xterm", "-e", command, "login"},
	}
	for _, candidate := range candidates {
		path, err := exec.LookPath(candidate[0])
		if err != nil {
			continue
		}
		if err := exec.Command(path, candidate[1:]...).Start(); err != nil {
			return fmt.Errorf("%w: %v", domain.ErrLoginUnsupported, err)
		}
		return nil
	}
	return fmt.Errorf("%w: run %s in a terminal", domain.ErrLoginUnsupported, LoginCommand)
}
