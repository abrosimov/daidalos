//go:build image

package imagetest

import (
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// The release's anonymous pull sets it to test the published image on each platform's runner.
var platform = cmp.Or(os.Getenv("DAIDALOS_IMAGE_PLATFORM"), "linux/amd64")

func image() string {
	if name := os.Getenv("DAIDALOS_IMAGE"); name != "" {
		return name
	}
	return "daidalos:dev"
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return root
}

func docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	return string(out), err
}

// runInImage runs the image's entrypoint, without network, on a copy of the
// fixtures mounted as the working directory; it returns that directory, the
// combined output and the exit status.
func runInImage(t *testing.T, fixtures string, args ...string) (string, string, int) {
	t.Helper()
	return runContainer(t, fixtures, nil, args)
}

func runContainer(t *testing.T, fixtures string, dockerOptions, args []string) (string, string, int) {
	t.Helper()
	model := t.TempDir()
	copyDir(t, fixtures, model)
	out, code := runMounted(t, model, "/model", "/model", dockerOptions, args)
	return model, out, code
}

// runMounted runs the image's entrypoint, without network, with the host
// directory mounted at mount and workDir as the working directory.
func runMounted(t *testing.T, host, mount, workDir string, dockerOptions, args []string) (string, int) {
	t.Helper()
	run := slices.Concat([]string{"run", "--rm", "--platform", platform, "--network", "none",
		"--volume", host + ":" + mount, "--workdir", workDir}, dockerOptions, []string{image()}, args)
	out, err := docker(context.Background(), run...)
	return out, exitCode(t, err, out)
}

func exitCode(t *testing.T, err error, out string) int {
	t.Helper()
	var exited *exec.ExitError
	if errors.As(err, &exited) {
		return exited.ExitCode()
	}
	require.NoError(t, err, out)
	return 0
}

// copyDir copies the files directly in src; its subdirectories hold the
// fixtures of other scenarios.
func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	require.NoError(t, err)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dst, e.Name()), data, 0o644))
	}
}
