package antigravity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	contract "boku/internal/contract/antigravity"
	"boku/internal/domain"
)

func createFakeAgyBinary(t *testing.T, dir string) string {
	t.Helper()
	name := "agy"
	if runtime.GOOS == "windows" {
		name = "agy.exe"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoginResolvesExplicitFileAndDirectoryPath(t *testing.T) {
	dir := t.TempDir()
	bin := createFakeAgyBinary(t, dir)

	resets := 0
	login := NewLogin(LoginOptions{OnLoginStarted: func() { resets++ }})

	// 1. 直接指定可执行文件路径。
	login.SetCLIPath(bin)
	if resets != 1 {
		t.Fatalf("resets = %d, want 1", resets)
	}
	got, ok := login.ResolvedCLIPath()
	if !ok || got != bin {
		t.Fatalf("ResolvedCLIPath(file) = %q, ok=%v, want %q", got, ok, bin)
	}
	creds, err := login.Credentials(context.Background())
	if err != nil || creds.Settings[contract.ExecutableSetting] != bin {
		t.Fatalf("Credentials = %+v, err=%v", creds, err)
	}

	// 2. 指定 bin 目录时自动补全查找 agy 可执行文件。
	login.SetCLIPath(dir)
	got, ok = login.ResolvedCLIPath()
	if !ok || got != bin {
		t.Fatalf("ResolvedCLIPath(dir) = %q, ok=%v, want %q", got, ok, bin)
	}

	// 3. 指定不存在的路径时返回 ErrCredentialMissing，且不回退到其他路径。
	login.SetCLIPath(filepath.Join(dir, "missing-agy.exe"))
	if _, ok := login.ResolvedCLIPath(); ok {
		t.Fatal("expected missing explicit path to report not found")
	}
	if _, err := login.Credentials(context.Background()); !errors.Is(err, domain.ErrCredentialMissing) {
		t.Fatalf("Credentials(missing) err = %v, want ErrCredentialMissing", err)
	}
}

func TestNpmPrefixFromRC(t *testing.T) {
	home := t.TempDir()
	prefix := filepath.Join(home, "custom-npm")
	if err := os.WriteFile(filepath.Join(home, ".npmrc"), []byte("# comment\nprefix = \""+prefix+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := npmPrefixFromRC(home); got != prefix {
		t.Fatalf("npmPrefixFromRC = %q, want %q", got, prefix)
	}
}
