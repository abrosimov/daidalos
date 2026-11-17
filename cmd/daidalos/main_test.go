package main

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/toolsreport"
	"github.com/abrosimov/daidalos/internal/validation"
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
	return runEntrypointReporting(start, func() (*toolsv0.ToolsReport, error) {
		return nil, errors.New("no tools report in this test")
	}, args...)
}

func noValidation() (*modelv0.Manifest, []validation.Finding, error) {
	return nil, nil, errors.New("no validation in this test")
}

func noTemplate(string) ([]string, error) {
	return nil, errors.New("no template in this test")
}

func noJudging([]selection.Pattern, string, bool) (judgedRun, error) {
	return judgedRun{}, errors.New("no judged run in this test")
}

func noReport() (*toolsv0.ToolsReport, error) {
	return nil, errors.New("no tools report in this test")
}

func runEntrypointReporting(start runVerifier, report reportTools, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr, start, report, noValidation, noTemplate, noJudging)
	return code, stdout.String(), stderr.String()
}

// runValidating runs a command that reads the working directory's model
// through validate.
func runValidating(validate validateDirectory, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	start, _ := fakeVerifier(0, nil)
	code := run(args, &stdout, &stderr, start, noReport, validate, noTemplate, noJudging)
	return code, stdout.String(), stderr.String()
}

func runValidate(validate validateDirectory) (int, string, string) {
	return runValidating(validate, "validate")
}

func runTemplate(copyTo copyTemplate, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	start, _ := fakeVerifier(0, nil)
	code := run(args, &stdout, &stderr, start, noReport, noValidation, copyTo, noJudging)
	return code, stdout.String(), stderr.String()
}

var testReport = &toolsv0.ToolsReport{
	ImageVersion: "0.1.0-dev",
	Platform:     pinsv0.Platform_PLATFORM_LINUX_AMD64,
	Tool:         []*toolsv0.ToolEntry{{Name: "tla2tools", Version: "2026.11.15.002146", Sha256: strings.Repeat("a", 64), Banner: "TLC2 Version 2026.11.15.002146 (rev: bc1b506)"}},
	VerifierDefaults: []*toolsv0.VerifierDefaults{{Verifier: toolsv0.Verifier_VERIFIER_TLAPM,
		Injected: []*toolsv0.InjectedDefault{{Option: "--strict", Reason: "a failed or incomplete proof exits non-zero"}}}},
}

func TestToolsWritesTheReportAsTextAndStartsNoTool(t *testing.T) {
	start, runs := fakeVerifier(0, nil)
	var want bytes.Buffer
	require.NoError(t, toolsreport.WriteText(&want, testReport))

	code, stdout, stderr := runEntrypointReporting(start, func() (*toolsv0.ToolsReport, error) { return testReport, nil }, "tools")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, want.String(), stdout)
	require.Empty(t, stderr)
	require.Empty(t, *runs)
}

func TestToolsWithTheJSONFlagWritesTheReportAsProtobufJSON(t *testing.T) {
	start, _ := fakeVerifier(0, nil)

	code, stdout, stderr := runEntrypointReporting(start, func() (*toolsv0.ToolsReport, error) { return testReport, nil }, "tools", "--json")

	require.Equal(t, 0, code, stderr)
	var got toolsv0.ToolsReport
	require.NoError(t, protojson.Unmarshal([]byte(stdout), &got))
	require.True(t, proto.Equal(testReport, &got), stdout)
}

func TestToolsExitsWithTheRunFailedCodeWhenThePinsCannotBeRead(t *testing.T) {
	start, _ := fakeVerifier(0, nil)
	unreadable := errors.New("reading the pins file: open /opt/daidalos/pins.txtpb: no such file or directory")

	code, stdout, stderr := runEntrypointReporting(start, func() (*toolsv0.ToolsReport, error) { return nil, unreadable }, "tools")

	require.Equal(t, int(execution.ExitRunFailed), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: "+unreadable.Error()+"\n", stderr)
}

func TestToolsRefusesAnArgumentWithTheUsageCode(t *testing.T) {
	start, _ := fakeVerifier(0, nil)

	code, _, stderr := runEntrypointReporting(start, func() (*toolsv0.ToolsReport, error) { return testReport, nil }, "tools", "--yaml")

	require.Equal(t, int(execution.ExitUsage), code)
	require.Contains(t, stderr, "daidalos: error: unknown flag --yaml")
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

func TestValidateOfAValidDirectoryPrintsNothingAndExitsZero(t *testing.T) {
	code, stdout, stderr := runValidate(func() (*modelv0.Manifest, []validation.Finding, error) { return nil, nil, nil })

	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout)
	require.Empty(t, stderr)
}

func TestValidateReportsEveryFindingOnStdoutAndExitsWithTheInvalidManifestCode(t *testing.T) {
	findings := []validation.Finding{
		{Rule: "R7", File: "manifest.txtpb", Field: "check[a].expect.violation.violates", Message: "names no property"},
		{Rule: "R12", File: "A.cfg", Field: "SYMMETRY", Message: "symmetry with a property"},
	}

	code, stdout, stderr := runValidate(func() (*modelv0.Manifest, []validation.Finding, error) { return nil, findings, nil })

	require.Equal(t, int(execution.ExitInvalidManifest), code)
	require.Equal(t, "manifest.txtpb: R7 check[a].expect.violation.violates: names no property\nA.cfg: R12 SYMMETRY: symmetry with a property\n", stdout)
	require.Equal(t, "daidalos: error: manifest.txtpb is invalid: 2 findings\n", stderr)
}

func TestValidateThatCannotReadTheDirectoryExitsWithTheRunFailedCode(t *testing.T) {
	unreadable := errors.New("reading manifest.txtpb: permission denied")

	code, stdout, stderr := runValidate(func() (*modelv0.Manifest, []validation.Finding, error) { return nil, nil, unreadable })

	require.Equal(t, int(execution.ExitRunFailed), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: "+unreadable.Error()+"\n", stderr)
}
