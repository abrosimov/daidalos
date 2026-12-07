//go:build image

package imagetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func judgedFixture(t *testing.T, name string) string {
	t.Helper()
	return modelCopy(t, filepath.Join("testdata", "judged", name))
}

// judge runs check in the model directory and requires that nothing outside
// .build/ changed (INV-00011).
func judge(t *testing.T, model string, patterns ...string) (string, int) {
	t.Helper()
	before := snapshot(t, model)
	started := time.Now()

	out, code := runMounted(t, model, "/model", "/model", nil, append([]string{"check"}, patterns...))

	t.Logf("check %s took %s", strings.Join(patterns, " "), time.Since(started).Round(time.Second))
	require.Equal(t, before, snapshot(t, model), "a judged run changes nothing outside %s/", execution.ScratchDir)
	return out, code
}

func recordBytes(t *testing.T, model string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(model, filepath.FromSlash(judging.RecordFile)))
	require.NoError(t, err)
	return data
}

func readRecord(t *testing.T, model string) *evidencev0.RunRecord {
	t.Helper()
	var r evidencev0.RunRecord
	require.NoError(t, protojson.Unmarshal(recordBytes(t, model), &r))
	return &r
}

func onlyCheck(t *testing.T, r *evidencev0.RunRecord) *evidencev0.CheckResult {
	t.Helper()
	require.Len(t, r.GetCheck(), 1)
	return r.GetCheck()[0]
}

// ariadne-kadmou[two-judged-runs-of-the-template-give-identical-records|tests|kadmos://oikos/scenarios/2026/11/SC-00034-two-judged-runs-of-the-template-give-identical-records.md]
// ariadne-kadmou[template-judged-twice-gives-byte-identical-records|tests|kadmos://oikos/invariants/2026/10/INV-00018-two-judged-runs-give-byte-identical-records.md#Statement]
// ariadne-kadmou[template-validates-and-every-check-passes|tests|kadmos://oikos/requirements/2026/10/REQ-00023-ship-a-template-model-directory.md]
func TestEveryCheckOfTheTemplatePassesAndTwoJudgedRunsGiveByteIdenticalRecords(t *testing.T) {
	first := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	second := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	out, code := validateModel(t, first)
	require.Equal(t, 0, code, out)
	require.Empty(t, out, "the template validates with no finding")

	out, code = judge(t, first, "*")

	require.Equal(t, 0, code, out)
	r := readRecord(t, first)
	require.Len(t, r.GetCheck(), 21)
	for _, c := range r.GetCheck() {
		require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict(), "%s: %s", c.GetId(), c.GetReason())
		want := evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE
		if c.GetExpected().GetViolation() != nil {
			want = evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED
		}
		require.Equal(t, want, c.GetKept().GetOutcome(), c.GetId())
	}
	require.True(t, r.GetSucceeded())
	require.Contains(t, out, "21 checks: 21 pass, 0 fail, 0 inconclusive. The record is .build/run-record.json.\n")
	t.Logf("the record, %d bytes:\n%s", len(recordBytes(t, first)), recordBytes(t, first))

	out, code = judge(t, second, "*")

	require.Equal(t, 0, code, out)
	require.Equal(t, string(recordBytes(t, first)), string(recordBytes(t, second)))
	require.NotContains(t, string(recordBytes(t, first)), "/model")
}

// ariadne-kadmou[contrast-whose-violation-disappears-fails|tests|kadmos://oikos/scenarios/2026/11/SC-00033-a-contrast-whose-violation-disappears-fails.md]
func TestAContrastWhoseViolationDisappearsFails(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	cfg := filepath.Join(model, "Counter_nolock.cfg")
	data, err := os.ReadFile(cfg)
	require.NoError(t, err)
	require.Contains(t, string(data), "UseLock = FALSE")
	require.NoError(t, os.WriteFile(cfg, []byte(strings.Replace(string(data), "UseLock = FALSE", "UseLock = TRUE", 1)), 0o644))

	out, code := judge(t, model, "counter.mutex.no-lock")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	require.Contains(t, out, "counter.mutex.no-lock  FAIL     exhaustive: every reachable state of Counter_nolock.cfg (136 distinct states, depth 19)  expected a violation of MutualExclusion; none occurred\n")
	require.Contains(t, out, "daidalos: error: the judged run failed: 1 of 1 checks did not pass\n")
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, "expected a violation of MutualExclusion; none occurred", c.GetReason())
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS, c.GetObserved().GetOutcomeClass())
}

// ariadne-kadmou[violation-among-two-listed-invariants-is-not-named|tests|kadmos://oikos/scenarios/2026/11/SC-00031-a-violation-among-two-listed-invariants-is-not-named.md]
func TestAViolationAmongTwoListedInvariantsIsNotNamed(t *testing.T) {
	model := judgedFixture(t, "apalache-two-invariants")

	out, code := judgeWriting(t, model, []string{judging.KeptDir, judging.KeptPath("kernel.store")}, "kernel.store")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, c.GetObserved().GetOutcomeClass())
	require.Empty(t, c.GetObserved().GetNamed())
	require.Equal(t, "expected HOLDS; observed INVARIANT_VIOLATED of one of Ranges and Filled, which the report does not name; its trace was written to counterexamples/kernel.store.json", c.GetReason())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_RECORDED, c.GetKept().GetOutcome())
}

// ariadne-kadmou[unproved-step-fails-the-judged-proof-check|tests|kadmos://oikos/scenarios/2026/11/SC-00032-an-unproved-step-fails-the-judged-proof-check.md]
func TestAnUnprovedStepFailsTheJudgedProofCheck(t *testing.T) {
	model := judgedFixture(t, "unproved-step")

	out, code := judge(t, model, "fails.proof")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, c.GetObserved().GetOutcomeClass())
	require.Contains(t, c.GetObserved().GetMessage(), "File \"./Fails.tla\", line 9, characters 3-9:\nCould not prove or check:")
}

// ariadne-kadmou[holds-check-over-no-state-fails|tests|kadmos://oikos/scenarios/2026/11/SC-00035-a-holds-check-over-no-state-fails.md]
func TestAHoldsCheckOverNoStateFails(t *testing.T) {
	model := judgedFixture(t, "no-initial-state")

	out, code := judge(t, model, "empty.holds")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, "no state was distinguished", c.GetReason())
	require.True(t, proto.Equal(&evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: 0}}, c.GetObserved().GetExit()), "TLC's own exit status was 0")
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS, c.GetObserved().GetOutcomeClass())
	require.Equal(t, uint64(0), c.GetObserved().GetCounts().GetDistinctStates())
}

func TestAHeldModelsChecksRunAndAreJudgedAsAnActiveModelsAndEveryResultReadsAsHeld(t *testing.T) {
	active := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	held := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_HELD)

	activeOut, activeCode := judge(t, active, "counter.mutex", "counter.mutex.no-lock")
	heldOut, heldCode := judge(t, held, "counter.mutex", "counter.mutex.no-lock")

	require.Equal(t, 0, activeCode, activeOut)
	require.Equal(t, 0, heldCode, heldOut)
	require.Contains(t, heldOut, heldStatusLine+"\n")
	require.Contains(t, heldOut, "counter.mutex          PASS (held)")
	require.Contains(t, heldOut, "2 checks: 2 pass, 0 fail, 0 inconclusive, for a held model.")
	a, h := readRecord(t, active), readRecord(t, held)
	require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_HELD, h.GetModelStatus())
	h.ModelStatus = modelv0.ModelStatus_MODEL_STATUS_ACTIVE
	require.Len(t, h.GetSource(), len(a.GetSource()))
	for i, s := range h.GetSource() {
		if s.GetPath() == "manifest.txtpb" {
			require.NotEqual(t, a.GetSource()[i].GetSha256(), s.GetSha256(), "the two manifests differ in their status")
			s.Sha256 = a.GetSource()[i].GetSha256()
		}
	}
	require.True(t, proto.Equal(a, h), "the held record differs from the active one only in the model's status and the digest of the manifest that declares it")
}

func TestAPatternThatSelectsNoCheckFailsTheRunAndRunsNothing(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)

	out, code := judge(t, model, "counter.mutex", "counter.nothing*")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	require.Contains(t, out, "daidalos: error: the pattern counter.nothing* matches no check of the manifest, so nothing was run and no record was written\n")
	require.NoFileExists(t, filepath.Join(model, filepath.FromSlash(judging.RecordFile)))
	require.NoDirExists(t, filepath.Join(model, execution.ScratchDir, "checks"))
}

func TestAJudgedRunOfAnInvalidModelReportsItsFindingsAndRunsNothing(t *testing.T) {
	model := modelCopy(t, validationFixture(t, "expected-violation-without-property"))

	out, code := judge(t, model, "*")

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Contains(t, out, "R7 check[counter.mutex.no-lock].expect.violation.violates")
	require.NoDirExists(t, filepath.Join(model, execution.ScratchDir, "checks"))
}
