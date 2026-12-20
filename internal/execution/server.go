package execution

// ariadne-kadmou[quint-apalache-server|implements|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// ServerReadiness is how long the Apalache server a Quint command reaches may
// take to accept a connection.
const ServerReadiness = 120 * time.Second

// ServerLog is the file in the run's temporary directory the server writes to.
const ServerLog = "apalache-server.log"

// freePort is a loopback port no process listens on at the time of asking.
func freePort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("finding a free loopback port for the Apalache server: %w", err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	if err := l.Close(); err != nil {
		return "", err
	}
	return port, nil
}

// startServer starts the server in a process group of its own in dir, its
// output in dir, and returns once it accepts a connection; stop kills the
// group and reaps the server.
func startServer(s Server, dir string, env []string) (stop func(), err error) {
	logPath := filepath.Join(dir, ServerLog)
	log, err := os.Create(logPath)
	if err != nil {
		return nil, fmt.Errorf("creating the Apalache server's log: %w", err)
	}
	defer func() { _ = log.Close() }()
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		return nil, err
	}
	defer func() { _ = devNull.Close() }()
	proc, err := os.StartProcess(s.Path, append([]string{s.Path}, s.Args...), &os.ProcAttr{
		Dir:   dir,
		Env:   env,
		Files: []*os.File{devNull, log, log},
		Sys:   &syscall.SysProcAttr{Setpgid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("starting the Apalache server %s: %w", s.Path, err)
	}
	pid := proc.Pid
	_ = proc.Release()
	stop = func() {
		// ESRCH or ECHILD: the server has already ended and been reaped.
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		var ws syscall.WaitStatus
		for {
			_, err := syscall.Wait4(pid, &ws, 0, nil)
			if !errors.Is(err, syscall.EINTR) {
				return
			}
		}
	}
	deadline := time.Now().Add(ServerReadiness)
	for {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", s.Port), time.Second)
		if err == nil {
			_ = conn.Close()
			return stop, nil
		}
		var ws syscall.WaitStatus
		if p, _ := syscall.Wait4(pid, &ws, syscall.WNOHANG, nil); p == pid {
			return nil, fmt.Errorf("the Apalache server Quint reaches ended with exit status %d before it accepted a connection; it wrote: %s", ws.ExitStatus(), tail(logPath))
		}
		if time.Now().After(deadline) {
			stop()
			return nil, fmt.Errorf("the Apalache server Quint reaches accepted no connection on port %s within %s; it wrote: %s", s.Port, ServerReadiness, tail(logPath))
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// tail is the end of the server's log, which is removed with the run's
// temporary directory.
func tail(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return err.Error()
	}
	const most = 2000
	if len(data) > most {
		data = data[len(data)-most:]
	}
	return strconv.Quote(string(data))
}
