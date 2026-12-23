//go:build darwin

package antigravity

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"boku/internal/domain"
)

func findCommand(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	for _, flag := range []string{"-lc", "-lic"} {
		if path := commandInLoginShell(name, flag); path != "" {
			return path, nil
		}
	}
	for _, dir := range commonCommandDirs() {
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

func commandInLoginShell(name, flag string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/zsh", flag, "command -v "+shellQuote(name)).Output()
	if err != nil {
		return ""
	}
	found := ""
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if filepath.IsAbs(line) {
			if info, err := os.Stat(line); err == nil && isRunnableFile(line, info) {
				found = line
			}
		}
	}
	return found
}

func commonCommandDirs() []string {
	var dirs []string
	home, _ := os.UserHomeDir()
	if prefix := npmPrefixFromRC(home); prefix != "" {
		dirs = append(dirs, filepath.Join(prefix, "bin"))
	}
	if home != "" {
		// 官方 macOS Antigravity CLI 安装路径（~/.agy/bin/agy）。
		dirs = append(dirs,
			filepath.Join(home, ".agy", "bin"),
			filepath.Join(home, ".npm-global", "bin"),
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".volta", "bin"),
		)
	}
	dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	if home != "" {
		dirs = append(dirs, nvmBinDirs(home)...)
		dirs = append(dirs,
			filepath.Join(home, "Library", "pnpm"),
			filepath.Join(home, ".local", "share", "pnpm"),
			filepath.Join(home, ".bun", "bin"),
			filepath.Join(home, ".antigravity", "bin"),
		)
	}
	return dirs
}

func nvmBinDirs(home string) []string {
	nvmDir := os.Getenv("NVM_DIR")
	if nvmDir == "" {
		nvmDir = filepath.Join(home, ".nvm")
	}
	entries, err := os.ReadDir(filepath.Join(nvmDir, "versions", "node"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	if len(names) > 16 {
		names = names[:16]
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, filepath.Join(nvmDir, "versions", "node", name, "bin"))
	}
	return out
}

func startLogin(command string) error {
	script, err := writeLoginScript(command)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrLoginUnsupported, err)
	}
	out, err := exec.Command("/usr/bin/open", "-a", "Terminal", script).CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(out))
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("%w: %s", domain.ErrLoginUnsupported, message)
	}
	return nil
}

func writeLoginScript(command string) (string, error) {
	dir, err := os.MkdirTemp("", "boku-agy-login-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "agy-login.command")
	body := "#!/bin/zsh\nexec " + shellQuote(command) + " login\n"
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
