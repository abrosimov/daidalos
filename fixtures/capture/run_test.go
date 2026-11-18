package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestHelperProcess stands in for docker: given the arguments of a docker
// run, it writes into the mounted directory what a violated Apalache check
// writes, changes one input, prints to both streams and exits 12.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("CAPTURE_HELPER") != "1" {
		return
	}
	args := os.Args[slices.Index(os.Args, "--")+1:]
	mount := args[slices.Index(args, "-v")+1]
	work := strings.TrimSuffix(mount, ":"+mountPoint)
	out := filepath.Join(work, ".build", "apalache-out", "M.tla", "2026-11-17T05-21-52_9433345533313879385")
	must(os.MkdirAll(out, 0o755))
	must(os.WriteFile(filepath.Join(out, "violation1.tla"), []byte("---- MODULE violation1 ----\n"), 0o644))
	must(os.MkdirAll(filepath.Join(work, ".build", "home"), 0o755))
	must(os.WriteFile(filepath.Join(work, ".build", "home", "note"), []byte("scratch"), 0o644))
	must(os.WriteFile(filepath.Join(work, "M.tla"), []byte("changed"), 0o644))
	must(os.Remove(filepath.Join(work, "M.cfg")))
	_, _ = fmt.Fprintln(os.Stdout, "State 2: state invariant 0 violated.")
	_, _ = fmt.Fprintln(os.Stderr, "EXITCODE: ERROR (12)")
	os.Exit(12)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func helperCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], slices.Concat([]string{"-test.run=TestHelperProcess", "--", name}, args)...)
	cmd.Env = append(os.Environ(), "CAPTURE_HELPER=1")
	return cmd
}

func TestCaptureFixtureRecordsWhatTheRunPrintedExitedWithAndWrote(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "apalache-inv")
	writeFile(t, filepath.Join(dir, "M.tla"), "original")
	writeFile(t, filepath.Join(dir, "M.cfg"), "cfg")
	writeFile(t, filepath.Join(dir, capturedDir, "stale", stdoutFile), "from an earlier capture")
	f := Fixture{ID: "apalache-inv", Dir: dir, Runs: []Run{{Name: "plain", Args: []string{"apalache", "check", "M.tla"}, Exit: 12}}}
	started := time.Date(2026, 11, 17, 5, 0, 0, 0, time.UTC)
	clock := []time.Time{started, started.Add(1500 * time.Millisecond)}
	c := Capturer{
		Image:    Image{Name: "daidalos:dev", ID: "sha256:1", Platform: "linux/amd64"},
		WorkRoot: t.TempDir(),
		Command:  helperCommand,
		Now:      func() time.Time { now := clock[0]; clock = clock[1:]; return now },
	}

	require.NoError(t, c.CaptureFixture(context.Background(), f))

	out := filepath.Join(dir, capturedDir, "plain")
	rec, err := readRecord(out)
	require.NoError(t, err)
	require.Equal(t, 12, rec.Exit)
	require.Equal(t, 1.5, rec.WallSeconds)
	require.Equal(t, "2026-11-17T05:00:00Z", rec.Started)
	require.False(t, rec.TimedOut)
	require.Contains(t, rec.Docker, "<fixture copy>:/work")
	require.Equal(t, []string{"M.tla"}, rec.ChangedInputs)
	require.Equal(t, []string{"M.cfg"}, rec.RemovedInputs)
	var copied []string
	for _, fr := range rec.Copied {
		copied = append(copied, fr.Copy)
	}
	require.ElementsMatch(t, []string{"M.tla", "apalache-out/violation1.tla"}, copied)
	require.Len(t, rec.NotCopied, 1)
	require.Equal(t, ".build/home/note", rec.NotCopied[0].Path)

	stdout, err := os.ReadFile(filepath.Join(out, stdoutFile))
	require.NoError(t, err)
	require.Equal(t, "State 2: state invariant 0 violated.\n", string(stdout))
	stderr, err := os.ReadFile(filepath.Join(out, stderrFile))
	require.NoError(t, err)
	require.Equal(t, "EXITCODE: ERROR (12)\n", string(stderr))
	_, err = os.Stat(filepath.Join(out, filesDir, "apalache-out", "violation1.tla"))
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(dir, capturedDir, "stale"))
	require.ErrorIs(t, err, os.ErrNotExist, "a capture replaces the fixture's earlier captures")
	original, err := os.ReadFile(filepath.Join(dir, "M.tla"))
	require.NoError(t, err)
	require.Equal(t, "original", string(original), "a run works on a copy of the model")
}

func TestCopyPathDropsApalachesRunDirectoryAndTheScratchPrefix(t *testing.T) {
	cases := map[string]string{
		".build/apalache-out/ApaCounterMin.tla/2026-11-17T05-38-44_1130133575621215350/violation1.itf.json": "apalache-out/violation1.itf.json",
		"_apalache-out/ApaCounterMin.tla/2026-11-17T05-38-44_1130133575621215350/detailed.log":              "_apalache-out/detailed.log",
		"Counter_TTrace_1794893923.tla": "Counter_TTrace_1794893923.tla",
		"trace.json":                    "trace.json",
		".build/other/file":             "other/file",
	}
	for in, want := range cases {
		require.Equal(t, want, copyPath(in), in)
	}
}

func TestDockerArgsPlaceTheEntrypointBeforeTheImage(t *testing.T) {
	img := Image{Name: "daidalos:dev", Platform: "linux/amd64"}

	pass := dockerArgs(img, "c", "/w", Run{Args: []string{"tlc", "M.tla"}})
	raw := dockerArgs(img, "c", "/w", Run{Entrypoint: "/bin/java", Args: []string{"-cp", "x"}})

	require.Equal(t, []string{"run", "--rm", "--name", "c", "--platform", "linux/amd64", "--network", "none",
		"-v", "/w:/work", "-w", "/work", "daidalos:dev", "tlc", "M.tla"}, pass)
	require.Equal(t, []string{"run", "--rm", "--name", "c", "--platform", "linux/amd64", "--network", "none",
		"-v", "/w:/work", "-w", "/work", "--entrypoint", "/bin/java", "daidalos:dev", "-cp", "x"}, raw)
}
