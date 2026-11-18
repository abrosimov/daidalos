//go:build image

package imagetest

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
)

// ariadne-kadmou[unknown-verifier-usage-code|tests|kadmos://oikos/scenarios/2026/11/SC-00007-an-unknown-verifier-name-is-refused-with-the-usage-code.md]
func TestAnUnknownVerifierNameIsRefusedWithTheUsageCode(t *testing.T) {
	model, out, code := runInImage(t, "testdata", "tlcc", "-config", "Counter.cfg", "Counter.tla")

	require.Equal(t, int(execution.ExitUsage), code, out)
	for _, v := range execution.Verifiers {
		require.Contains(t, out, string(v)+" [<args> ...]")
	}
	require.Contains(t, out, "daidalos: error: unexpected argument tlcc")
	require.NoDirExists(t, filepath.Join(model, execution.ScratchDir), "no tool was started")
}

func TestNoArgumentPrintsTheVerifiersAndExitsWithTheUsageCode(t *testing.T) {
	_, out, code := runInImage(t, "testdata")

	require.Equal(t, int(execution.ExitUsage), code, out)
	require.Contains(t, out, "tlc [<args> ...]\n    Check or simulate a model with TLC.")
	for _, c := range execution.EntrypointExitCodes {
		require.Contains(t, out, c.Meaning)
	}
}
