//go:build image

package imagetest

// ariadne-kadmou[verifiers-without-network|tests|kadmos://oikos/scenarios/2026/11/SC-00003-every-verifier-runs-with-the-network-disabled.md]

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

const tla2tools = "/opt/daidalos/tla2tools/tla2tools.jar"

func TestEveryVerifierRunsWithTheNetworkDisabled(t *testing.T) {
	tests := []struct {
		verifier string
		command  []string
		want     string
	}{
		{
			verifier: "SANY",
			command:  []string{"java", "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Counter.tla"},
			want:     "Semantic processing of module Counter",
		},
		{
			verifier: "TLC",
			command:  []string{"java", "-cp", tla2tools, "tlc2.TLC", "-workers", "1", "-config", "Counter.cfg", "Counter.tla"},
			want:     "Model checking completed. No error has been found.",
		},
		{
			verifier: "PlusCal translator",
			command:  []string{"java", "-cp", tla2tools, "pcal.trans", "Alternate.tla"},
			want:     "Translation completed.",
		},
		{
			verifier: "Apalache",
			command:  []string{"apalache-mc", "check", "--init=Init", "--next=Next", "--inv=Inv", "--length=3", "Counter.tla"},
			want:     "The outcome is: NoError",
		},
		{
			verifier: "TLAPS",
			command:  []string{"tlapm", "--strict", "Counter_proof.tla"},
			want:     "All 6 obligations proved.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.verifier, func(t *testing.T) {
			t.Parallel()
			model := t.TempDir()
			copyDir(t, "testdata", model)
			args := append([]string{"run", "--rm", "--platform", platform, "--network", "none",
				"--volume", model + ":/model", "--workdir", "/model", image()}, tt.command...)

			out, err := docker(context.Background(), args...)

			require.NoError(t, err, out)
			require.Contains(t, out, tt.want)
		})
	}
}
