package execution

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type ownedDir struct {
	uid, gid uint32
}

func (d ownedDir) Name() string       { return "model" }
func (d ownedDir) Size() int64        { return 0 }
func (d ownedDir) Mode() fs.FileMode  { return fs.ModeDir | 0o755 }
func (d ownedDir) ModTime() time.Time { return time.Time{} }
func (d ownedDir) IsDir() bool        { return true }
func (d ownedDir) Sys() any           { return &syscall.Stat_t{Uid: d.uid, Gid: d.gid} }

func TestTheIdentityToBecome(t *testing.T) {
	tests := []struct {
		name   string
		euid   int
		dir    ownedDir
		want   Identity
		become bool
	}{
		{name: "root on a directory another uid owns becomes that uid and the directory's gid",
			euid: 0, dir: ownedDir{uid: 1234, gid: 2345}, want: Identity{UID: 1234, GID: 2345}, become: true},
		{name: "root on a directory root owns stays root",
			euid: 0, dir: ownedDir{uid: 0, gid: 1234}},
		{name: "a non-root uid keeps itself",
			euid: 1001, dir: ownedDir{uid: 1234, gid: 1234}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, become := ownerToBecome(tt.euid, tt.dir)

			require.Equal(t, tt.become, become)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestRootBecomesTheOwnerOfTheWorkingDirectoryAndCreatesFilesAsThatOwner(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("only root switches its identity")
	}
	// Not t.TempDir: its parent is closed to every uid but root's.
	dir, err := os.MkdirTemp("", "daidalos-owner-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	require.NoError(t, os.Chown(dir, 1234, 2345))
	cmd := startSelf(modeBecomeOwner)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	require.NoError(t, err, string(out))
	info, err := os.Stat(filepath.Join(dir, "created"))
	require.NoError(t, err)
	st := info.Sys().(*syscall.Stat_t)
	require.Equal(t, uint32(1234), st.Uid)
	require.Equal(t, uint32(2345), st.Gid)
}
