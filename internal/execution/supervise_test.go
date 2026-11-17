package execution

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	modeAwaitSignal   = "await-signal"
	modeGrandchild    = "grandchild"
	modeKillSelf      = "kill-self"
	modeOrphanTool    = "orphan-tool"
	modeOrphanParent  = "orphan-parent"
	modeOrphan        = "orphan"
	modeBecomeOwner   = "become-owner"
	grandchildReady   = "grandchild-ready"
	grandchildStopped = "grandchild-stopped"
	toolReady         = "tool-ready"
	orphanPidFile     = "orphan-pid"
)

// playFakeTool runs in the working directory the test gave the tool, and
// returns the exit status.
func playFakeTool(mode string) int {
	switch mode {
	case modeAwaitSignal:
		// A grandchild in the tool's process group, which records the SIGTERM it receives.
		if err := startSelf(modeGrandchild).Start(); err != nil {
			return 101
		}
		awaitFile(grandchildReady)
		touch(toolReady)
		time.Sleep(time.Minute)
		return 102
	case modeGrandchild:
		terms := make(chan os.Signal, 1)
		signal.Notify(terms, syscall.SIGTERM)
		touch(grandchildReady)
		select {
		case <-terms:
			touch(grandchildStopped)
			return 0
		case <-time.After(time.Minute):
			return 103
		}
	case modeKillSelf:
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		time.Sleep(time.Minute)
		return 104
	case modeOrphanTool:
		// The orphan outlives its parent, the tool's child, and ends while the tool still runs.
		if err := startSelf(modeOrphanParent).Run(); err != nil {
			return 111
		}
		time.Sleep(time.Second)
		return 0
	case modeOrphanParent:
		if err := startSelf(modeOrphan).Start(); err != nil {
			return 105
		}
		awaitFile(orphanPidFile)
		return 0
	case modeOrphan:
		if err := os.WriteFile(orphanPidFile+".part", []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			return 106
		}
		if err := os.Rename(orphanPidFile+".part", orphanPidFile); err != nil {
			return 107
		}
		time.Sleep(200 * time.Millisecond)
		return 0
	case modeBecomeOwner:
		wd, err := os.Getwd()
		if err != nil {
			return 108
		}
		if err := BecomeOwnerOf(wd); err != nil {
			return 109
		}
		touch("created")
		return 0
	}
	return 110
}

func startSelf(mode string) *exec.Cmd {
	self, _ := os.Executable()
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), fakeToolMode+"="+mode)
	return cmd
}

func touch(name string) {
	_ = os.WriteFile(name, nil, 0o644)
}

func awaitFile(name string) {
	for range 500 {
		if _, err := os.Stat(name); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func fakeToolRunner(t *testing.T, mode string) (*Runner, chan os.Signal) {
	t.Helper()
	runner, _ := fakeRunner(t, fakeImage(t), "0")
	runner.Environ = append(runner.Environ, fakeToolMode+"="+mode)
	signals := make(chan os.Signal, 1)
	runner.Signals = signals
	return runner, signals
}

func TestEveryToolRunsWithItsHomeAndIsabellesHomeUnderScratchWhateverTheCallersHome(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")
	runner.Environ = append(runner.Environ, "HOME=/root", "ISABELLE_HOME_USER=/root/.isabelle")

	code, err := runner.Run(TLAPS, []string{"Counter_proof.tla"})

	require.NoError(t, err)
	require.Equal(t, 0, code)
	env, _ := startedTool(t, stdout)
	home := filepath.Join(runner.WorkDir, ScratchDir, "home")
	require.Equal(t, home, env["HOME"])
	require.Equal(t, filepath.Join(home, ".isabelle"), env["ISABELLE_HOME_USER"])
	require.DirExists(t, filepath.Join(home, ".isabelle"))
}

func TestAForwardedSignalReachesTheToolsWholeProcessGroupAndTheRunEndsWith128PlusItsNumber(t *testing.T) {
	runner, signals := fakeToolRunner(t, modeAwaitSignal)
	go func() {
		awaitFile(filepath.Join(runner.WorkDir, toolReady))
		signals <- syscall.SIGTERM
	}()

	code, err := runner.Run(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, 128+int(syscall.SIGTERM), code)
	require.Eventually(t, func() bool {
		_, err := os.Stat(filepath.Join(runner.WorkDir, grandchildStopped))
		return err == nil
	}, 5*time.Second, 10*time.Millisecond, "the tool's own child received the SIGTERM too")
}

func TestASignalReceivedBeforeTheToolStartsReachesItOnceItHasStarted(t *testing.T) {
	runner, signals := fakeToolRunner(t, modeAwaitSignal)
	signals <- syscall.SIGTERM

	code, err := runner.Run(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, 128+int(syscall.SIGTERM), code)
}

func TestAToolKilledByASignalEndsTheRunWith128PlusTheSignalNumber(t *testing.T) {
	runner, _ := fakeToolRunner(t, modeKillSelf)

	code, err := runner.Run(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, 137, code)
}

func TestTheDeadlineKillsTheToolsProcessGroupAndTheRunSaysItWasReached(t *testing.T) {
	runner, _ := fakeToolRunner(t, modeAwaitSignal)
	runner.Deadline = 2 * time.Second
	started := time.Now()

	ended, err := runner.Execute(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, Ended{Signal: syscall.SIGKILL, DeadlineReached: true}, ended)
	require.Equal(t, 137, ended.Status())
	require.Less(t, time.Since(started), 30*time.Second, "the tool sleeps a minute unless it is killed")
}

func TestAToolThatEndsBeforeItsDeadlineEndsWithItsOwnStatus(t *testing.T) {
	runner, _ := fakeRunner(t, fakeImage(t), "12")
	runner.Deadline = time.Minute

	ended, err := runner.Execute(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, Ended{Code: 12}, ended)
}

func TestAScratchDirectoryThatCannotBeCreatedFailsTheRunAndStartsNoTool(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a directory without write permission")
	}
	runner, stdout := fakeRunner(t, fakeImage(t), "0")
	require.NoError(t, os.Chmod(runner.WorkDir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(runner.WorkDir, 0o755) })

	_, err := runner.Run(SANY, []string{"Spec.tla"})

	require.ErrorContains(t, err, filepath.Join(runner.WorkDir, ScratchDir))
	require.Equal(t, ExitRunFailed, ExitCodeOf(err))
	require.Empty(t, printed(t, stdout))
}

func TestWithEnvReplacesEveryEarlierEntryOfANameItSets(t *testing.T) {
	got := withEnv([]string{"HOME=/root", "PATH=/bin", "HOME=/other"}, []string{"HOME=/m/.build/home"})

	require.Equal(t, []string{"PATH=/bin", "HOME=/m/.build/home"}, got)
}
