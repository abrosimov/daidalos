package judging

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/jsonform"
	"github.com/abrosimov/daidalos/internal/outcome"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/traceconv"
)

const (
	contrast         = "counter.mutex.no-lock"
	witness          = "counter.done.reachable"
	apalacheContrast = "counter.apalache.mutex.no-lock"
)

func judgeDir(t *testing.T, dir string, m *modelv0.Manifest, captures map[string]replay, update bool, texts ...string) *evidencev0.RunRecord {
	t.Helper()
	tools := &fakeTools{t: t, captures: captures}
	r, err := Run(Request{Model: Model{Name: "Counter", Manifest: m, ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, texts...),
		Image: testImage(t), Start: tools.start, UpdateKept: update})
	require.NoError(t, err)
	return r
}

func capturesWith(overrides map[string]replay) map[string]replay {
	out := maps.Clone(templateCaptures)
	maps.Copy(out, overrides)
	return out
}

// modelFiles is every file of the model directory outside its scratch, by
// its slash path, with its content.
func modelFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if rel == execution.ScratchDir {
			return fs.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	}))
	return files
}

func keptFile(t *testing.T, dir, id string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(KeptPath(id))))
	require.NoError(t, err)
	return data
}

func readKept(t *testing.T, dir, id string) *evidencev0.Counterexample {
	t.Helper()
	var cx evidencev0.Counterexample
	require.NoError(t, protojson.Unmarshal(keptFile(t, dir, id), &cx))
	return &cx
}

func writeKept(t *testing.T, dir, id string, cx *evidencev0.Counterexample) {
	t.Helper()
	data, err := jsonform.Stable(cx)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(KeptPath(id))), data, 0o644))
}

// editKept changes a kept file and gives it the digest of its edited trace,
// so that only the edit can make it differ. An edit that changes the trace
// needs editNative, or the native document no longer gives it.
func editKept(t *testing.T, dir, id string, edit func(*evidencev0.Counterexample)) {
	t.Helper()
	cx := readKept(t, dir, id)
	edit(cx)
	digest, err := canon.TraceSHA256(cx.GetTrace())
	require.NoError(t, err)
	cx.TraceSha256 = digest
	writeKept(t, dir, id, cx)
}

// editNative changes the native document of a kept file and derives the file's
// trace from it again, as a run that reported that document would have.
func editNative(t *testing.T, dir, id string, edit func(document string) string) {
	t.Helper()
	before := string(readNative(t, dir, id))
	document := edit(before)
	require.NotEqual(t, before, document)
	writeNative(t, dir, id, []byte(document))
	cx := readKept(t, dir, id)
	trace, err := outcome.TLCTrace([]byte(document))
	if cx.GetNative().GetFormat() == evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF {
		trace, err = traceconv.FromITF([]byte(document))
	}
	require.NoError(t, err)
	cx.Trace, err = canon.Written(trace)
	require.NoError(t, err)
	cx.TraceSha256, err = canon.TraceSHA256(trace)
	require.NoError(t, err)
	cx.Native.Sha256 = fmt.Sprintf("%x", sha256.Sum256([]byte(document)))
	writeKept(t, dir, id, cx)
}

// ariadne-kadmou[kept-counterexample-must-match-the-run-structurally|tests|kadmos://oikos/invariants/2026/11/INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten.md#Statement]
func TestAnExpectedViolationPassesOnlyAgainstAKeptCounterexampleThatIsStructurallyEqual(t *testing.T) {
	tests := []struct {
		name         string
		id           string
		prepare      func(t *testing.T, dir string)
		outcome      evidencev0.KeptOutcome
		reason       string
		fields       []evidencev0.RegressionKeyField
		firstDiffers *uint32
	}{
		{name: "equal", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, reason: reasonMatches},
		{name: "re-serialised with other whitespace and key order", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, reason: reasonMatches,
			prepare: func(t *testing.T, dir string) {
				original := keptFile(t, dir, contrast)
				dec := json.NewDecoder(bytes.NewReader(original))
				dec.UseNumber()
				var doc any
				require.NoError(t, dec.Decode(&doc))
				reserialised, err := json.MarshalIndent(doc, "", "\t")
				require.NoError(t, err)
				require.NotEqual(t, string(original), string(reserialised))
				require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(KeptPath(contrast))), reserialised, 0o644))
			}},
		{name: "meta and action locations differ", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, reason: reasonMatches,
			prepare: func(t *testing.T, dir string) {
				editKept(t, dir, contrast, func(cx *evidencev0.Counterexample) {
					cx.Trace.Meta.Description = "moved by an unrelated edit"
					cx.Trace.State[1].Action.Location.BeginLine += 100
					cx.Provenance.ImageVersion = "0.0.0-dev.other"
				})
			}},
		{name: "missing", id: witness, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING,
			reason: "no kept counterexample at counterexamples/counter.done.reachable.json; --update-kept writes it from this run",
			prepare: func(t *testing.T, dir string) {
				require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(KeptPath(witness)))))
			}},
		{name: "a key field differs", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: state counts 17 generated, 13 distinct, depth 5, kept 17 generated, 37 distinct, depth 5",
			fields: []evidencev0.RegressionKeyField{evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_COUNTS},
			prepare: func(t *testing.T, dir string) {
				editKept(t, dir, contrast, func(cx *evidencev0.Counterexample) { cx.Key.Counts.DistinctStates = proto.Uint64(37) })
			}},
		{name: "a state differs", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: first differing state 3", firstDiffers: proto.Uint32(3),
			prepare: func(t *testing.T, dir string) {
				editNative(t, dir, contrast, func(document string) string {
					third := strings.Index(document, "\n3: <")
					return document[:third] + strings.Replace(document[third:], "counter = 0", "counter = 99", 1)
				})
			}},
		{name: "the run's trace is one state longer", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: trace length 5, kept 4; first differing state 5, which the kept trace does not have",
			fields: []evidencev0.RegressionKeyField{evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_TRACE_LENGTH},
			prepare: func(t *testing.T, dir string) {
				editNative(t, dir, contrast, func(document string) string {
					last := strings.LastIndex(document[:strings.Index(document, "\n5: <")], "@!@!@STARTMSG 2217")
					end := "@!@!@ENDMSG 2217 @!@!@\n"
					return document[:last] + document[last+strings.Index(document[last:], end)+len(end):]
				})
				editKept(t, dir, contrast, func(cx *evidencev0.Counterexample) { cx.Key.TraceLength-- })
			}},
		{name: "a file whose digest is not its trace's", id: contrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: counterexamples/counter.mutex.no-lock.json is not a counterexample the tool wrote: its trace_sha256 ",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, contrast)
				cx.Trace.State[2].Variable["counter"] = canon.Int(99)
				writeKept(t, dir, contrast, cx)
			}},
		{name: "an Apalache trace that differs is not compared", id: apalacheContrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, reason: reasonMatches,
			prepare: func(t *testing.T, dir string) {
				editNative(t, dir, apalacheContrast, func(document string) string {
					return strings.Replace(document, `"Loop"`, `"Elsewhere"`, 1)
				})
				editKept(t, dir, apalacheContrast, func(cx *evidencev0.Counterexample) {
					cx.Key.Counts = &evidencev0.StateCounts{StatesGenerated: proto.Uint64(1)}
				})
			}},
		{name: "an Apalache key that differs in length", id: apalacheContrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: trace length 5, kept 6",
			fields: []evidencev0.RegressionKeyField{evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_TRACE_LENGTH},
			prepare: func(t *testing.T, dir string) {
				editKept(t, dir, apalacheContrast, func(cx *evidencev0.Counterexample) { cx.Key.TraceLength++ })
			}},
		{name: "an Apalache key that names another property", id: apalacheContrast, outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED,
			reason: "kept counterexample differs: violated properties MutualExclusion, kept TypeOK",
			fields: []evidencev0.RegressionKeyField{evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_VIOLATED},
			prepare: func(t *testing.T, dir string) {
				editKept(t, dir, apalacheContrast, func(cx *evidencev0.Counterexample) { cx.Key.Violated = []string{"TypeOK"} })
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := keptTemplateCopy(t)
			if tt.prepare != nil {
				tt.prepare(t, dir)
			}
			before := modelFiles(t, dir)

			c := resultOf(t, judgeDir(t, dir, templateManifest(t), templateCaptures, false, tt.id), tt.id)

			k := c.GetKept()
			require.Equal(t, tt.outcome, k.GetOutcome())
			require.Contains(t, c.GetReason(), tt.reason)
			require.Equal(t, tt.fields, k.GetDifferingKeyField())
			require.Equal(t, tt.firstDiffers, k.FirstDifferingState)
			if tt.outcome == evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING {
				require.Nil(t, k.GetKeptFile(), "no kept file was read")
			} else {
				read := &evidencev0.SourceFile{Path: KeptPath(tt.id), Sha256: fmt.Sprintf("%x", sha256.Sum256(keptFile(t, dir, tt.id)))}
				require.True(t, proto.Equal(read, k.GetKeptFile()), "the kept file the run read, refused or not: %v", k.GetKeptFile())
			}
			want := evidencev0.Verdict_VERDICT_FAIL
			if tt.outcome == evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED {
				want = evidencev0.Verdict_VERDICT_PASS
				require.Equal(t, reasonMatches, c.GetReason())
			}
			require.Equal(t, want, c.GetVerdict())
			require.Equal(t, before, modelFiles(t, dir), "a run without the update request writes no kept file")
		})
	}
}

func TestTheUpdateRequestMakesADifferingOrMissingKeptCounterexamplePass(t *testing.T) {
	dir := keptTemplateCopy(t)
	editKept(t, dir, contrast, func(cx *evidencev0.Counterexample) { cx.Key.TraceLength++ })
	require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(KeptPath(witness)))))

	r := judgeDir(t, dir, templateManifest(t), templateCaptures, true, contrast, witness)

	require.True(t, r.GetSelection().GetUpdateKept())
	require.True(t, r.GetSucceeded())
	for id, reason := range map[string]string{
		contrast: "outcome matches; the kept counterexample was rewritten from this run",
		witness:  "outcome matches; the kept counterexample was rewritten from this run; its vector was written to .build/vectors/counter.done.reachable.json",
	} {
		c := resultOf(t, r, id)
		require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict(), id)
		require.Equal(t, reason, c.GetReason(), id)
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_REWRITTEN, c.GetKept().GetOutcome(), id)
		require.Nil(t, c.GetKept().GetKeptFile(), "%s: the run wrote the kept file and read none", id)
	}

	again := judgeDir(t, dir, templateManifest(t), templateCaptures, false, contrast, witness)

	require.True(t, again.GetSucceeded())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, resultOf(t, again, witness).GetKept().GetOutcome())
}

func TestAKeptCounterexampleRecordsWhereItCameFromWhatWasDeclaredAndTheKey(t *testing.T) {
	dir := keptTemplateCopy(t)
	m := templateManifest(t)

	cx := readKept(t, dir, contrast)

	require.Equal(t, "daidalos.evidence.v0", cx.GetSchemaVersion())
	p := cx.GetProvenance()
	require.Equal(t, "Counter", p.GetModel())
	require.Equal(t, contrast, p.GetCheckId())
	require.Equal(t, "Counter_nolock.cfg", p.GetConfig())
	require.Equal(t, "Counter.tla", p.GetModule())
	var sources []string
	for _, s := range p.GetSource() {
		sources = append(sources, s.GetPath())
		require.Len(t, s.GetSha256(), 64)
	}
	require.Equal(t, []string{"ApaCounterMin.tla", "Counter.cfg", "Counter.tla", "Counter_done.cfg", "Counter_nolock.cfg", "Counter_proof.tla", "Counter_sim.cfg",
		"counter.qnt", "counterLock.cfg", "counterLock.tla", "counterLock_unfair.cfg"}, sources)
	require.Equal(t, "tla2tools", p.GetTool().GetName())
	require.Equal(t, "0.0.0-dev.test", p.GetImageVersion())
	require.True(t, proto.Equal(checkOf(t, m, contrast).GetExpect(), cx.GetExpected()))
	require.Equal(t, checkOf(t, m, contrast).GetClaim(), cx.GetClaim())
	require.True(t, proto.Equal(&evidencev0.RunOptions{Workers: 1, Fingerprint: proto.Uint32(1), CheckDeadlock: proto.Bool(true)}, cx.GetOptions()), "%v", cx.GetOptions())
	require.True(t, proto.Equal(&evidencev0.RegressionKey{
		ObservedClass: evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED,
		Violated:      []string{"MutualExclusion"},
		Counts:        &evidencev0.StateCounts{StatesGenerated: proto.Uint64(17), DistinctStates: proto.Uint64(13), Depth: proto.Uint32(5)},
		TraceLength:   5,
	}, cx.GetKey()), "%v", cx.GetKey())
	digest, err := canon.TraceSHA256(cx.GetTrace())
	require.NoError(t, err)
	require.Equal(t, digest, cx.GetTraceSha256())
	written, err := canon.Written(cx.GetTrace())
	require.NoError(t, err)
	require.True(t, proto.Equal(written, cx.GetTrace()), "the trace is kept in written form")
	laid, err := keptLayout(cx)
	require.NoError(t, err)
	require.Equal(t, string(laid), string(keptFile(t, dir, contrast)), "the file is in the kept layout")
	for i, state := range cx.GetTrace().GetState() {
		line, err := jsonform.Canonical(state)
		require.NoError(t, err)
		require.Contains(t, string(laid), "\n      "+string(line), "state %d is its canonical JSON on one line", i)
	}

	apalache := readKept(t, dir, apalacheContrast)
	require.Equal(t, "apalache", apalache.GetProvenance().GetTool().GetName())
	require.Empty(t, apalache.GetProvenance().GetConfig())
	require.True(t, proto.Equal(&evidencev0.RunOptions{CheckDeadlock: proto.Bool(true), Apalache: checkOf(t, m, apalacheContrast).GetApalache()}, apalache.GetOptions()))
	require.Equal(t, uint32(len(apalache.GetTrace().GetState())), apalache.GetKey().GetTraceLength())
}

// ariadne-kadmou[kept-counterexample-written-only-on-request-or-unexpected-violation|tests|kadmos://oikos/invariants/2026/11/INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation.md#Statement]
func TestAKeptCounterexampleIsWrittenOnlyOnTheUpdateRequestOrForAnUnexpectedViolation(t *testing.T) {
	differs := func(cx *evidencev0.Counterexample) { cx.Key.TraceLength++ }

	t.Run("a run without the request writes none, whatever the comparison finds", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		editKept(t, dir, contrast, differs)
		require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(KeptPath(witness)))))
		before := modelFiles(t, dir)

		r := judgeDir(t, dir, templateManifest(t), templateCaptures, false, "*")

		require.Equal(t, before, modelFiles(t, dir))
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED, resultOf(t, r, contrast).GetKept().GetOutcome())
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING, resultOf(t, r, witness).GetKept().GetOutcome())
	})
	t.Run("the request rewrites the selected checks whose outcome matched and nothing else", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		written := string(keptFile(t, dir, contrast))
		editKept(t, dir, contrast, differs)
		editKept(t, dir, witness, differs)
		before := modelFiles(t, dir)

		judgeDir(t, dir, templateManifest(t), templateCaptures, true, contrast)

		after := modelFiles(t, dir)
		require.Equal(t, written, after[KeptPath(contrast)], "rewritten from this run")
		require.Equal(t, before[nativeOf(t, contrast)], after[nativeOf(t, contrast)], "the capture's own document")
		before[KeptPath(contrast)] = written
		require.Equal(t, before, after, "no other kept file changes")
	})
	t.Run("the request rewrites nothing for a check whose outcome did not match", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		editKept(t, dir, contrast, differs)
		before := modelFiles(t, dir)

		r := judgeDir(t, dir, templateManifest(t), capturesWith(map[string]replay{contrast: {capture: "tlc-holds/captured/tool"}}), true, contrast)

		require.Equal(t, before, modelFiles(t, dir))
		c := resultOf(t, r, contrast)
		require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, c.GetKept().GetOutcome())
	})
	t.Run("a holding check that is violated writes its trace and fails", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		before := modelFiles(t, dir)

		r := judgeDir(t, dir, templateManifest(t), capturesWith(map[string]replay{"counter.mutex": templateCaptures[contrast]}), false, "*")

		c := resultOf(t, r, "counter.mutex")
		require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
		require.Equal(t, "expected HOLDS; observed INVARIANT_VIOLATED naming MutualExclusion; its trace was written to counterexamples/counter.mutex.json", c.GetReason())
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_RECORDED, c.GetKept().GetOutcome())
		require.Len(t, c.GetKept().GetProducedTraceSha256(), 64)
		after := modelFiles(t, dir)
		recorded := readKept(t, dir, "counter.mutex")
		require.Equal(t, modelv0.HoldingClass_HOLDING_CLASS_HOLDS, recorded.GetExpected().GetHolding(), "the file carries the holding outcome that was declared")
		require.Equal(t, []string{"MutualExclusion"}, recorded.GetKey().GetViolated())
		require.Equal(t, c.GetKept().GetProducedTraceSha256(), recorded.GetTraceSha256())
		require.NotEmpty(t, after[nativeOf(t, "counter.mutex")], "the native document is not lost with the scratch")
		delete(after, KeptPath("counter.mutex"))
		delete(after, nativeOf(t, "counter.mutex"))
		require.Equal(t, before, after, "the unexpected violation's two files are the ones written")
	})
}

// ariadne-kadmou[judged-run-writes-only-the-kept-counterexamples-it-may|tests|kadmos://oikos/invariants/2026/10/INV-00011-a-judged-run-writes-only-under-the-scratch-directory.md#Statement]
func TestOutsideTheScratchDirectoryAJudgedRunWritesOnlyTheKeptCounterexamplesItMay(t *testing.T) {
	dir := keptTemplateCopy(t)
	editKept(t, dir, contrast, func(cx *evidencev0.Counterexample) { cx.Key.TraceLength++ })
	before := modelFiles(t, dir)

	judgeDir(t, dir, templateManifest(t), capturesWith(map[string]replay{"counter.mutex": templateCaptures[contrast]}), true, "*")

	after := modelFiles(t, dir)
	var changed []string
	for name := range maps.Keys(after) {
		if before[name] != after[name] {
			changed = append(changed, name)
		}
	}
	require.ElementsMatch(t, []string{KeptPath("counter.mutex"), nativeOf(t, "counter.mutex"), KeptPath(contrast)}, changed)
	require.Len(t, after, len(before)+2, "nothing is deleted")
}

// ariadne-kadmou[every-expected-violation-keeps-its-counterexample|tests|kadmos://oikos/invariants/2026/11/INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared.md#Statement]
func TestEveryExpectedViolationWhateverItsKindKeepsItsCounterexampleAndNoHoldingCheckDoes(t *testing.T) {
	for _, kind := range []modelv0.Kind{modelv0.Kind_KIND_CONTRAST, modelv0.Kind_KIND_FINDING, modelv0.Kind_KIND_WITNESS, modelv0.Kind_KIND_PROBE} {
		t.Run(kind.String(), func(t *testing.T) {
			dir := templateCopy(t)
			m := templateManifest(t)
			checkOf(t, m, contrast).GetExpect().GetViolation().Kind = kind

			missing := resultOf(t, judgeDir(t, dir, m, templateCaptures, false, contrast), contrast)
			require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, missing.GetVerdict())
			require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING, missing.GetKept().GetOutcome())
			require.NoDirExists(t, filepath.Join(dir, KeptDir), "a missing file is not written without the request")

			judgeDir(t, dir, m, templateCaptures, true, contrast)
			matched := resultOf(t, judgeDir(t, dir, m, templateCaptures, false, contrast), contrast)
			require.Equal(t, evidencev0.Verdict_VERDICT_PASS, matched.GetVerdict())
			require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, matched.GetKept().GetOutcome())
		})
	}
	t.Run("holding checks", func(t *testing.T) {
		dir := templateCopy(t)

		r := judgeDir(t, dir, templateManifest(t), templateCaptures, true, "*")

		entries, err := os.ReadDir(filepath.Join(dir, KeptDir))
		require.NoError(t, err)
		var kept []string
		for _, e := range entries {
			kept = append(kept, e.Name())
		}
		require.Equal(t, []string{
			apalacheContrast + ".json", apalacheContrast + ".native.itf.json",
			witness + ".json", witness + ".native.tlc.txt",
			contrast + ".json", contrast + ".native.tlc.txt",
			"counter.quint.done.reachable.json", "counter.quint.done.reachable.native.itf.json",
			"counter.quint.mutex.no-lock.json", "counter.quint.mutex.no-lock.native.itf.json",
			"counter.quint.termination.unfair.json", "counter.quint.termination.unfair.native.tlc.txt",
		}, kept)
		for _, c := range r.GetCheck() {
			if c.GetExpected().GetViolation() == nil {
				require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, c.GetKept().GetOutcome(), c.GetId())
			}
		}
	})
}
