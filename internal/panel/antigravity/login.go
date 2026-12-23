// 本文件定位本机官方 Antigravity CLI（agy）并在用户主动点击登录时打开终端运行 `agy login`。
// Boku 绝不读取、解析或写入 agy 的任何凭据文件。
package antigravity

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	contract "boku/internal/contract/antigravity"
	"boku/internal/domain"
)

const LoginCommand = contract.LoginCommand

// LoginOptions 配置 Login。
type LoginOptions struct {
	// OnLoginStarted 在用户手动启动 `agy login` 或变更/重扫路径时调用，用于清除 Provider 退避状态。
	OnLoginStarted func()
}

type Login struct {
	onLoginStarted func()

	mu         sync.RWMutex
	customPath string
}

func NewLogin(opts LoginOptions) *Login {
	return &Login{onLoginStarted: opts.OnLoginStarted}
}

func (l *Login) ProviderID() string { return ProviderID }

// CLIPath 返回用户手动配置的自定义 agy 路径（空串表示自动扫描）。
func (l *Login) CLIPath() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.customPath
}

// SetCLIPath 更新自定义 agy 路径并重置 Provider 冷却/退避，以便立即重新检测。
func (l *Login) SetCLIPath(path string) {
	cleaned := strings.Trim(strings.TrimSpace(path), `"'`)
	l.mu.Lock()
	l.customPath = cleaned
	l.mu.Unlock()
	if l.onLoginStarted != nil {
		l.onLoginStarted()
	}
}

// ResolvedCLIPath 解析当前生效的 agy 可执行文件绝对路径（优先自定义路径，否则自动扫描）。
func (l *Login) ResolvedCLIPath() (string, bool) {
	custom := l.CLIPath()
	if custom != "" {
		if path, ok := resolveExplicitPath(custom); ok {
			return path, true
		}
		return "", false
	}
	command, err := lookupCommand("agy")
	if err != nil || strings.TrimSpace(command) == "" {
		return "", false
	}
	return command, true
}

// ResetCLICooldown 通知 Provider 清除退避（供设置页「重新扫描」使用）。
func (l *Login) ResetCLICooldown() {
	if l.onLoginStarted != nil {
		l.onLoginStarted()
	}
}

// Credentials 仅检查本机是否可定位官方 agy 可执行文件；不读取任何凭据文件。
func (l *Login) Credentials(_ context.Context) (domain.Credentials, error) {
	custom := l.CLIPath()
	command, ok := l.ResolvedCLIPath()
	if !ok {
		if custom != "" {
			return domain.Credentials{}, fmt.Errorf("%w: configured Antigravity CLI path is unavailable (%s)", domain.ErrCredentialMissing, custom)
		}
		return domain.Credentials{}, fmt.Errorf("%w: Antigravity CLI (agy) is not installed; install agy and run %s", domain.ErrCredentialMissing, LoginCommand)
	}
	return domain.Credentials{
		ProviderID: ProviderID,
		Secrets:    map[string]string{SessionCredential: "local-cli"},
		Settings:   map[string]string{contract.ExecutableSetting: command},
	}, nil
}

// StartLogin 在终端窗口里启动官方 `agy login` 流程。
func (l *Login) StartLogin() error {
	command, ok := l.ResolvedCLIPath()
	if !ok {
		return fmt.Errorf("%w: %s is not installed", domain.ErrLoginCommandMissing, LoginCommand)
	}
	if err := startLogin(command); err != nil {
		return err
	}
	if l.onLoginStarted != nil {
		l.onLoginStarted()
	}
	return nil
}

func resolveExplicitPath(raw string) (string, bool) {
	p := strings.Trim(strings.TrimSpace(raw), `"'`)
	if p == "" {
		return "", false
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			p = filepath.Join(home, p[2:])
		}
	}
	info, err := os.Stat(p)
	if err != nil {
		return "", false
	}
	// 如果用户填的是目录（例如 C:\Users\...\Local\agy\bin），自动在目录下查找 agy 可执行文件。
	if info.IsDir() {
		if found, ok := findInDir(p, "agy"); ok {
			return found, true
		}
		return "", false
	}
	if !isRunnableFile(p, info) {
		return "", false
	}
	return p, true
}

// npmPrefixFromRC 从用户 ~/.npmrc 读取全局安装前缀（prefix=...），覆盖自定义 npm 全局路径。
func npmPrefixFromRC(home string) string {
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".npmrc"))
	if err != nil || len(data) > 64*1024 {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(k) != "prefix" {
			continue
		}
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		if strings.HasPrefix(val, "~/") || strings.HasPrefix(val, `~\`) {
			val = filepath.Join(home, val[2:])
		}
		if filepath.IsAbs(val) {
			return val
		}
	}
	return ""
}

var lookupCommand = findCommand

var (
	_ domain.CredentialSource = (*Login)(nil)
	_ domain.LoginStarter     = (*Login)(nil)
)
