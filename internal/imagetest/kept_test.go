//go:build image

package imagetest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/protocolbuffers/txtpbfmt/parser"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const (
	templateContrast = "counter.mutex.no-lock"
	templateWitness  = "counter.done.reachable"
)

// judgeWriting runs check in the model directory and requires that outside
// .build/ exactly the given paths were created or changed, and none deleted.
func judgeWriting(t *testing.T, model string, written []string, args ...string) (string, int) {
	t.Helper()
	before := snapshot(t, model)
	started := time.Now()

	out, code := runMounted(t, model, "/model", "/model", nil, append([]string{"check"}, args...))

	t.Logf("check %s took %s", strings.Join(args, " "), time.Since(started).Round(time.Second))
	after := snapshot(t, model)
	var changed []string
	for name, entry := range after {
		if before[name] != entry {
			changed = append(changed, filepath.ToSlash(name))
		}
	}
	for name := range before {
		_, kept := after[name]
		require.True(t, kept, "%s was deleted", name)
	}
	require.ElementsMatch(t, written, changed, "the files the judged run wrote outside %s/", execution.ScratchDir)
	return out, code
}

func keptPath(model, id string) string {
	return filepath.Join(model, filepath.FromSlash(judging.KeptPath(id)))
}

// keptFilesOf is the two files a run writes for a check's counterexample: the
// counterexample and the native document it is derived from (D-087).
func keptFilesOf(t *testing.T, id string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(templateDir(t), "manifest.txtpb"))
	require.NoError(t, err)
	var m modelv0.Manifest
	require.NoError(t, prototext.Unmarshal(data, &m))
	return []string{judging.KeptPath(id), judging.NativePath(manifestCheck(t, &m, id))}
}

func readKeptFile(t *testing.T, model, id string) *evidencev0.Counterexample {
	t.Helper()
	data, err := os.ReadFile(keptPath(model, id))
	require.NoError(t, err)
	var cx evidencev0.Counterexample
	require.NoError(t, protojson.Unmarshal(data, &cx))
	return &cx
}

func replaceIn(t *testing.T, path, old, replacement string) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), old)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(data), old, replacement, 1)), 0o644))
}

// rewriteManifest changes the manifest and writes it as an author commits it:
// the schema header, laid out by txtpbfmt.
func rewriteManifest(t *testing.T, model string, change func(*modelv0.Manifest)) {
	t.Helper()
	path := filepath.Join(model, "manifest.txtpb")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var m modelv0.Manifest
	require.NoError(t, prototext.Unmarshal(data, &m))
	change(&m)
	body, err := prototext.Marshal(&m)
	require.NoError(t, err)
	formatted, err := parser.Format(append([]byte("# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\n"), body...))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, formatted, 0o644))
}

func manifestCheck(t *testing.T, m *modelv0.Manifest, id string) *modelv0.Check {
	t.Helper()
	for _, c := range m.GetChecks() {
		if c.GetId() == id {
			return c
		}
	}
	require.Failf(t, "no check", "%s", id)
	return nil
}

func resultFor(t *testing.T, r *evidencev0.RunRecord, id string) *evidencev0.CheckResult {
	t.Helper()
	for _, c := range r.GetCheck() {
		if c.GetId() == id {
			return c
		}
	}
	require.Failf(t, "no result", "%s", id)
	return nil
}

// ariadne-kadmou[kept-counterexample-matches-also-re-serialised|tests|kadmos://oikos/requirements/2026/11/REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally.md]
func TestTheTemplatesContrastMatchesItsKeptCounterexampleAndTheSameFileReSerialised(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)

	out, code := judge(t, model, templateContrast)

	require.Equal(t, 0, code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome())
	digest := readKeptFile(t, model, templateContrast).GetTraceSha256()
	require.Equal(t, digest, c.GetKept().GetKeptTraceSha256())
	require.Equal(t, digest, c.GetKept().GetProducedTraceSha256())

	original, err := os.ReadFile(keptPath(model, templateContrast))
	require.NoError(t, err)
	dec := json.NewDecoder(bytes.NewReader(original))
	dec.UseNumber()
	var doc any
	require.NoError(t, dec.Decode(&doc))
	reserialised, err := json.MarshalIndent(doc, "", "\t")
	require.NoError(t, err)
	require.NotEqual(t, string(original), string(reserialised), "other whitespace and key order")
	require.NoError(t, os.WriteFile(keptPath(model, templateContrast), reserialised, 0o644))

	out, code = judge(t, model, templateContrast)

	require.Equal(t, 0, code, out)
	c = onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome(), "the comparison is structural")
}

// lengthenContrastTrace changes MutualExclusion so that its violation needs
// one process to have written: the shortest counterexample gains one state.
func lengthenContrastTrace(t *testing.T, model string) {
	t.Helper()
	replaceIn(t, filepath.Join(model, "Counter.tla"),
		`pc[p] \in CriticalSection /\ pc[q] \in CriticalSection => p = q`,
		`pc[p] \in CriticalSection /\ pc[q] = "Write" => p = q`)
}

// ariadne-kadmou[lengthened-trace-fails-against-its-kept-counterexample|tests|kadmos://oikos/scenarios/2026/11/SC-00036-a-lengthened-trace-fails-against-its-kept-counterexample.md]
func TestALengthenedTraceFailsAgainstItsKeptCounterexample(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	lengthenContrastTrace(t, model)

	out, code := judge(t, model, templateContrast)

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.True(t, strings.HasPrefix(c.GetReason(), "kept counterexample differs: "), c.GetReason())
	require.Contains(t, c.GetReason(), "trace length 6, kept 5")
	require.Contains(t, c.GetReason(), "first differing state ")
	require.Contains(t, out, templateContrast+"  FAIL     kept counterexample differs: ")
	k := c.GetKept()
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED, k.GetOutcome())
	require.Contains(t, k.GetDifferingKeyField(), evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_TRACE_LENGTH)
	require.Equal(t, readKeptFile(t, model, templateContrast).GetTraceSha256(), k.GetKeptTraceSha256())
	require.NotEqual(t, k.GetKeptTraceSha256(), k.GetProducedTraceSha256())
	t.Logf("reason: %s", c.GetReason())
}

// ariadne-kadmou[update-kept-rewrites-only-the-selected-checks|tests|kadmos://oikos/requirements/2026/11/REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally.md]
func TestTheUpdateRequestRewritesTheSelectedChecksKeptCounterexampleAndNoOther(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	lengthenContrastTrace(t, model)

	out, code := judgeWriting(t, model, keptFilesOf(t, templateContrast), "--update-kept", templateContrast)

	require.Equal(t, 0, code, out)
	r := readRecord(t, model)
	require.True(t, r.GetSelection().GetUpdateKept())
	c := onlyCheck(t, r)
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_REWRITTEN, c.GetKept().GetOutcome())
	require.Equal(t, uint32(6), readKeptFile(t, model, templateContrast).GetKey().GetTraceLength())

	out, code = judge(t, model, templateContrast, templateWitness)

	require.Equal(t, 0, code, out)
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, resultFor(t, readRecord(t, model), templateContrast).GetKept().GetOutcome())
}

// ariadne-kadmou[witness-without-a-kept-counterexample-fails|tests|kadmos://oikos/scenarios/2026/11/SC-00038-a-witness-without-a-kept-counterexample-fails.md]
func TestAWitnessWithoutAKeptCounterexampleFailsAndTheUpdateRequestWritesIt(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	require.NoError(t, os.Remove(keptPath(model, templateWitness)))

	out, code := judge(t, model, templateWitness)

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.True(t, strings.HasPrefix(c.GetReason(), "no kept counterexample"), c.GetReason())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING, c.GetKept().GetOutcome())
	require.NoFileExists(t, keptPath(model, templateWitness))

	out, code = judgeWriting(t, model, keptFilesOf(t, templateWitness), "--update-kept", templateWitness)

	require.Equal(t, 0, code, out)
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_REWRITTEN, onlyCheck(t, readRecord(t, model)).GetKept().GetOutcome())

	out, code = judge(t, model, templateWitness)

	require.Equal(t, 0, code, out)
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, onlyCheck(t, readRecord(t, model)).GetKept().GetOutcome())
}

func breakTheLockOfTheHoldingCheck(t *testing.T, model string) {
	t.Helper()
	replaceIn(t, filepath.Join(model, "Counter.cfg"), "UseLock = TRUE", "UseLock = FALSE")
}

func requireOrphanBlocksTheNextRun(t *testing.T, model string) {
	t.Helper()
	out, code := validateModel(t, model)
	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Contains(t, out, "counterexamples/counter.mutex.json: R24: orphan: check counter.mutex expects a holding outcome")

	out, code = judge(t, model, "*")
	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Contains(t, out, "counterexamples/counter.mutex.json: R24: orphan: ")
	require.Contains(t, out, "daidalos: error: manifest.txtpb is invalid: 1 finding\n")
}

// ariadne-kadmou[unexpected-violation-leaves-an-orphan-that-blocks-the-next-run|tests|kadmos://oikos/scenarios/2026/11/SC-00037-an-unexpected-violation-leaves-an-orphan-that-blocks-the-next-run.md]
func TestAnUnexpectedViolationLeavesAnOrphanThatBlocksTheNextRun(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	breakTheLockOfTheHoldingCheck(t, model)

	out, code := judgeWriting(t, model, keptFilesOf(t, "counter.mutex"), "*")

	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	require.Contains(t, out, "19 checks: 18 pass, 1 fail, 0 inconclusive. The record is .build/run-record.json.\n")
	r := readRecord(t, model)
	c := resultFor(t, r, "counter.mutex")
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, "expected HOLDS; observed INVARIANT_VIOLATED naming MutualExclusion; its trace was written to counterexamples/counter.mutex.json", c.GetReason())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_RECORDED, c.GetKept().GetOutcome())
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, resultFor(t, r, templateContrast).GetVerdict(), "the contrast still passes")
	recorded := readKeptFile(t, model, "counter.mutex")
	require.Equal(t, modelv0.HoldingClass_HOLDING_CLASS_HOLDS, recorded.GetExpected().GetHolding())
	require.Equal(t, c.GetKept().GetProducedTraceSha256(), recorded.GetTraceSha256())

	requireOrphanBlocksTheNextRun(t, model)
}

// orphanedTemplate is the template after a judged run of counter.mutex with
// the lock broken: its trace is kept, and no check owns the file.
func orphanedTemplate(t *testing.T) string {
	t.Helper()
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	breakTheLockOfTheHoldingCheck(t, model)
	out, code := judgeWriting(t, model, keptFilesOf(t, "counter.mutex"), "counter.mutex")
	require.Equal(t, int(execution.ExitJudgedRunFailed), code, out)
	requireOrphanBlocksTheNextRun(t, model)
	return model
}

// ariadne-kadmou[orphan-owned-as-a-finding-passes|tests|kadmos://oikos/requirements/2026/11/REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally.md]
func TestAnOrphanOwnedByTheCheckAsAFindingPassesAgainstTheKeptFile(t *testing.T) {
	model := orphanedTemplate(t)
	rewriteManifest(t, model, func(m *modelv0.Manifest) {
		c := manifestCheck(t, m, "counter.mutex")
		c.Expect = &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Violation{Violation: &modelv0.Violation{
			Class:    modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED,
			Violates: "MutualExclusion",
			Kind:     modelv0.Kind_KIND_FINDING,
		}}}
		c.Constructs = nil
		c.Notes = []string{"https://example.invalid/counter/problem-cards/lost-update"}
	})

	out, code := validateModel(t, model)
	require.Equal(t, 0, code, out)
	require.Empty(t, out)

	out, code = judge(t, model, "counter.mutex")

	require.Equal(t, 0, code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome())
}

// ariadne-kadmou[orphan-deleted-after-repair-passes|tests|kadmos://oikos/requirements/2026/11/REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally.md]
func TestAnOrphanDeletedAfterTheModelIsRepairedLeavesNoFindingAndTheCheckPasses(t *testing.T) {
	model := orphanedTemplate(t)
	replaceIn(t, filepath.Join(model, "Counter.cfg"), "UseLock = FALSE", "UseLock = TRUE")
	for _, name := range keptFilesOf(t, "counter.mutex") {
		require.NoError(t, os.Remove(filepath.Join(model, filepath.FromSlash(name))))
	}

	out, code := validateModel(t, model)
	require.Equal(t, 0, code, out)

	out, code = judge(t, model, "counter.mutex")

	require.Equal(t, 0, code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, c.GetKept().GetOutcome())
}
