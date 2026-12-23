//go:build windows

package antigravity

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"boku/internal/domain"
)

var windowsExtensions = []string{".exe", ".cmd", ".bat"}

func findCommand(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	for _, dir := range windowsCandidateDirs() {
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
	for _, ext := range windowsExtensions {
		candidate := filepath.Join(dir, name+ext)
		if info, err := os.Stat(candidate); err == nil && isRunnableFile(candidate, info) {
			return candidate, true
		}
	}
	return "", false
}

func isRunnableFile(path string, info os.FileInfo) bool {
	if info == nil || info.IsDir() {
		return false
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, allowed := range windowsExtensions {
		if ext == allowed {
			return true
		}
	}
	return false
}

func windowsCandidateDirs() []string {
	var dirs []string
	home, _ := os.UserHomeDir()
	if prefix := npmPrefixFromRC(home); prefix != "" {
		dirs = append(dirs, prefix)
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		// 官方 Windows Antigravity CLI 安装路径（%LOCALAPPDATA%\agy\bin\agy.exe）。
		dirs = append(dirs,
			filepath.Join(localAppData, "agy", "bin"),
			filepath.Join(localAppData, "Volta", "bin"),
			filepath.Join(localAppData, "pnpm"),
			filepath.Join(localAppData, "Programs", "antigravity", "bin"),
			filepath.Join(localAppData, "Programs", "antigravity"),
			filepath.Join(localAppData, "Programs", "Antigravity"),
			filepath.Join(localAppData, "Programs", "antigravity-cli"),
			filepath.Join(localAppData, "antigravity", "bin"),
		)
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		dirs = append(dirs, filepath.Join(appData, "npm"))
	}
	if home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".agy", "bin"),
			filepath.Join(home, "scoop", "shims"),
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".bun", "bin"),
			filepath.Join(home, ".antigravity", "bin"),
		)
	}
	return dirs
}

func startLogin(command string) error {
	if err := exec.Command("cmd", "/c", "start", "", "cmd", "/k", command, "login").Start(); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrLoginUnsupported, err)
	}
	return nil
}
