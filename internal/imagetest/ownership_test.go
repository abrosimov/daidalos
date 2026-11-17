//go:build image

package imagetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Mira's uid and gid; neither has an entry in the image's passwd or group.
const callerUID, callerGID = "1234", "1234"

// A named volume keeps Linux ownership inside Docker Desktop's VM, where a
// bind mount from macOS would show every file as root's.
func ownedVolume(t *testing.T, fixtures string) string {
	t.Helper()
	ctx := context.Background()
	suffix := make([]byte, 4)
	_, err := rand.Read(suffix)
	require.NoError(t, err)
	volume := "daidalos-sc-00009-" + hex.EncodeToString(suffix)
	out, err := docker(ctx, "volume", "create", volume)
	require.NoError(t, err, out)
	t.Cleanup(func() { _, _ = docker(ctx, "volume", "rm", "--force", volume) })

	out, err = helper(ctx, volume, []string{"--volume", fixtures + ":/fixtures:ro"}, "cp", "-r", "/fixtures/.", "/model/")
	require.NoError(t, err, out)
	out, err = helper(ctx, volume, nil, "chown", "-R", callerUID+":"+callerGID, "/model")
	require.NoError(t, err, out)
	return volume
}

// helper runs one command of the image's base as root on the volume.
func helper(ctx context.Context, volume string, dockerOptions []string, command string, args ...string) (string, error) {
	run := append([]string{"run", "--rm", "--platform", platform, "--network", "none",
		"--volume", volume + ":/model", "--entrypoint", command}, dockerOptions...)
	return docker(ctx, append(append(run, image()), args...)...)
}

// ariadne-kadmou[files-belong-to-the-caller|tests|kadmos://oikos/scenarios/2026/11/SC-00009-files-a-run-creates-belong-to-the-caller-on-linux.md]
// ariadne-kadmou[files-belong-to-the-owner|tests|kadmos://oikos/invariants/2026/10/INV-00012-files-a-run-creates-belong-to-the-directorys-owner.md#Statement]
func TestFilesARunCreatesBelongToTheCaller(t *testing.T) {
	ctx := context.Background()
	fixtures, err := filepath.Abs("testdata")
	require.NoError(t, err)
	volume := ownedVolume(t, fixtures)

	for _, command := range [][]string{
		{"sany", "Counter.tla"},
		{"tlc", "-workers", "1", "-config", "Counter.cfg", "Counter.tla"},
		{"pcal", "Alternate.tla"},
		{"apalache", "check", "--init=Init", "--next=Next", "--inv=Inv", "--length=3", "Counter.tla"},
		{"tlapm", "Counter_proof.tla"},
	} {
		run := append([]string{"run", "--rm", "--platform", platform, "--network", "none",
			"--volume", volume + ":/model", "--workdir", "/model", image()}, command...)
		out, err := docker(ctx, run...)
		require.NoError(t, err, "%s: %s", command[0], out)
	}

	listing, err := helper(ctx, volume, nil, "find", "/model", "-printf", "%U:%G %p\n")
	require.NoError(t, err, listing)
	lines := strings.Split(strings.TrimSpace(listing), "\n")
	created := map[string]bool{}
	for _, line := range lines {
		owner, path, _ := strings.Cut(line, " ")
		require.Equal(t, callerUID+":"+callerGID, owner, "%s", path)
		created[path] = true
	}
	for _, path := range []string{"/model/.build/home/.isabelle", "/model/.build/states", "/model/.build/apalache-out", "/model/.tlacache"} {
		require.True(t, created[path], "%s was created; the listing is:\n%s", path, listing)
	}
}
