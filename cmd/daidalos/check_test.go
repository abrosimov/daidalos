package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/validation"
)

type judgedCall struct {
	patterns   []string
	record     string
	updateKept bool
}

func runCheck(judge judgeChecks, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	start, _ := fakeVerifier(0, nil)
	code := run(append([]string{"check"}, args...), &stdout, &stderr, start, noReport, noValidation, noTemplate, judge)
	return code, stdout.String(), stderr.String()
}

func judgeReturning(r judgedRun, err error, calls *[]judgedCall) judgeChecks {
	return func(patterns []selection.Pattern, record string, updateKept bool) (judgedRun, error) {
		var texts []string
		for _, p := range patterns {
			texts = append(texts, p.String())
		}
		*calls = append(*calls, judgedCall{patterns: texts, record: record, updateKept: updateKept})
		return r, err
	}
}

func recordOf(verdicts ...evidencev0.Verdict) *evidencev0.RunRecord {
	r := &evidencev0.RunRecord{Model: "Counter", ModelStatus: modelv0.ModelStatus_MODEL_STATUS_ACTIVE}
	for i, v := range verdicts {
		r.Check = append(r.Check, &evidencev0.CheckResult{Id: "counter.check" + string(rune('a'+i)), Verdict: v, Reason: "outcome matches"})
	}
	r.Succeeded = judging.Succeeded(r)
	return r
}

func TestCheckOfPassingChecksPrintsTheSummaryAndExitsZero(t *testing.T) {
	var calls []judgedCall
	r := judgedRun{record: recordOf(evidencev0.Verdict_VERDICT_PASS), recordPath: judging.RecordFile}

	code, stdout, stderr := runCheck(judgeReturning(r, nil, &calls), "*")

	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	var want bytes.Buffer
	require.NoError(t, judging.WriteSummary(&want, r.record, judging.RecordFile))
	require.Equal(t, want.String(), stdout)
	require.Equal(t, []judgedCall{{patterns: []string{"*"}}}, calls)
}

// ariadne-kadmou[a-failing-check-fails-the-judged-run|tests|kadmos://oikos/invariants/2026/10/INV-00002-a-judged-run-passes-only-when-every-selected-check-passes.md#Statement]
func TestCheckExitsWithTheJudgedRunFailedCodeWhenAnyCheckIsNotPass(t *testing.T) {
	for _, verdict := range []evidencev0.Verdict{evidencev0.Verdict_VERDICT_FAIL, evidencev0.Verdict_VERDICT_INCONCLUSIVE} {
		t.Run(verdict.String(), func(t *testing.T) {
			var calls []judgedCall
			r := judgedRun{record: recordOf(evidencev0.Verdict_VERDICT_PASS, verdict), recordPath: judging.RecordFile}

			code, stdout, stderr := runCheck(judgeReturning(r, nil, &calls), "counter.*", "--record", "out/record.json")

			require.Equal(t, int(execution.ExitJudgedRunFailed), code)
			require.Contains(t, stdout, "2 checks: ")
			require.Equal(t, "daidalos: error: the judged run failed: 1 of 2 checks did not pass\n", stderr)
			require.Equal(t, []judgedCall{{patterns: []string{"counter.*"}, record: "out/record.json"}}, calls)
		})
	}
}

func TestTheUpdateRequestReachesTheJudgedRunOnlyWhenGiven(t *testing.T) {
	var calls []judgedCall
	r := judgedRun{record: recordOf(evidencev0.Verdict_VERDICT_PASS), recordPath: judging.RecordFile}

	code, _, stderr := runCheck(judgeReturning(r, nil, &calls), "--update-kept", "counter.mutex.no-lock")
	require.Equal(t, 0, code, stderr)
	code, _, stderr = runCheck(judgeReturning(r, nil, &calls), "counter.mutex.no-lock")
	require.Equal(t, 0, code, stderr)

	require.Equal(t, []judgedCall{
		{patterns: []string{"counter.mutex.no-lock"}, updateKept: true},
		{patterns: []string{"counter.mutex.no-lock"}},
	}, calls)
}

func TestCheckWhosePatternSelectsNoCheckFailsTheRunAndRunsNothing(t *testing.T) {
	var calls []judgedCall
	unmatched := &selection.UnmatchedError{Patterns: []string{"counter.mutx"}}

	code, stdout, stderr := runCheck(judgeReturning(judgedRun{}, unmatched, &calls), "counter.mutx")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: the pattern counter.mutx matches no check of the manifest, so nothing was run and no record was written\n", stderr)
}

func TestCheckOfAnInvalidModelReportsItsFindingsAndExitsWithTheInvalidManifestCode(t *testing.T) {
	var calls []judgedCall
	findings := []validation.Finding{{Rule: "R7", File: "daidalos.jsonc", Field: "check[a].expect.violation.violates", Message: "names no property"}}

	code, stdout, stderr := runCheck(judgeReturning(judgedRun{reading: readFrom(validation.ManifestFile), findings: findings}, nil, &calls), "*")

	require.Equal(t, int(execution.ExitInvalidManifest), code)
	require.Equal(t, "daidalos.jsonc: R7 check[a].expect.violation.violates: names no property\n", stdout)
	require.Equal(t, "daidalos: error: daidalos.jsonc is invalid: 1 finding\n", stderr)
}

func TestCheckPrintsTheWarningsOnStderrAndKeepsTheExitStatusOfAPassingRun(t *testing.T) {
	var calls []judgedCall
	r := judgedRun{reading: readFrom(validation.ManifestFile, ignoredKey), record: recordOf(evidencev0.Verdict_VERDICT_PASS), recordPath: judging.RecordFile}

	code, stdout, stderr := runCheck(judgeReturning(r, nil, &calls), "*")

	require.Equal(t, 0, code, stderr)
	var want bytes.Buffer
	require.NoError(t, judging.WriteSummary(&want, r.record, judging.RecordFile))
	require.Equal(t, want.String(), stdout, "the warnings are not part of the summary")
	require.Equal(t, ignoredKeyLine, stderr)
}

func TestCheckPrintsTheWarningsBeforeTheErrorOfAFailedRun(t *testing.T) {
	var calls []judgedCall
	r := judgedRun{reading: readFrom(validation.ManifestFile, ignoredKey), record: recordOf(evidencev0.Verdict_VERDICT_FAIL), recordPath: judging.RecordFile}

	code, _, stderr := runCheck(judgeReturning(r, nil, &calls), "*")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code)
	require.Equal(t, ignoredKeyLine+"daidalos: error: the judged run failed: 1 of 1 checks did not pass\n", stderr)
}

func TestCheckPrintsTheWarningsOfAnInvalidModelAndExitsWithTheInvalidManifestCode(t *testing.T) {
	var calls []judgedCall
	findings := []validation.Finding{{Rule: "R7", File: "daidalos.jsonc", Field: "check[a].expect.violation.violates", Message: "names no property"}}

	code, stdout, stderr := runCheck(judgeReturning(judgedRun{reading: readFrom(validation.ManifestFile, ignoredKey), findings: findings}, nil, &calls), "*")

	require.Equal(t, int(execution.ExitInvalidManifest), code)
	require.Equal(t, "daidalos.jsonc: R7 check[a].expect.violation.violates: names no property\n", stdout)
	require.Equal(t, ignoredKeyLine+"daidalos: error: daidalos.jsonc is invalid: 1 finding\n", stderr)
}

func TestCheckPrintsTheWarningsOfARunThatSelectedNoCheck(t *testing.T) {
	var calls []judgedCall
	unmatched := &selection.UnmatchedError{Patterns: []string{"counter.mutx"}}

	code, _, stderr := runCheck(judgeReturning(judgedRun{reading: readFrom(validation.ManifestFile, ignoredKey)}, unmatched, &calls), "counter.mutx")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code)
	require.True(t, strings.HasPrefix(stderr, ignoredKeyLine), stderr)
}

func TestAnInterruptedCheckEndsWith128PlusTheSignalNumber(t *testing.T) {
	var calls []judgedCall

	code, stdout, stderr := runCheck(judgeReturning(judgedRun{}, &judging.InterruptedError{Signal: syscall.SIGTERM}, &calls), "*")

	require.Equal(t, 128+int(syscall.SIGTERM), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: the judged run was interrupted by signal 15 (terminated); no record was written\n", stderr)
}

func TestCheckWithoutAPatternIsAUsageError(t *testing.T) {
	var calls []judgedCall

	code, _, stderr := runCheck(judgeReturning(judgedRun{}, nil, &calls))

	require.Equal(t, int(execution.ExitUsage), code)
	require.Contains(t, stderr, "expected \"<pattern> ...\"")
	require.Empty(t, calls)
}

func TestCheckThatCannotRunAToolExitsWithTheRunFailedCode(t *testing.T) {
	var calls []judgedCall

	code, _, stderr := runCheck(judgeReturning(judgedRun{}, errors.New("reading the pins: permission denied"), &calls), "*")

	require.Equal(t, int(execution.ExitRunFailed), code)
	require.Equal(t, "daidalos: error: reading the pins: permission denied\n", stderr)
}

func TestTheRecordGoesUnderTheScratchDirectoryOrWhereTheCallerNamesItInsideTheMount(t *testing.T) {
	m := workingModel{workDir: "/work/model", mount: "/work"}

	path, shown, err := recordPathIn(m, "")
	require.NoError(t, err)
	require.Equal(t, "/work/model/.build/run-record.json", path)
	require.Equal(t, ".build/run-record.json", shown)

	path, shown, err = recordPathIn(m, "../records/counter.json")
	require.NoError(t, err)
	require.Equal(t, "/work/records/counter.json", path)
	require.Equal(t, "../records/counter.json", shown)

	_, _, err = recordPathIn(m, "/tmp/record.json")
	require.Equal(t, execution.ExitUsage, execution.ExitCodeOf(err))
	require.EqualError(t, err, "/tmp/record.json lies outside the mount /work, so the record would be lost with the container; name a path inside it")
}

func TestTheRelayPassesSignalsToTheToolAndRemembersTheFirst(t *testing.T) {
	from := make(chan os.Signal, 2)
	relay := relayInterruption(from)
	defer relay.stop()

	_, received := relay.received()
	require.False(t, received)
	from <- syscall.SIGINT
	from <- syscall.SIGTERM

	require.Equal(t, os.Signal(syscall.SIGINT), <-relay.signals)
	require.Equal(t, os.Signal(syscall.SIGTERM), <-relay.signals)
	require.Eventually(t, func() bool {
		sig, ok := relay.received()
		return ok && sig == syscall.SIGINT
	}, time.Second, time.Millisecond)
}

func TestTheHelpOfCheckNamesItsExitCodes(t *testing.T) {
	var calls []judgedCall

	code, stdout, _ := runCheck(judgeReturning(judgedRun{}, nil, &calls), "--help")

	require.Equal(t, 0, code)
	help := strings.Join(strings.Fields(stdout), " ")
	require.Contains(t, help, "an invalid one exits 67")
	require.Contains(t, help, "The run exits 69, judged run failed, when any selected check is not pass or a pattern selects no check.")
	require.Empty(t, calls)
}
