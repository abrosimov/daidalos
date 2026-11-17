package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

// callTimeout bounds one docker command; the template's full judged run takes
// about 70 s under emulation.
const callTimeout = 30 * time.Minute

// mountDir is where every container of the suite sees its model directory.
const mountDir = "/model"

// ran is one finished docker command.
type ran struct {
	stdout  string
	stderr  string
	exit    int
	elapsed time.Duration
}

func (r ran) output() string {
	return r.stdout + r.stderr
}

// docker runs the image under test, always without network.
type docker struct {
	image    string
	platform string
}

// mount is how a container sees the model directory: a host directory bound
// at /model, or a named volume mounted there without Docker's copy-up, which
// would reset the volume's root to root's ownership.
type mount struct {
	hostDir string
	volume  string
}

func (m mount) options() []string {
	if m.volume != "" {
		return []string{"--mount", "type=volume,source=" + m.volume + ",target=" + mountDir + ",volume-nocopy=true"}
	}
	return []string{"--volume", m.hostDir + ":" + mountDir}
}

// entrypoint runs the image's entrypoint with args in the mounted model
// directory; options go before the image name.
func (d docker) entrypoint(ctx context.Context, m mount, options []string, args ...string) (ran, error) {
	run := slices.Concat([]string{"run", "--rm", "--platform", d.platform, "--network", "none"},
		m.options(), []string{"--workdir", mountDir}, options, []string{d.image}, args)
	return command(ctx, "docker", run...)
}

// helper runs one command of the image's base system as root on the mounted
// model directory, bypassing the entrypoint.
func (d docker) helper(ctx context.Context, m mount, program string, args ...string) (ran, error) {
	run := slices.Concat([]string{"run", "--rm", "--platform", d.platform, "--network", "none"},
		m.options(), []string{"--entrypoint", program, d.image}, args)
	r, err := command(ctx, "docker", run...)
	if err != nil {
		return r, err
	}
	if r.exit != 0 {
		return r, fmt.Errorf("%s in a helper container exited %d: %s", program, r.exit, r.output())
	}
	return r, nil
}

func (d docker) imageID(ctx context.Context) (string, error) {
	r, err := command(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", d.image)
	if err != nil {
		return "", err
	}
	if r.exit != 0 {
		return "", fmt.Errorf("inspecting the image %s: %s", d.image, r.output())
	}
	return strings.TrimSpace(r.stdout), nil
}

// command runs a program to its end and reports its exit status; an error
// means it could not be started or did not end within callTimeout. A
// cancelled docker run is sent SIGTERM, which it passes on to the container.
func command(ctx context.Context, program string, args ...string) (ran, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = time.Minute
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	started := time.Now()
	err := cmd.Run()
	r := ran{stdout: stdout.String(), stderr: stderr.String(), elapsed: time.Since(started)}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return r, fmt.Errorf("%s %v: %w", program, args, ctxErr)
	}
	var exited *exec.ExitError
	switch {
	case errors.As(err, &exited):
		r.exit = exited.ExitCode()
	case err != nil:
		return r, fmt.Errorf("running %s: %w", program, err)
	}
	return r, nil
}
