package execution

// ariadne-kadmou[tool-supervision|implements|kadmos://oikos/requirements/2026/10/REQ-00032-pass-tool-outcomes-through-under-documented-defaults.md]

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// ForwardedSignals reach the tool's process group (D-027).
var ForwardedSignals = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

// supervise starts the tool in a process group of its own, forwards every
// signal from r.Signals to that group, and reaps every child that ends until
// the tool has ended. It returns the tool's exit status, or 128 plus the
// signal number when a signal ended it.
func (r *Runner) supervise(inv Invocation, env []string) (int, error) {
	proc, err := os.StartProcess(inv.Path, append([]string{inv.Path}, inv.Args...), &os.ProcAttr{
		Dir:   r.WorkDir,
		Env:   env,
		Files: []*os.File{r.Stdin, r.Stdout, r.Stderr},
		Sys:   &syscall.SysProcAttr{Setpgid: true},
	})
	if err != nil {
		return 0, fmt.Errorf("starting %s %s: %w", inv.Verifier, inv.Path, err)
	}
	pid := proc.Pid
	// The tool is reaped below by pid, so the handle is never waited on.
	_ = proc.Release()

	done := make(chan struct{})
	forwarding := make(chan struct{})
	go func() {
		defer close(forwarding)
		forward(r.Signals, pid, done)
	}()
	status, err := reapUntil(pid)
	close(done)
	<-forwarding
	if err != nil {
		return 0, fmt.Errorf("waiting for %s %s (pid %d): %w", inv.Verifier, inv.Path, pid, err)
	}
	return containerExitStatus(status), nil
}

func forward(signals <-chan os.Signal, pgid int, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case s := <-signals:
			if sig, ok := s.(syscall.Signal); ok {
				// ESRCH: the group has already ended.
				_ = syscall.Kill(-pgid, sig)
			}
		}
	}
}

// reapUntil waits for any child, so that orphans re-parented to PID 1 are
// reaped too, until the tool itself has ended.
func reapUntil(tool int) (syscall.WaitStatus, error) {
	for {
		var ws syscall.WaitStatus
		pid, err := syscall.Wait4(-1, &ws, 0, nil)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if pid == tool {
			return ws, nil
		}
	}
}

func containerExitStatus(ws syscall.WaitStatus) int {
	if ws.Signaled() {
		return 128 + int(ws.Signal())
	}
	return ws.ExitStatus()
}
