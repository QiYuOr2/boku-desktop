package antigravity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	contract "boku/internal/contract/antigravity"
	"boku/internal/domain"
)

const (
	// sessionSettings 以会话级临时配置禁掉付费 Google One AI credits（agy 文档保证 --settings 永不落盘）。
	sessionSettings = `{"useG1Credits":false}`

	cliTimeout      = 25 * time.Second
	maxStdoutBytes  = 128 * 1024
	maxStderrBytes  = 4 * 1024
	defaultCooldown = time.Duration(MinRefreshSeconds) * time.Second

	minFailureBackoff  = 1 * time.Minute
	authFailureBackoff = 5 * time.Minute
	maxFailureBackoff  = 15 * time.Minute
)

type cliOutput struct {
	Stdout   []byte
	Stderr   string
	ExitCode int
	TimedOut bool
}

type commandRunner func(ctx context.Context, executable string) (cliOutput, error)

// Options 配置 Antigravity Provider；零值即使用官方 agy CLI 与默认安全频控参数。
type Options struct {
	Now            func() time.Time
	Cooldown       time.Duration
	MinBackoff     time.Duration
	MaxBackoff     time.Duration
	AuthBackoff    time.Duration
	Runner         commandRunner
	DisableAutoUpd bool
}

// Provider 通过官方 `agy --output-format json --print /usage` 读取本机已登录账号的额度。
//
// 安全与频控保证：
//  1. 绝不读取、复制或改写 agy 的登录凭据文件；
//  2. 使用 --settings {"useG1Credits":false} 与 /usage（num_turns=0），不触发模型对话、不消耗 token/积分；
//  3. 成功结果自带 5 分钟冷却缓存，即使托盘浮窗反复打开强制刷新也不会高频拉起 agy；
//  4. 失败时按 1m → 2m → 4m → 8m → 15m 指数退避；遇到未登录或账号验证立即中止并长退避，绝不反复弹窗。
type Provider struct {
	now         func() time.Time
	cooldown    time.Duration
	minBackoff  time.Duration
	authBackoff time.Duration
	maxBackoff  time.Duration
	runner      commandRunner

	mu           sync.Mutex
	hasCached    bool
	cachedResult domain.FetchResult
	cachedAt     time.Time

	backoffDelay time.Duration
	backoffUntil time.Time
	backoffErr   error
}

func New() *Provider {
	return NewWithOptions(Options{})
}

func NewWithOptions(opts Options) *Provider {
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	cooldown := opts.Cooldown
	if cooldown == 0 {
		cooldown = defaultCooldown
	}
	minBackoff := opts.MinBackoff
	if minBackoff <= 0 {
		minBackoff = minFailureBackoff
	}
	authBackoff := opts.AuthBackoff
	if authBackoff <= 0 {
		authBackoff = authFailureBackoff
	}
	maxBackoff := opts.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = maxFailureBackoff
	}
	runner := opts.Runner
	if runner == nil {
		runner = runUsageCommand
	}
	return &Provider{
		now:         now,
		cooldown:    cooldown,
		minBackoff:  minBackoff,
		authBackoff: authBackoff,
		maxBackoff:  maxBackoff,
		runner:      runner,
	}
}

func (p *Provider) ID() string { return ProviderID }

func (p *Provider) Descriptor() domain.ProviderDescriptor {
	return domain.ProviderDescriptor{
		ID:                ProviderID,
		DisplayName:       "Antigravity",
		CredentialKeys:    []string{SessionCredential},
		SettingsSchema:    map[string]string{contract.ExecutableSetting: "string"},
		DocsURL:           contract.DocsURL,
		UsageURL:          contract.UsageURL,
		Endpoint:          contract.Endpoint,
		MinRefreshSeconds: MinRefreshSeconds,
	}
}

// ResetCooldown 清空冷却与失败退避（用户显式完成 `agy login` 后调用，使下次点击刷新立即生效）。
func (p *Provider) ResetCooldown() {
	p.mu.Lock()
	p.hasCached = false
	p.cachedAt = time.Time{}
	p.backoffDelay = 0
	p.backoffUntil = time.Time{}
	p.backoffErr = nil
	p.mu.Unlock()
}

// ResetFailureBackoff 仅清除失败退避而保留成功冷却：用于用户手动点「刷新全部」时
// 从网络瞬断或临时鉴权失败中立即恢复，同时维持成功结果的 5 分钟冷却保护。
func (p *Provider) ResetFailureBackoff() {
	p.mu.Lock()
	p.backoffDelay = 0
	p.backoffUntil = time.Time{}
	p.backoffErr = nil
	p.mu.Unlock()
}

func (p *Provider) Fetch(ctx context.Context, creds domain.Credentials) (domain.FetchResult, error) {
	executable := strings.TrimSpace(creds.Settings[contract.ExecutableSetting])
	if executable == "" {
		return domain.FetchResult{}, fmt.Errorf("%w: Antigravity CLI (agy) is not installed", domain.ErrCredentialMissing)
	}

	now := p.now()
	p.mu.Lock()
	if p.hasCached && p.cooldown > 0 && now.Sub(p.cachedAt) < p.cooldown {
		cached := p.cachedResult
		p.mu.Unlock()
		return cached, nil
	}
	if p.backoffErr != nil && now.Before(p.backoffUntil) {
		err := p.backoffErr
		p.mu.Unlock()
		return domain.FetchResult{}, err
	}
	p.mu.Unlock()

	out, runErr := p.runner(ctx, executable)
	if runErr != nil {
		if errors.Is(runErr, context.DeadlineExceeded) || errors.Is(runErr, context.Canceled) {
			err := fmt.Errorf("%w: agy /usage timed out", domain.ErrProviderTimeout)
			p.recordFailure(now, err, 0)
			return domain.FetchResult{}, err
		}
		err := fmt.Errorf("%w: could not run agy /usage: %v", domain.ErrProviderUnavailable, runErr)
		p.recordFailure(now, err, 0)
		return domain.FetchResult{}, err
	}
	if out.TimedOut {
		err := fmt.Errorf("%w: agy /usage timed out", domain.ErrProviderTimeout)
		p.recordFailure(now, err, 0)
		return domain.FetchResult{}, err
	}
	if isAuthenticationRequired(out.Stderr, out.Stdout) {
		err := fmt.Errorf("%w: Antigravity CLI is not signed in; run %s", domain.ErrCredentialMissing, contract.LoginCommand)
		p.recordFailure(now, err, p.authBackoff)
		return domain.FetchResult{}, err
	}
	if verifyErr := verificationErrorFromPayload(out.Stdout); verifyErr != nil {
		p.recordFailure(now, verifyErr, p.maxBackoff)
		return domain.FetchResult{}, verifyErr
	}
	if out.ExitCode != 0 {
		err := &domain.BadResponseError{
			ProviderID: ProviderID,
			Endpoint:   contract.Endpoint,
			Reason:     fmt.Sprintf("agy /usage exited with code %d", out.ExitCode),
			Snippet:    domain.Snippet(firstNonEmptyBytes(out.Stdout, []byte(out.Stderr))),
		}
		p.recordFailure(now, err, 0)
		return domain.FetchResult{}, err
	}
	if len(bytes.TrimSpace(out.Stdout)) == 0 {
		err := &domain.BadResponseError{
			ProviderID: ProviderID,
			Endpoint:   contract.Endpoint,
			Reason:     "agy /usage returned empty output",
		}
		p.recordFailure(now, err, 0)
		return domain.FetchResult{}, err
	}

	res := domain.FetchResult{
		ProviderID: ProviderID,
		Endpoint:   contract.Endpoint,
		FetchedAt:  p.now().UTC(),
		Payload:    append([]byte(nil), out.Stdout...),
		HTTPStatus: 200,
	}
	p.mu.Lock()
	p.hasCached = true
	p.cachedResult = res
	p.cachedAt = now
	p.backoffDelay = 0
	p.backoffUntil = time.Time{}
	p.backoffErr = nil
	p.mu.Unlock()
	return res, nil
}

func (p *Provider) recordFailure(now time.Time, err error, minDelay time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delay := p.backoffDelay * 2
	if delay < p.minBackoff {
		delay = p.minBackoff
	}
	if minDelay > delay {
		delay = minDelay
	}
	if delay > p.maxBackoff {
		delay = p.maxBackoff
	}
	p.backoffDelay = delay
	p.backoffUntil = now.Add(delay)
	p.backoffErr = err
}

func isAuthenticationRequired(stderr string, stdout []byte) bool {
	if strings.Contains(strings.ToLower(stderr), "authentication required") {
		return true
	}
	lowerOut := strings.ToLower(string(stdout))
	return strings.Contains(lowerOut, "authentication required") ||
		strings.Contains(lowerOut, "not logged in") ||
		strings.Contains(lowerOut, "sign in required")
}

func verificationErrorFromPayload(stdout []byte) error {
	var report struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(stdout, &report); err != nil {
		return nil
	}
	if strings.ToUpper(strings.TrimSpace(report.Status)) != "ERROR" {
		return nil
	}
	lower := strings.ToLower(report.Error)
	if strings.Contains(lower, "verify your account") {
		return fmt.Errorf("%w: Google 需要验证账号后才能继续读取额度，请先在终端运行 %s", domain.ErrProviderUnauthorized, contract.LoginCommand)
	}
	return nil
}

func firstNonEmptyBytes(a, b []byte) []byte {
	if len(bytes.TrimSpace(a)) > 0 {
		return a
	}
	return b
}

// runUsageCommand 在隔离空目录、关闭 stdin、禁用 Windows 自动更新弹窗与严格超时下执行官方命令：
// `agy --settings {"useG1Credits":false} --output-format json --print /usage`。
func runUsageCommand(ctx context.Context, executable string) (cliOutput, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, cliTimeout)
	defer cancel()

	isolatedDir, err := os.MkdirTemp("", "boku-agy-usage-")
	if err != nil {
		return cliOutput{}, err
	}
	defer os.RemoveAll(isolatedDir)

	args := []string{"--settings", sessionSettings, "--output-format", "json", "--print", "/usage"}
	cmd := exec.CommandContext(runCtx, executable, args...)
	cmd.Dir = isolatedDir
	cmd.Stdin = nil
	configureHiddenProcess(cmd)

	env := os.Environ()
	if runtime.GOOS == "windows" {
		// Windows 下 agy 自动更新器可能会独立弹出控制台窗口，后台查询必须禁用。
		env = append(env, "AGY_CLI_DISABLE_AUTO_UPDATE=true")
	}
	cmd.Env = env

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return cliOutput{}, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return cliOutput{}, err
	}
	if err := cmd.Start(); err != nil {
		return cliOutput{}, err
	}

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stdoutBuf, io.LimitReader(stdoutPipe, maxStdoutBytes+1))
		if stdoutBuf.Len() > maxStdoutBytes {
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		buf := make([]byte, 512)
		for {
			n, rerr := stderrPipe.Read(buf)
			if n > 0 && stderrBuf.Len() < maxStderrBytes {
				remain := maxStderrBytes - stderrBuf.Len()
				if n > remain {
					n = remain
				}
				stderrBuf.Write(buf[:n])
				// 检测到需要登录立即中止进程，绝不阻塞等待或触发意外浏览器 OAuth 弹窗。
				if strings.Contains(strings.ToLower(stderrBuf.String()), "authentication required") {
					cancel()
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}()

	wg.Wait()
	waitErr := cmd.Wait()

	if stdoutBuf.Len() > maxStdoutBytes {
		return cliOutput{Stdout: stdoutBuf.Bytes()[:maxStdoutBytes], Stderr: stderrBuf.String(), ExitCode: 1}, nil
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return cliOutput{Stdout: stdoutBuf.Bytes(), Stderr: stderrBuf.String(), TimedOut: true}, nil
	}

	exitCode := 0
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else if !isAuthenticationRequired(stderrBuf.String(), stdoutBuf.Bytes()) {
			return cliOutput{}, waitErr
		} else {
			exitCode = 1
		}
	}
	return cliOutput{
		Stdout:   stdoutBuf.Bytes(),
		Stderr:   stderrBuf.String(),
		ExitCode: exitCode,
	}, nil
}

var _ domain.Provider = (*Provider)(nil)
