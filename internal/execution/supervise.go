package execution

// ariadne-kadmou[tool-supervision|implements|kadmos://oikos/requirements/2026/10/REQ-00032-pass-tool-outcomes-through-under-documented-defaults.md]

import (
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"syscall"
	"time"
)

// ForwardedSignals reach the tool's process group (D-027).
var ForwardedSignals = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

// supervise starts the tool in a process group of its own, forwards every
// signal from r.Signals to that group, kills the group at r.Deadline, and
// reaps every child that ends until the tool has ended.
func (r *Runner) supervise(inv Invocation, env []string) (Ended, error) {
	dir := r.ToolDir
	if dir == "" {
		dir = r.WorkDir
	}
	proc, err := os.StartProcess(inv.Path, append([]string{inv.Path}, inv.Args...), &os.ProcAttr{
		Dir:   dir,
		Env:   env,
		Files: []*os.File{r.Stdin, r.Stdout, r.Stderr},
		Sys:   &syscall.SysProcAttr{Setpgid: true},
	})
	if err != nil {
		return Ended{}, fmt.Errorf("starting %s %s: %w", inv.Verifier, inv.Path, err)
	}
	pid := proc.Pid
	// The tool is reaped below by pid, so the handle is never waited on.
	_ = proc.Release()

	var deadlineReached atomic.Bool
	stopDeadline := func() bool { return false }
	if r.Deadline > 0 {
		timer := time.AfterFunc(r.Deadline, func() {
			deadlineReached.Store(true)
			// ESRCH: the group has already ended.
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		})
		stopDeadline = timer.Stop
	}
	done := make(chan struct{})
	forwarding := make(chan struct{})
	go func() {
		defer close(forwarding)
		forward(r.Signals, pid, done)
	}()
	status, err := reapUntil(pid)
	stopDeadline()
	close(done)
	<-forwarding
	if err != nil {
		return Ended{}, fmt.Errorf("waiting for %s %s (pid %d): %w", inv.Verifier, inv.Path, pid, err)
	}
	ended := Ended{DeadlineReached: deadlineReached.Load()}
	if status.Signaled() {
		ended.Signal = status.Signal()
	} else {
		ended.Code = status.ExitStatus()
	}
	return ended, nil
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
