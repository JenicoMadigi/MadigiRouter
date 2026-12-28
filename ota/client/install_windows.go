//go:build windows

package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// otaCreateNoWindow keeps console programs from flashing a black window.
const otaCreateNoWindow = 0x08000000

// commandFor maps the documented installationMethod to a Windows command.
func commandFor(plan InstallPlan) (string, []string, error) {
	switch plan.Method {
	case "exe":
		return plan.EntryFile, plan.Args, nil
	case "msi":
		return "msiexec.exe", append([]string{"/i", plan.EntryFile}, plan.Args...), nil
	case "powershell":
		args := append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", plan.EntryFile}, plan.Args...)
		return "powershell.exe", args, nil
	case "bat":
		return "cmd.exe", append([]string{"/d", "/c", plan.EntryFile}, plan.Args...), nil
	case "inf":
		return "pnputil.exe", append([]string{"/add-driver", plan.EntryFile, "/install"}, plan.Args...), nil
	case "manual":
		return "", nil, ErrManualInstall
	}
	return "", nil, &OpError{Code: "unsupported", Detail: fmt.Sprintf("installationMethod %q is not documented", plan.Method)}
}

// PlatformRun executes the install plan, writing the installer output to
// logPath. It returns the exit code; a nil error with a non-zero code means
// the installer ran and failed.
func PlatformRun(ctx context.Context, plan InstallPlan, logPath string) (int, error) {
	name, args, err := commandFor(plan)
	if err != nil {
		return -1, err
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return -1, &OpError{Code: "install_failed", Detail: err.Error()}
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return -1, &OpError{Code: "install_failed", Detail: err.Error()}
	}
	defer logFile.Close()
	fmt.Fprintf(logFile, "\n[%s] %s %q\n", time.Now().Format(time.RFC3339), name, args)
	cmd := exec.Command(name, args...)
	cmd.Dir = plan.Dir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: otaCreateNoWindow}
	if err := cmd.Start(); err != nil {
		return -1, &OpError{Code: "install_failed", Detail: err.Error()}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		<-done
		return -1, ctx.Err()
	case err := <-done:
		if err == nil {
			return 0, nil
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return -1, &OpError{Code: "install_failed", Detail: err.Error()}
	}
}
