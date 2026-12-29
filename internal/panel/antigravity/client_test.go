package antigravity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	contract "boku/internal/contract/antigravity"
	"boku/internal/domain"
)

func testCreds() domain.Credentials {
	return domain.Credentials{
		ProviderID: ProviderID,
		Secrets:    map[string]string{SessionCredential: "local-cli"},
		Settings:   map[string]string{contract.ExecutableSetting: "/usr/local/bin/agy"},
	}
}

func readTestFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "providers", "antigravity", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestProviderEnforcesSuccessCooldown(t *testing.T) {
	now := time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC)
	calls := 0
	okPayload := readTestFixture(t, "usage_ok.json")

	p := NewWithOptions(Options{
		Now:      func() time.Time { return now },
		Cooldown: 5 * time.Minute,
		Runner: func(context.Context, string) (cliOutput, error) {
			calls++
			return cliOutput{Stdout: okPayload, ExitCode: 0}, nil
		},
	})

	if _, err := p.Fetch(context.Background(), testCreds()); err != nil {
		t.Fatalf("first Fetch = %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}

	// 冷却期内即使被反复调用，也不能再次拉起 agy 子进程。
	now = now.Add(2 * time.Minute)
	if _, err := p.Fetch(context.Background(), testCreds()); err != nil {
		t.Fatalf("cached Fetch = %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls within cooldown = %d, want 1", calls)
	}

	// 超过 5 分钟冷却期后才允许再次执行。
	now = now.Add(4 * time.Minute)
	if _, err := p.Fetch(context.Background(), testCreds()); err != nil {
		t.Fatalf("post-cooldown Fetch = %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls after cooldown = %d, want 2", calls)
	}
}

func TestProviderAppliesExponentialFailureBackoffAndAuthGuard(t *testing.T) {
	now := time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC)
	calls := 0
	mode := "timeout"

	p := NewWithOptions(Options{
		Now:         func() time.Time { return now },
		Cooldown:    5 * time.Minute,
		MinBackoff:  1 * time.Minute,
		AuthBackoff: 5 * time.Minute,
		MaxBackoff:  15 * time.Minute,
		Runner: func(context.Context, string) (cliOutput, error) {
			calls++
			switch mode {
			case "timeout":
				return cliOutput{TimedOut: true}, nil
			case "auth":
				return cliOutput{Stderr: "Authentication required. Please run agy login.", ExitCode: 1}, nil
			case "verify":
				return cliOutput{Stdout: readTestFixture(t, "usage_error_verify.json"), ExitCode: 1}, nil
			default:
				return cliOutput{Stdout: readTestFixture(t, "usage_ok.json"), ExitCode: 0}, nil
			}
		},
	})

	// 1. 首次超时 -> 退避 1 分钟。
	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrProviderTimeout) {
		t.Fatalf("err = %v, want ErrProviderTimeout", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	now = now.Add(30 * time.Second)
	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrProviderTimeout) {
		t.Fatalf("backoff err = %v, want cached ErrProviderTimeout", err)
	}
	if calls != 1 {
		t.Fatalf("backoff did not suppress retry: calls = %d", calls)
	}

	// 2. 满 1 分钟后再次失败 -> 退避翻倍至 2 分钟。
	now = now.Add(31 * time.Second)
	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrProviderTimeout) {
		t.Fatalf("second failure err = %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	now = now.Add(90 * time.Second)
	_, _ = p.Fetch(context.Background(), testCreds())
	if calls != 2 {
		t.Fatalf("expected 2m backoff, got calls = %d", calls)
	}

	// 3. Authentication required -> 返回 ErrCredentialMissing 并进入 5 分钟退避。
	mode = "auth"
	now = now.Add(60 * time.Second)
	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrCredentialMissing) {
		t.Fatalf("auth err = %v, want ErrCredentialMissing", err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
	now = now.Add(3 * time.Minute)
	_, _ = p.Fetch(context.Background(), testCreds())
	if calls != 3 {
		t.Fatalf("auth backoff did not suppress retry: calls = %d", calls)
	}

	// 4. ResetCooldown 清除退避（例如用户刚点了登录）。
	p.ResetCooldown()
	mode = "verify"
	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrProviderUnauthorized) {
		t.Fatalf("verify err = %v, want ErrProviderUnauthorized", err)
	}
	if calls != 4 {
		t.Fatalf("calls = %d, want 4", calls)
	}
	// 账号验证错误强制 15 分钟长退避。
	now = now.Add(10 * time.Minute)
	_, _ = p.Fetch(context.Background(), testCreds())
	if calls != 4 {
		t.Fatalf("verify 15m backoff failed: calls = %d", calls)
	}
}

func TestProviderResetFailureBackoffPreservesSuccessCooldown(t *testing.T) {
	now := time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC)
	calls := 0
	fail := true
	okPayload := readTestFixture(t, "usage_ok.json")

	p := NewWithOptions(Options{
		Now:         func() time.Time { return now },
		Cooldown:    5 * time.Minute,
		AuthBackoff: 5 * time.Minute,
		Runner: func(context.Context, string) (cliOutput, error) {
			calls++
			if fail {
				return cliOutput{Stderr: "Authentication required", ExitCode: 1}, nil
			}
			return cliOutput{Stdout: okPayload, ExitCode: 0}, nil
		},
	})

	if _, err := p.Fetch(context.Background(), testCreds()); !errors.Is(err, domain.ErrCredentialMissing) {
		t.Fatalf("initial err = %v, want ErrCredentialMissing", err)
	}
	fail = false
	// 退避期内手动重置失败退避后应立即重试成功。
	p.ResetFailureBackoff()
	if _, err := p.Fetch(context.Background(), testCreds()); err != nil {
		t.Fatalf("after ResetFailureBackoff Fetch = %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}

	// 成功冷却期内的 ResetFailureBackoff 不得清空成功缓存。
	now = now.Add(1 * time.Minute)
	p.ResetFailureBackoff()
	if _, err := p.Fetch(context.Background(), testCreds()); err != nil {
		t.Fatalf("cached Fetch = %v", err)
	}
	if calls != 2 {
		t.Fatalf("ResetFailureBackoff should preserve success cooldown: calls = %d", calls)
	}
}
