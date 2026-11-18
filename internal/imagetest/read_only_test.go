//go:build image

package imagetest

// ariadne-kadmou[read-only-mount-scratch|tests|kadmos://oikos/requirements/2026/10/REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner.md]

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOnAReadOnlyMountAParseAndAModelCheckRunWithAScratchDirectoryOutsideIt(t *testing.T) {
	tests := []struct {
		verifier string
		command  []string
		want     string
	}{
		{verifier: "SANY", command: []string{"sany", "Counter.tla"}, want: "Semantic processing of module Counter"},
		{verifier: "TLC", command: []string{"tlc", "-workers", "1", "-config", "Counter.cfg", "Counter.tla"},
			want: "Model checking completed. No error has been found."},
	}
	for _, tt := range tests {
		t.Run(tt.verifier, func(t *testing.T) {
			t.Parallel()
			model := t.TempDir()
			copyDir(t, "testdata", model)
			before, err := os.ReadDir(model)
			require.NoError(t, err)

			out, err := docker(context.Background(), slices.Concat([]string{"run", "--rm", "--platform", platform,
				"--network", "none", "--volume", model + ":/model:ro", "--workdir", "/model", image()}, tt.command)...)

			require.NoError(t, err, out)
			require.Contains(t, out, tt.want)
			after, err := os.ReadDir(model)
			require.NoError(t, err)
			require.Equal(t, len(before), len(after), "nothing was written to the mount")
			require.NoDirExists(t, filepath.Join(model, ".build"))
		})
	}
}
