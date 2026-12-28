//go:build !windows

package claudecli

import (
	"os"
	"os/exec"
	"syscall"
)

// configureProcessTree makes the command lead its own process group, so its
// children stay in a group this package can kill as a whole.
func configureProcessTree(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// containProcessTree returns what kills the process and everything it started.
func containProcessTree(process *os.Process) (func(), error) {
	pid := process.Pid
	return func() { _ = syscall.Kill(-pid, syscall.SIGKILL) }, nil
}
