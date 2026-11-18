package execution

// ariadne-kadmou[run-as-directory-owner|implements|kadmos://oikos/requirements/2026/10/REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner.md]

import (
	"fmt"
	"os"
	"syscall"
)

type Identity struct {
	UID int
	GID int
}

// ownerToBecome is the working directory's owner when the process runs as
// root and another uid owns the directory; otherwise the process keeps its
// identity.
func ownerToBecome(euid int, dir os.FileInfo) (Identity, bool) {
	st, ok := dir.Sys().(*syscall.Stat_t)
	if euid != 0 || !ok || st.Uid == 0 {
		return Identity{}, false
	}
	return Identity{UID: int(st.Uid), GID: int(st.Gid)}, true
}

// BecomeOwnerOf switches the whole process to the working directory's owner
// when it runs as root and another uid owns the directory, so that the
// scratch directory and every tool it starts belong to that owner.
func BecomeOwnerOf(workDir string) error {
	info, err := os.Stat(workDir)
	if err != nil {
		return fmt.Errorf("reading the owner of the working directory %s: %w", workDir, err)
	}
	owner, ok := ownerToBecome(os.Geteuid(), info)
	if !ok {
		return nil
	}
	// Groups first: after setuid the process may no longer change them.
	if err := syscall.Setgroups(nil); err != nil {
		return fmt.Errorf("dropping root's supplementary groups: %w", err)
	}
	if err := syscall.Setgid(owner.GID); err != nil {
		return fmt.Errorf("switching to gid %d, the group of %s: %w", owner.GID, workDir, err)
	}
	if err := syscall.Setuid(owner.UID); err != nil {
		return fmt.Errorf("switching to uid %d, the owner of %s: %w", owner.UID, workDir, err)
	}
	return nil
}
