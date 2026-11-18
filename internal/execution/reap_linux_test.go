package execution

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

const prSetChildSubreaper = 36

func TestAnOrphanThatEndsWhileTheToolRunsIsReaped(t *testing.T) {
	// A child subreaper takes in orphans as PID 1 does in the container.
	_, _, errno := syscall.RawSyscall(syscall.SYS_PRCTL, prSetChildSubreaper, 1, 0)
	require.Zero(t, errno)
	t.Cleanup(func() { _, _, _ = syscall.RawSyscall(syscall.SYS_PRCTL, prSetChildSubreaper, 0, 0) })
	runner, _ := fakeToolRunner(t, modeOrphanTool)

	code, err := runner.Run(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, 0, code)
	data, err := os.ReadFile(filepath.Join(runner.WorkDir, orphanPidFile))
	require.NoError(t, err)
	pid, err := strconv.Atoi(string(data))
	require.NoError(t, err)
	_, err = os.Stat(fmt.Sprintf("/proc/%d", pid))
	require.ErrorIs(t, err, fs.ErrNotExist, "the orphan %d is reaped, not left a zombie", pid)
}
