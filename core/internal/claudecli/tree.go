package claudecli

import (
	"context"
	"os/exec"
	"sync"
)

// StartProcessTree starts cmd in a process group of its own (a job object on
// Windows) and returns stop, which kills cmd and every process it started.
// Claude Code is often an npm .cmd shim: the started process is only the
// wrapper, and killing the wrapper alone leaves the real CLI running, holding
// the account's config directory it was started in. stop is safe to call more
// than once; call it after Wait to release the job.
func StartProcessTree(cmd *exec.Cmd) (stop func(), err error) {
	configureProcessTree(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	kill, err := containProcessTree(cmd.Process)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			kill()
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
		})
	}, nil
}

// runCommandTree runs cmd in its own process tree and kills the tree when ctx
// ends or the command returns.
func runCommandTree(ctx context.Context, cmd *exec.Cmd) error {
	stop, err := StartProcessTree(cmd)
	if err != nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			stop()
		case <-done:
		}
	}()
	waitErr := cmd.Wait()
	close(done)
	stop()
	return waitErr
}
