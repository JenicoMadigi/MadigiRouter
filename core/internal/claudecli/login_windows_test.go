//go:build windows

package claudecli

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/astrlink/core/contract"
	"golang.org/x/sys/windows"
)

// TestTreeHelperProcess stands in for the real claude.exe behind an npm .cmd
// shim: it stays alive in the account's config directory until it is killed.
func TestTreeHelperProcess(t *testing.T) {
	if os.Getenv("MAR_CLAUDE_TREE_HELPER") != "1" {
		return
	}
	if cwd, err := os.Getwd(); err == nil {
		_ = os.WriteFile(filepath.Join(cwd, "helper.pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	time.Sleep(2 * time.Minute)
}

func killTestProcess(pid int) {
	handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return
	}
	_ = windows.TerminateProcess(handle, 1)
	windows.CloseHandle(handle)
}

// TestCancelledLoginKillsNpmShimChildHoldingConfigDir reproduces a cancelled
// Claude Code sign-in whose CLI was an npm .cmd shim: the shim's child is the
// real CLI and keeps the account's config directory as its working directory,
// so deleting the account fails while that child lives.
func TestCancelledLoginKillsNpmShimChildHoldingConfigDir(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	shim := filepath.Join(binDir, "claude.cmd")
	script := strings.Join([]string{
		"@echo off",
		`if "%1"=="--version" (`,
		`  echo 2.2.0`,
		`  exit /b 0`,
		`)`,
		`if "%1"=="auth" if "%2"=="login" (`,
		`  echo https://claude.com/cai/oauth/authorize?code=true^&client_id=fake^&state=fake`,
		`  set "MAR_CLAUDE_TREE_HELPER=1"`,
		`  "` + self + `" -test.run=TestTreeHelperProcess`,
		`  exit /b 0`,
		`)`,
		`exit /b 1`,
	}, "\r\n") + "\r\n"
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	accounts := Accounts{
		Locator: &Locator{Configured: shim},
		Layout:  Layout{Root: filepath.Join(root, "accounts"), WorkDir: filepath.Join(root, "work")},
	}
	completed := false
	logins := NewLogins(accounts, func(context.Context, contract.ServiceID, contract.AuthorizationSessionID, Status) error {
		completed = true
		return nil
	}, nil)
	session, err := logins.Begin(context.Background(), testAccountID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Status != contract.AuthorizationSessionStatusPending {
		t.Fatalf("session = %+v", session)
	}
	configDir, err := accounts.Layout.ConfigDir(testAccountID)
	if err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(configDir, "helper.pid")
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(pidFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_, _ = logins.Cancel(testAccountID)
			t.Fatal("the CLI shim's child did not start")
		}
		time.Sleep(50 * time.Millisecond)
	}
	raw, _ := os.ReadFile(pidFile)
	if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil {
		t.Cleanup(func() { killTestProcess(pid) })
	}
	if _, err := logins.Cancel(testAccountID); err != nil {
		t.Fatal(err)
	}
	<-logins.Done(testAccountID)
	final, ok := logins.Get(testAccountID)
	if !ok || final.Status != contract.AuthorizationSessionStatusCancelled || final.Error == nil || final.Error.Code != ErrCodeLoginCanceled {
		t.Fatalf("after cancel session = %+v", final)
	}
	if completed {
		t.Fatal("a cancelled login completed")
	}
	deadline = time.Now().Add(5 * time.Second)
	for {
		if err := os.RemoveAll(configDir); err == nil {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("config dir is still held by the cancelled CLI: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
