package execution

// ariadne-kadmou[entrypoint-exit-codes-disjoint|tests|kadmos://oikos/invariants/2026/10/INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes.md#Statement]

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// codesInUse is the set of INV-00007's violation signal: the codes of the
// bundled tools, the JVM launcher and the container runtime, and 128+N for
// every Linux signal N.
func codesInUse() map[int]bool {
	used := map[int]bool{}
	for _, c := range []int{0, 1, 2, 3, 4, 120, 255} {
		used[c] = true
	}
	for _, r := range [][2]int{{10, 14}, {75, 77}, {125, 127}, {150, 153}, {128 + 1, 128 + 64}} {
		for c := r[0]; c <= r[1]; c++ {
			used[c] = true
		}
	}
	return used
}

func TestTheEntrypointsExitCodesAreDisjointFromTheToolsTheJVMsAndTheRuntimes(t *testing.T) {
	used := codesInUse()
	seen := map[EntrypointExitCode]bool{}
	for _, c := range EntrypointExitCodes {
		require.False(t, used[int(c.Code)], "%d (%s) is a code a tool, the JVM or the runtime uses", c.Code, c.Name)
		require.GreaterOrEqual(t, int(c.Code), 64, "%s", c.Name)
		require.LessOrEqual(t, int(c.Code), 74, "%s", c.Name)
		require.False(t, seen[c.Code], "%d is documented twice", c.Code)
		require.NotEmpty(t, c.Meaning)
		seen[c.Code] = true
	}
}

func TestAnErrorIsAFailedRunUnlessItCarriesItsOwnCode(t *testing.T) {
	refused := fmt.Errorf("checking pins: %w", &RefusedError{Code: ExitPinMismatch, Err: errors.New("mismatch")})

	require.Equal(t, ExitPinMismatch, ExitCodeOf(refused))
	require.Equal(t, ExitRunFailed, ExitCodeOf(errors.New("creating the scratch directory")))
}
