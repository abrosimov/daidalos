package supply

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const fakeTlapmEnv = "DAIDALOS_FAKE_TLAPM"

// TestMain lets the test binary stand in for tlapm: with fakeTlapmEnv set it
// answers as a tlapm that knows --strict or as one that does not.
func TestMain(m *testing.M) {
	switch os.Getenv(fakeTlapmEnv) {
	case "":
		os.Exit(m.Run())
	case "strict":
		fmt.Println("1.6.0-pre-ff40755")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "%s: unknown option '--strict'.\n", filepath.Base(os.Args[0]))
		os.Exit(2)
	}
}

func fakeTlapm(t *testing.T, kind string) string {
	t.Helper()
	t.Setenv(fakeTlapmEnv, kind)
	exe, err := os.Executable()
	require.NoError(t, err)
	return exe
}

func TestCheckTlapmStrictAcceptsATlapmThatKnowsTheFlagAndRecordsItsVersion(t *testing.T) {
	tlapm := fakeTlapm(t, "strict")
	var log bytes.Buffer

	require.NoError(t, CheckTlapmStrict(context.Background(), tlapm, &log))

	require.Contains(t, log.String(), "TlapmAcceptsStrict")
	require.Contains(t, log.String(), "printing: 1.6.0-pre-ff40755")
}

func TestCheckTlapmStrictRefusesATlapmWithoutTheFlag(t *testing.T) {
	tlapm := fakeTlapm(t, "old")
	var log bytes.Buffer

	err := CheckTlapmStrict(context.Background(), tlapm, &log)

	require.ErrorContains(t, err, "refusing the pinned tlapm")
	require.ErrorContains(t, err, "exit status 2")
	require.ErrorContains(t, err, "unknown option '--strict'")
	require.Empty(t, log.String())
}
