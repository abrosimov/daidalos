package main

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
)

type recordedRun struct {
	verifier execution.Verifier
	args     []string
}

func fakeVerifier(code int, err error) (runVerifier, *[]recordedRun) {
	var runs []recordedRun
	return func(v execution.Verifier, args []string) (int, error) {
		runs = append(runs, recordedRun{verifier: v, args: args})
		return code, err
	}, &runs
}

func runEntrypoint(start runVerifier, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr, start)
	return code, stdout.String(), stderr.String()
}

func TestAnUnknownVerifierNameExitsWithTheUsageCodeNamesTheVerifiersAndStartsNoTool(t *testing.T) {
	start, runs := fakeVerifier(0, nil)

	code, stdout, stderr := runEntrypoint(start, "tlcc", "Spec.tla")

	require.Equal(t, int(execution.ExitUsage), code)
	for _, v := range execution.Verifiers {
		require.Contains(t, stdout, string(v)+" [<args> ...]")
	}
	require.Contains(t, stderr, "daidalos: error: unexpected argument tlcc")
	require.Empty(t, *runs)
}

func TestNoArgumentPrintsTheVerifiersEachWithOneLineOfHelpAndExitsWithTheUsageCode(t *testing.T) {
	start, runs := fakeVerifier(0, nil)

	code, stdout, _ := runEntrypoint(start)

	require.Equal(t, int(execution.ExitUsage), code)
	require.Contains(t, stdout, "tlc [<args> ...]\n    Check or simulate a model with TLC.")
	require.Empty(t, *runs)
}

func TestTheHelpDocumentsEveryExitCodeOfTheEntrypoint(t *testing.T) {
	start, _ := fakeVerifier(0, nil)

	code, stdout, _ := runEntrypoint(start, "--help")

	require.Equal(t, 0, code)
	require.Contains(t, stdout, "128 plus the signal number")
	for _, c := range execution.EntrypointExitCodes {
		require.Contains(t, stdout, fmt.Sprintf("    %d  %s: %s\n", c.Code, c.Name, c.Meaning))
	}
}

func TestEveryArgumentAfterTheVerifierGoesToItAndItsStatusIsTheExitStatusWithNothingPrinted(t *testing.T) {
	for _, status := range []int{0, 12, 143} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			start, runs := fakeVerifier(status, nil)

			code, stdout, stderr := runEntrypoint(start, "tlc", "--help", "-config", "Spec.cfg", "Spec.tla")

			require.Equal(t, status, code)
			require.Empty(t, stdout)
			require.Empty(t, stderr)
			require.Equal(t, []recordedRun{{verifier: execution.TLC, args: []string{"--help", "-config", "Spec.cfg", "Spec.tla"}}}, *runs)
		})
	}
}

func TestAFailureOfTheEntrypointExitsWithItsCodeAndAMessageNamingTheEntrypoint(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want execution.EntrypointExitCode
	}{
		{name: "pin mismatch", err: &execution.RefusedError{Code: execution.ExitPinMismatch, Err: errors.New("tla2tools.jar has sha256 x")},
			want: execution.ExitPinMismatch},
		{name: "run failed", err: errors.New("creating the scratch directory /model/.build: permission denied"),
			want: execution.ExitRunFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, _ := fakeVerifier(0, tt.err)

			code, stdout, stderr := runEntrypoint(start, "sany", "Spec.tla")

			require.Equal(t, int(tt.want), code)
			require.Empty(t, stdout)
			require.Equal(t, "daidalos: error: "+tt.err.Error()+"\n", stderr)
		})
	}
}
