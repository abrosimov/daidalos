//go:build image

package imagetest

// ariadne-kadmou[verifiers-without-network|tests|kadmos://oikos/scenarios/2026/11/SC-00003-every-verifier-runs-with-the-network-disabled.md]

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEveryVerifierRunsWithTheNetworkDisabled(t *testing.T) {
	tests := []struct {
		verifier string
		command  []string
		want     string
	}{
		{
			verifier: "SANY",
			command:  []string{"sany", "Counter.tla"},
			want:     "Semantic processing of module Counter",
		},
		{
			verifier: "TLC",
			command:  []string{"tlc", "-workers", "1", "-config", "Counter.cfg", "Counter.tla"},
			want:     "Model checking completed. No error has been found.",
		},
		{
			verifier: "PlusCal translator",
			command:  []string{"pcal", "Alternate.tla"},
			want:     "Translation completed.",
		},
		{
			verifier: "Apalache",
			command:  []string{"apalache", "check", "--init=Init", "--next=Next", "--inv=Inv", "--length=3", "Counter.tla"},
			want:     "The outcome is: NoError",
		},
		{
			verifier: "TLAPS",
			command:  []string{"tlapm", "Counter_proof.tla"},
			want:     "All 6 obligations proved.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.verifier, func(t *testing.T) {
			t.Parallel()

			_, out, code := runInImage(t, "testdata", tt.command...)

			require.Equal(t, 0, code, out)
			require.Contains(t, out, tt.want)
		})
	}
}
