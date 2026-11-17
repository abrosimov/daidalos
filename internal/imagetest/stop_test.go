//go:build image

package imagetest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// ariadne-kadmou[docker-stop-exits-143|tests|kadmos://oikos/scenarios/2026/11/SC-00008-stopping-the-container-stops-the-tool-and-reports-the-signal.md]
func TestStoppingTheContainerStopsTheToolAndReportsTheSignal(t *testing.T) {
	ctx := context.Background()
	model := t.TempDir()
	copyDir(t, filepath.Join("testdata", "endless"), model)
	out, err := docker(ctx, "run", "--detach", "--platform", platform, "--network", "none",
		"--volume", model+":/model", "--workdir", "/model", image(),
		"tlc", "-workers", "1", "-config", "Endless.cfg", "Endless.tla")
	require.NoError(t, err, out)
	container := strings.TrimSpace(out)
	t.Cleanup(func() { _, _ = docker(ctx, "rm", "--force", container) })

	// The JVM's own SIGTERM handler is installed once TLC is exploring states.
	require.Eventually(t, func() bool {
		logs, _ := docker(ctx, "logs", container)
		return strings.Contains(logs, "Finished computing initial states")
	}, 5*time.Minute, time.Second, "TLC did not start exploring states")
	entrypoint, tool := processGroups(t, container)
	require.Equal(t, tool.pid, tool.pgid, "TLC leads a process group of its own")
	require.NotEqual(t, entrypoint.pgid, tool.pgid)

	// A stop that reaches the tool ends well before Docker's SIGKILL after the grace period.
	out, err = docker(ctx, "stop", "--time", "120", container)
	require.NoError(t, err, out)

	state, err := docker(ctx, "inspect", "--format", "{{.State.Running}} {{.State.ExitCode}} {{.State.OOMKilled}}", container)
	require.NoError(t, err, state)
	require.Equal(t, "false 143 false", strings.TrimSpace(state))
}

type process struct {
	pid, pgid string
}

// processGroups reads the entrypoint's and java's process ids and groups as
// docker top lists them.
func processGroups(t *testing.T, container string) (process, process) {
	t.Helper()
	out, err := docker(context.Background(), "top", container, "-o", "pid,pgid,comm")
	require.NoError(t, err, out)
	found := map[string]process{}
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Fields(line); len(fields) == 3 {
			found[fields[2]] = process{pid: fields[0], pgid: fields[1]}
		}
	}
	entrypoint, ok := found["daidalos"]
	require.True(t, ok, out)
	tool, ok := found["java"]
	require.True(t, ok, out)
	return entrypoint, tool
}
