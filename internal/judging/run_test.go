package judging

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	vectorv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/vector/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/validation"
)

// replay is a captured run a fake tool plays back: its output, its exit and,
// for an Apalache counterexample, its ITF trace; replace edits the output.
type replay struct {
	capture string
	itf     string
	replace []string
}

// templateCaptures are captures of the template's checks from the pinned
// builds; counter.done.reachable has none of its own, so it plays the
// contrast's with the invariant renamed, and the TLC checks of the module
// generated from counter.qnt play those of Counter.tla, with the property
// renamed for the violation.
var templateCaptures = map[string]replay{
	"counter.parse":                    {capture: "sany-parses/captured/plain"},
	"counter.translation":              {capture: "pcal-current/captured/plain"},
	"counter.mutex":                    {capture: "tlc-holds/captured/tool"},
	"counter.mutex.no-lock":            {capture: "tlc-invariant-violated/captured/tool"},
	"counter.done.reachable":           {capture: "tlc-invariant-violated/captured/tool", replace: []string{"MutualExclusion", "NeverAllDone"}},
	"counter.mutex.simulate":           {capture: "tlc-simulate-holds/captured/tool"},
	"counter.apalache.typecheck":       {capture: "apalache-typechecks/captured/plain"},
	"counter.apalache.mutex":           {capture: "apalache-holds/captured/plain"},
	"counter.apalache.mutex.no-lock":   {capture: "apalache-invariant-violated/captured/plain", itf: "files/apalache-out/violation.itf.json"},
	"counter.apalache.write":           {capture: "apalache-test-holds/captured/plain"},
	"counter.proof":                    {capture: "tlapm-proved/captured/plain"},
	"counter.quint.typecheck":          {capture: "quint-typechecks/captured/plain"},
	"counter.quint.tests":              {capture: "quint-test-holds/captured/plain"},
	"counter.quint.mutex":              {capture: "quint-holds/captured/plain"},
	"counter.quint.mutex.no-lock":      {capture: "quint-invariant-violated/captured/plain", itf: "files/trace.itf.json"},
	"counter.quint.done.reachable":     {capture: "quint-simulate-invariant-violated/captured/plain", itf: "files/trace.itf.json"},
	"counter.quint.translation":        {capture: "quint-translation-current/captured/plain"},
	"counter.quint.termination":        {capture: "tlc-holds/captured/tool"},
	"counter.quint.termination.unfair": {capture: "tlc-property-violated-temporal/captured/tool", replace: []string{"Termination", "counterLock_counter_Termination"}},
}

type fakeTools struct {
	t        *testing.T
	captures map[string]replay
	started  []Invocation
	// before runs as a tool starts, in place of what the tool would do.
	before func(Invocation)
}

func (f *fakeTools) start(inv Invocation, out Output) (execution.Ended, error) {
	f.started = append(f.started, inv)
	if f.before != nil {
		f.before(inv)
	}
	r, ok := f.captures[inv.CheckID]
	if !ok {
		return execution.Ended{}, errors.New("no capture plays " + inv.CheckID)
	}
	dir := filepath.Join(repositoryRoot, "fixtures", filepath.FromSlash(r.capture))
	for name, to := range map[string]*os.File{stdoutFile: out.Stdout, stderrFile: out.Stderr} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(f.t, err)
		if len(r.replace) == 2 {
			data = []byte(strings.ReplaceAll(string(data), r.replace[0], r.replace[1]))
		}
		_, err = to.Write(data)
		require.NoError(f.t, err)
	}
	if r.itf != "" {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(r.itf)))
		require.NoError(f.t, err)
		var outDir, outITF string
		for _, a := range inv.Args {
			if v, ok := strings.CutPrefix(a, "--out-dir="); ok {
				outDir = v
			}
			if v, ok := strings.CutPrefix(a, "--out-itf="); ok {
				outITF = v
			}
		}
		if outITF != "" {
			require.NoError(f.t, os.WriteFile(outITF, data, 0o644))
		} else {
			run := filepath.Join(outDir, "ApaCounterMin.tla", "2026-11-17T06-03-33_2527236634544248973")
			require.NoError(f.t, os.MkdirAll(run, 0o755))
			require.NoError(f.t, os.WriteFile(filepath.Join(run, itfFile), data, 0o644))
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "run.json"))
	require.NoError(f.t, err)
	var captured struct {
		Exit     int  `json:"exit"`
		TimedOut bool `json:"timed_out"`
	}
	require.NoError(f.t, json.Unmarshal(data, &captured))
	if captured.TimedOut {
		return execution.Ended{Signal: syscall.SIGKILL, DeadlineReached: true}, nil
	}
	return execution.Ended{Code: captured.Exit}, nil
}

func templateCopy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	entries, err := os.ReadDir(filepath.Join(repositoryRoot, "template"))
	require.NoError(t, err)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(repositoryRoot, "template", e.Name()))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, e.Name()), data, 0o644))
	}
	return dir
}

func testImage(t *testing.T) Image {
	t.Helper()
	set, err := pins.Load(filepath.Join(repositoryRoot, pins.FileName))
	require.NoError(t, err)
	return Image{Version: "0.0.0-dev.test", Platform: toolsv0.Platform_PLATFORM_LINUX_AMD64, Pins: set}
}

func patterns(t *testing.T, texts ...string) []selection.Pattern {
	t.Helper()
	var out []selection.Pattern
	for _, text := range texts {
		p, err := selection.Parse(text)
		require.NoError(t, err)
		out = append(out, p)
	}
	return out
}

type judgedTemplate struct {
	dir     string
	tools   *fakeTools
	record  *evidencev0.RunRecord
	err     error
	request Request
}

// keptTemplateCopy is a template copy whose expected violations have kept
// counterexamples, written by an update run on the template's captures.
func keptTemplateCopy(t *testing.T) string {
	t.Helper()
	dir := templateCopy(t)
	tools := &fakeTools{t: t, captures: templateCaptures}
	_, err := Run(Request{Model: Model{Name: "Counter", Manifest: templateManifest(t), ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, "*"),
		Image: testImage(t), Start: tools.start, UpdateKept: true})
	require.NoError(t, err)
	require.NoError(t, os.RemoveAll(filepath.Join(dir, execution.ScratchDir)))
	return dir
}

func judgeTemplate(t *testing.T, status modelv0.ModelStatus, captures map[string]replay, texts ...string) judgedTemplate {
	t.Helper()
	dir := keptTemplateCopy(t)
	m := templateManifest(t)
	m.Status = status
	tools := &fakeTools{t: t, captures: captures}
	r := Request{Model: Model{Name: "Counter", Manifest: m, ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, texts...), Image: testImage(t), Start: tools.start}
	record, err := Run(r)
	return judgedTemplate{dir: dir, tools: tools, record: record, err: err, request: r}
}

func verdicts(r *evidencev0.RunRecord) map[string]string {
	out := map[string]string{}
	for _, c := range r.GetCheck() {
		out[c.GetId()] = strings.TrimPrefix(c.GetVerdict().String(), "VERDICT_")
	}
	return out
}

func resultOf(t *testing.T, r *evidencev0.RunRecord, id string) *evidencev0.CheckResult {
	t.Helper()
	for _, c := range r.GetCheck() {
		if c.GetId() == id {
			return c
		}
	}
	require.Failf(t, "no result", "%s", id)
	return nil
}

func TestEveryCheckOfTheTemplateJudgedOnItsCapturePassesAndTheRecordListsThemByID(t *testing.T) {
	j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "*")

	require.NoError(t, j.err)
	r := j.record
	require.Equal(t, "daidalos.evidence.v0", r.GetSchemaVersion())
	require.Equal(t, "0.0.0-dev.test", r.GetImageVersion())
	require.Equal(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, r.GetPlatform())
	var tools []string
	for _, tool := range r.GetTool() {
		tools = append(tools, tool.GetName())
		require.NotEmpty(t, tool.GetVersion())
		require.Len(t, tool.GetSha256(), 64)
	}
	require.Equal(t, []string{"apalache", "quint", "tla2tools", "tlapm"}, tools)
	require.Equal(t, "Counter", r.GetModel())
	require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, r.GetModelStatus())
	require.True(t, proto.Equal(&evidencev0.Selection{Pattern: []string{"*"}, All: true}, r.GetSelection()))
	var ids []string
	for _, c := range r.GetCheck() {
		ids = append(ids, c.GetId())
		require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict(), "%s: %s", c.GetId(), c.GetReason())
		reason := "outcome matches"
		if c.GetId() == "counter.done.reachable" {
			reason += "; its vector was written to .build/vectors/counter.done.reachable.json"
		}
		require.Equal(t, reason, c.GetReason())
	}
	require.Equal(t, []string{
		"counter.apalache.mutex", "counter.apalache.mutex.no-lock", "counter.apalache.typecheck", "counter.apalache.write",
		"counter.done.reachable", "counter.mutex", "counter.mutex.no-lock", "counter.mutex.simulate",
		"counter.parse", "counter.proof",
		"counter.quint.done.reachable", "counter.quint.mutex", "counter.quint.mutex.no-lock",
		"counter.quint.termination", "counter.quint.termination.unfair", "counter.quint.tests",
		"counter.quint.translation", "counter.quint.typecheck",
		"counter.translation",
	}, ids)
	require.Empty(t, r.GetUnestablishedConstruct())
	require.True(t, r.GetSucceeded())

	var order []string
	for _, inv := range j.tools.started {
		order = append(order, inv.CheckID)
	}
	var manifestOrder []string
	for _, c := range j.request.Model.Manifest.GetChecks() {
		manifestOrder = append(manifestOrder, c.GetId())
	}
	require.Equal(t, manifestOrder, order, "checks run in manifest order")
}

func TestTheRecordKeepsCountsAndTheKeptComparisonWithTheDigestsOfTLCTracesOnly(t *testing.T) {
	r := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "*").record

	mutex := resultOf(t, r, "counter.mutex")
	require.True(t, proto.Equal(&evidencev0.ObservedOutcome{
		Exit:         &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: 0}},
		OutcomeClass: evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS,
		Counts:       &evidencev0.StateCounts{StatesGenerated: proto.Uint64(211), DistinctStates: proto.Uint64(136), Depth: proto.Uint32(19)},
	}, mutex.GetObserved()), "%v", mutex.GetObserved())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, mutex.GetKept().GetOutcome())
	require.Empty(t, mutex.GetKept().GetProducedTraceSha256())
	require.Nil(t, mutex.GetKept().GetKeptFile(), "nothing was compared, so no kept file was read")

	for id, digestLength := range map[string]int{"counter.mutex.no-lock": 64, "counter.apalache.mutex.no-lock": 0} {
		contrast := resultOf(t, r, id)
		require.Equal(t, []string{"MutualExclusion"}, contrast.GetObserved().GetNamed(), id)
		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, contrast.GetKept().GetOutcome(), id)
		require.Len(t, contrast.GetKept().GetProducedTraceSha256(), digestLength, "%s: only a TLC trace is reproducible", id)
		require.Len(t, contrast.GetKept().GetKeptTraceSha256(), 64, id)
		require.Equal(t, KeptPath(id), contrast.GetKept().GetKeptFile().GetPath(), id)
		require.Len(t, contrast.GetKept().GetKeptFile().GetSha256(), 64, id)
	}
	tlc := resultOf(t, r, "counter.mutex.no-lock").GetKept()
	require.Equal(t, tlc.GetKeptTraceSha256(), tlc.GetProducedTraceSha256())
	require.Nil(t, resultOf(t, r, "counter.mutex.simulate").GetObserved().GetCounts().Depth, "a simulation has no state graph depth")
}

func TestTheChecksRunOnTheSnapshotAndAChangeToTheWorkingTreeDuringTheRunReachesNone(t *testing.T) {
	var j judgedTemplate
	dir := templateCopy(t)
	m := templateManifest(t)
	tools := &fakeTools{t: t, captures: templateCaptures}
	tools.before = func(inv Invocation) {
		if inv.CheckID == "counter.parse" {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "Counter.tla"), []byte("edited while the run runs\n"), 0o644))
		}
	}
	record, err := Run(Request{Model: Model{Name: "Counter", Manifest: m, ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, "counter.parse", "counter.translation"),
		Image: testImage(t), Start: tools.start})
	j.record = record

	require.NoError(t, err)
	require.Equal(t, map[string]string{"counter.parse": "PASS", "counter.translation": "PASS"}, verdicts(j.record))
	snapshot := filepath.Join(dir, execution.ScratchDir, snapshotDir)
	require.Equal(t, snapshot, tools.started[0].Dir)
	require.Equal(t, []string{snapshot}, tools.started[0].ModulePath)
	require.Equal(t, filepath.Join(dir, execution.ScratchDir, checksDir, "counter.translation", translationDir), tools.started[1].Dir)
	for _, name := range []string{"Counter.tla", "ApaCounterMin.tla", "Counter_proof.tla", "Counter.cfg", "Counter_nolock.cfg", "Counter_done.cfg", "Counter_sim.cfg"} {
		require.FileExists(t, filepath.Join(snapshot, name))
	}
	require.NoFileExists(t, filepath.Join(snapshot, "manifest.txtpb"), "the snapshot holds the model's sources only")
}

func TestASourceDependencyIsCopiedBesideTheModelAsTheMountLaysItOut(t *testing.T) {
	mount := t.TempDir()
	model := filepath.Join(mount, "process_hosting")
	require.NoError(t, os.MkdirAll(filepath.Join(model, "spec"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(mount, "hosting_lifecycle"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(model, "spec", "Hosting.tla"), []byte("---- MODULE Hosting ----\n====\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(mount, "hosting_lifecycle", "HostingLifecycle.tla"), []byte("---- MODULE HostingLifecycle ----\n====\n"), 0o644))
	m := &modelv0.Manifest{
		DependsOn: []string{"../hosting_lifecycle/HostingLifecycle.tla"},
	}

	s, err := takeSnapshot(Model{Name: "Counter", Manifest: m, Mount: mount, Dir: "process_hosting"}, filepath.Join(model, ".build", "snapshot"))

	require.NoError(t, err)
	root := filepath.Join(model, ".build", "snapshot")
	require.Equal(t, filepath.Join(root, "process_hosting"), s.Dir)
	require.FileExists(t, filepath.Join(root, "process_hosting", "spec", "Hosting.tla"))
	require.FileExists(t, filepath.Join(root, "hosting_lifecycle", "HostingLifecycle.tla"))
	require.Equal(t, []string{filepath.Join(root, "process_hosting", "spec"), filepath.Join(root, "hosting_lifecycle")}, s.SearchPath)
	require.Len(t, s.Modules, 2)
}

// templateSources is every source of the template a judged run reads: the
// manifest and every file of its snapshot, sorted, with the digests of the
// files in dir.
func templateSources(t *testing.T, dir string) []*evidencev0.SourceFile {
	t.Helper()
	var sources []*evidencev0.SourceFile
	for _, name := range []string{"ApaCounterMin.tla", "Counter.cfg", "Counter.tla", "Counter_done.cfg", "Counter_nolock.cfg", "Counter_proof.tla", "Counter_sim.cfg",
		"counter.qnt", "counterLock.cfg", "counterLock.tla", "counterLock_unfair.cfg", "manifest.txtpb"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		sources = append(sources, &evidencev0.SourceFile{Path: name, Sha256: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	return sources
}

func sourcesEqual(t *testing.T, want, got []*evidencev0.SourceFile) {
	t.Helper()
	require.True(t, proto.Equal(&evidencev0.RunRecord{Source: want}, &evidencev0.RunRecord{Source: got}), "want %v\ngot  %v", want, got)
}

func TestTheRecordNamesTheDigestOfTheManifestAndOfEveryFileOfTheSnapshotWhateverWasSelected(t *testing.T) {
	for _, texts := range [][]string{{"*"}, {"counter.parse"}, {"counter.apalache.typecheck"}} {
		j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, texts...)

		require.NoError(t, j.err)
		sourcesEqual(t, templateSources(t, filepath.Join(repositoryRoot, "template")), j.record.GetSource())
	}
}

func TestAnEditOfOneSourceChangesItsDigestInTheRecordAndNoOther(t *testing.T) {
	before := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.parse")
	require.NoError(t, before.err)
	cfg := filepath.Join(before.dir, "Counter_sim.cfg")
	data, err := os.ReadFile(cfg)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(cfg, append(data, "\\* edited\n"...), 0o644))

	after, err := Run(before.request)

	require.NoError(t, err)
	sourcesEqual(t, templateSources(t, before.dir), after.GetSource())
	for i, s := range after.GetSource() {
		if s.GetPath() == "Counter_sim.cfg" {
			require.NotEqual(t, before.record.GetSource()[i].GetSha256(), s.GetSha256())
			continue
		}
		require.True(t, proto.Equal(before.record.GetSource()[i], s), s.GetPath())
	}
}

func TestTheRecordNamesTheManifestTheRunJudgedNotTheFileAsItIsLater(t *testing.T) {
	j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.parse")
	require.NoError(t, j.err)
	r := j.request
	r.Model.ManifestText = append(templateManifestText(t), "# edited after validation\n"...)
	require.NoError(t, os.WriteFile(filepath.Join(j.dir, "manifest.txtpb"), []byte("rewritten on disk\n"), 0o644))

	record, err := Run(r)

	require.NoError(t, err)
	got := record.GetSource()[len(record.GetSource())-1]
	require.Equal(t, "manifest.txtpb", got.GetPath())
	require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(r.Model.ManifestText)), got.GetSha256())
}

func TestARunWithoutTheManifestsTextIsRefusedBeforeAnyToolStarts(t *testing.T) {
	dir := templateCopy(t)
	tools := &fakeTools{t: t, captures: templateCaptures}

	record, err := Run(Request{Model: Model{Name: "Counter", Manifest: templateManifest(t), Mount: dir, Dir: "."}, Patterns: patterns(t, "*"),
		Image: testImage(t), Start: tools.start})

	require.ErrorContains(t, err, "no manifest text")
	require.Nil(t, record)
	require.Empty(t, tools.started)
}

func TestARunWhoseModelNamesNoManifestFileIsRefusedBeforeAnyToolStarts(t *testing.T) {
	dir := templateCopy(t)
	tools := &fakeTools{t: t, captures: templateCaptures}

	record, err := Run(Request{Model: Model{Name: "Counter", Manifest: templateManifest(t), ManifestText: templateManifestText(t), Mount: dir, Dir: "."}, Patterns: patterns(t, "*"),
		Image: testImage(t), Start: tools.start})

	require.ErrorContains(t, err, "no manifest file")
	require.Nil(t, record)
	require.Empty(t, tools.started)
}

func judgeRead(t *testing.T, dir string, m *modelv0.Manifest, reading validation.Reading, update bool, texts ...string) *evidencev0.RunRecord {
	t.Helper()
	tools := &fakeTools{t: t, captures: templateCaptures}
	record, err := Run(Request{Model: Model{Name: "Counter", Manifest: m, ManifestText: []byte("{}\n"), Reading: reading, Mount: dir, Dir: "."},
		Patterns: patterns(t, texts...), Image: testImage(t), Start: tools.start, UpdateKept: update})
	require.NoError(t, err)
	return record
}

func TestTheRecordCarriesHowTheManifestWasRead(t *testing.T) {
	reading := validation.Reading{
		File:             validation.ManifestFile,
		ManifestRevision: 2,
		ReaderRevision:   1,
		Warnings: []validation.Finding{
			{Rule: "R1", File: validation.ManifestFile, Line: 12, Column: 4, Field: "checks[0].expected", Message: "expected is not a key of daidalos.model.v0.Check; did you mean expect?"},
			{Rule: "R1", File: validation.ManifestFile, Line: 30, Column: 3, Field: "extra", Message: "extra is not a key of daidalos.model.v0.Manifest"},
		},
		IgnoredKeys: []string{"checks[0].expected", "extra"},
	}

	record := judgeRead(t, keptTemplateCopy(t), templateManifest(t), reading, false, "counter.parse")

	require.True(t, proto.Equal(&evidencev0.ManifestReading{
		ManifestRevision: 2,
		ReaderRevision:   1,
		Warning: []*evidencev0.ReadingWarning{
			{File: validation.ManifestFile, Line: 12, Column: 4, Message: "expected is not a key of daidalos.model.v0.Check; did you mean expect?"},
			{File: validation.ManifestFile, Line: 30, Column: 3, Message: "extra is not a key of daidalos.model.v0.Manifest"},
		},
		IgnoredKey: []string{"checks[0].expected", "extra"},
	}, record.GetManifestReading()), "%v", record.GetManifestReading())
}

func TestTheRecordOfAManifestOfTheReadersRevisionNamesBothRevisionsAndNoWarning(t *testing.T) {
	record := judgeRead(t, keptTemplateCopy(t), templateManifest(t), templateReading(), false, "counter.parse")

	require.True(t, proto.Equal(&evidencev0.ManifestReading{ManifestRevision: 1, ReaderRevision: 1}, record.GetManifestReading()), "%v", record.GetManifestReading())
}

func TestTheRecordNamesTheManifestFileTheRunReadAndNoOther(t *testing.T) {
	for _, file := range []string{validation.ManifestFile, validation.LegacyManifestFile} {
		t.Run(file, func(t *testing.T) {
			dir := keptTemplateCopy(t)
			other := validation.ManifestFile
			if file == validation.ManifestFile {
				other = validation.LegacyManifestFile
			}

			record := judgeRead(t, dir, templateManifest(t), validation.Reading{File: file, ManifestRevision: 1, ReaderRevision: 1}, false, "counter.parse")

			digest := fmt.Sprintf("%x", sha256.Sum256([]byte("{}\n")))
			var paths []string
			for _, s := range record.GetSource() {
				paths = append(paths, s.GetPath())
				if s.GetPath() == file {
					require.Equal(t, digest, s.GetSha256(), "the digest is that of the manifest text validation read")
				}
			}
			require.Contains(t, paths, file)
			require.NotContains(t, paths, other)
			require.True(t, slices.IsSorted(paths), "%v", paths)
		})
	}
}

func TestAnUpdateRunOfAManifestNewerThanTheReaderLeavesTheManifestsBytesUnchanged(t *testing.T) {
	dir := keptTemplateCopy(t)
	manifest := []byte("// a manifest of a newer revision\n{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 2,\n\t\"future\": 1\n}\n")
	path := filepath.Join(dir, validation.ManifestFile)
	require.NoError(t, os.WriteFile(path, manifest, 0o644))
	reading := validation.Reading{File: validation.ManifestFile, ManifestRevision: 2, ReaderRevision: 1, IgnoredKeys: []string{"future"},
		Warnings: []validation.Finding{{Rule: "R1", File: validation.ManifestFile, Line: 5, Column: 2, Field: "future", Message: "future is not a key"}}}

	record := judgeRead(t, dir, templateManifest(t), reading, true, "*")

	require.True(t, record.GetSelection().GetUpdateKept())
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(manifest), string(got))
	require.Equal(t, []string{"future"}, record.GetManifestReading().GetIgnoredKey())
}

func TestAVectorNamesTheManifestFileTheRunReadAsTheDocumentOfEachConstruct(t *testing.T) {
	for _, file := range []string{validation.ManifestFile, validation.LegacyManifestFile} {
		t.Run(file, func(t *testing.T) {
			dir := keptTemplateCopy(t)
			m := templateManifest(t)
			checkOf(t, m, witness).Constructs = []string{"progress"}

			judgeRead(t, dir, m, validation.Reading{File: file, ManifestRevision: 1, ReaderRevision: 1}, false, witness)

			v, _ := readVector(t, dir, witness)
			require.Len(t, v.GetClaimRef(), 1)
			require.True(t, proto.Equal(&vectorv0.ClaimReference{Document: file, Invariant: "progress"}, v.GetClaimRef()[0]), "%v", v.GetClaimRef())
		})
	}
}

func TestASourceDependencyIsNamedInTheRecordByItsPathRelativeToTheModel(t *testing.T) {
	mount := t.TempDir()
	model := filepath.Join(mount, "process_hosting")
	require.NoError(t, os.MkdirAll(filepath.Join(model, "spec"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(mount, "hosting_lifecycle"), 0o755))
	hosting := []byte("---- MODULE Hosting ----\n====\n")
	lifecycle := []byte("---- MODULE HostingLifecycle ----\n====\n")
	require.NoError(t, os.WriteFile(filepath.Join(model, "spec", "Hosting.tla"), hosting, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(mount, "hosting_lifecycle", "HostingLifecycle.tla"), lifecycle, 0o644))
	m := &modelv0.Manifest{DependsOn: []string{"../hosting_lifecycle/HostingLifecycle.tla"}}
	s, err := takeSnapshot(Model{Name: "Counter", Manifest: m, Mount: mount, Dir: "process_hosting"}, filepath.Join(model, ".build", "snapshot"))
	require.NoError(t, err)
	manifest := []byte("manifest\n")

	sources := runSources("manifest.txtpb", manifest, s)

	digest := func(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
	sourcesEqual(t, []*evidencev0.SourceFile{
		{Path: "../hosting_lifecycle/HostingLifecycle.tla", Sha256: digest(lifecycle)},
		{Path: "manifest.txtpb", Sha256: digest(manifest)},
		{Path: "spec/Hosting.tla", Sha256: digest(hosting)},
	}, sources)
}

func TestASourceOutsideTheMountIsNeverRead(t *testing.T) {
	mount := t.TempDir()
	m := &modelv0.Manifest{DependsOn: []string{"../outside/Secret.tla"}}

	_, err := takeSnapshot(Model{Name: "Counter", Manifest: m, Mount: mount, Dir: "."}, filepath.Join(mount, ".build", "snapshot"))

	require.ErrorContains(t, err, "../outside/Secret.tla")
}

// ariadne-kadmou[judged-run-writes-only-under-the-scratch-directory|tests|kadmos://oikos/invariants/2026/10/INV-00011-a-judged-run-writes-only-under-the-scratch-directory.md#Statement]
func TestAJudgedRunWritesNothingOutsideTheScratchDirectory(t *testing.T) {
	dir := keptTemplateCopy(t)
	before := modelFiles(t, dir)

	_, err := Run(Request{Model: Model{Name: "Counter", Manifest: templateManifest(t), ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, "*"),
		Image: testImage(t), Start: (&fakeTools{t: t, captures: templateCaptures}).start})

	require.NoError(t, err)
	require.Equal(t, before, modelFiles(t, dir))
	for name, content := range before {
		if filepath.Dir(name) != "." {
			continue
		}
		want, err := os.ReadFile(filepath.Join(repositoryRoot, "template", name))
		require.NoError(t, err)
		require.Equal(t, string(want), content, name)
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	require.Contains(t, names, execution.ScratchDir)
}

// ariadne-kadmou[judged-run-passes-only-when-every-check-passes|tests|kadmos://oikos/invariants/2026/10/INV-00002-a-judged-run-passes-only-when-every-selected-check-passes.md#Statement]
func TestAJudgedRunSucceedsOnlyWhenEverySelectedCheckPassesAndSomeCheckIsSelected(t *testing.T) {
	failing := map[string]replay{}
	for id, r := range templateCaptures {
		failing[id] = r
	}
	failing["counter.mutex.no-lock"] = replay{capture: "tlc-holds/captured/tool"}
	timedOut := map[string]replay{"counter.mutex": {capture: "tlc-timeout/captured/plain"}}

	t.Run("one check fails", func(t *testing.T) {
		r := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, failing, "*").record

		require.False(t, r.GetSucceeded())
		require.Equal(t, "expected a violation of MutualExclusion; none occurred", resultOf(t, r, "counter.mutex.no-lock").GetReason())
		require.Len(t, r.GetCheck(), 19)
	})
	t.Run("one check is inconclusive", func(t *testing.T) {
		r := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, timedOut, "counter.mutex").record

		require.False(t, r.GetSucceeded())
		c := resultOf(t, r, "counter.mutex")
		require.Equal(t, evidencev0.Verdict_VERDICT_INCONCLUSIVE, c.GetVerdict())
		require.True(t, proto.Equal(&evidencev0.ObservedOutcome{TimedOut: true}, c.GetObserved()), "%v", c.GetObserved())
	})
	t.Run("a pattern selects no check", func(t *testing.T) {
		j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.mutex", "counter.mutx*")

		var unmatched *selection.UnmatchedError
		require.ErrorAs(t, j.err, &unmatched)
		require.Equal(t, []string{"counter.mutx*"}, unmatched.Patterns)
		require.Nil(t, j.record)
		require.Empty(t, j.tools.started)
		require.NoDirExists(t, filepath.Join(j.dir, execution.ScratchDir))
	})
	t.Run("a record with no check", func(t *testing.T) {
		require.False(t, Succeeded(&evidencev0.RunRecord{}))
	})
	t.Run("every check passes", func(t *testing.T) {
		require.True(t, judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.mutex*").record.GetSucceeded())
	})
}

func TestAConstructNoPassingHoldingCheckEstablishesFailsARunOfEveryCheck(t *testing.T) {
	captures := map[string]replay{}
	for id, r := range templateCaptures {
		captures[id] = r
	}
	for _, id := range []string{"counter.mutex", "counter.apalache.mutex", "counter.quint.mutex", "counter.proof"} {
		captures[id] = replay{capture: "tlapm-obligation-failed/captured/plain"}
	}

	r := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, captures, "*").record

	require.Equal(t, []string{"mutual-exclusion"}, r.GetUnestablishedConstruct())
	require.False(t, r.GetSucceeded())

	partial := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, captures, "counter.proof").record

	require.Empty(t, partial.GetUnestablishedConstruct(), "computed only when every check is selected")
}

// ariadne-kadmou[held-checks-judged-as-active-ones|tests|kadmos://oikos/invariants/2026/10/INV-00016-held-checks-run-and-are-judged-as-active-ones.md#Statement]
func TestAHeldModelsChecksRunAndAreJudgedExactlyAsAnActiveModels(t *testing.T) {
	for _, captures := range []map[string]replay{templateCaptures, {"counter.mutex": {capture: "tlc-timeout/captured/plain"}}} {
		for _, texts := range [][]string{{"*"}, {"counter.mutex"}} {
			if _, ok := captures["counter.parse"]; !ok && texts[0] == "*" {
				continue
			}
			active := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, captures, texts...)
			held := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_HELD, captures, texts...)

			require.NoError(t, held.err)
			require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_HELD, held.record.GetModelStatus())
			require.Equal(t, len(active.tools.started), len(held.tools.started))
			for i := range active.tools.started {
				a, h := active.tools.started[i], held.tools.started[i]
				require.Equal(t, a.CheckID, h.CheckID)
				require.Equal(t, a.Verifier, h.Verifier)
				require.Equal(t, strings.ReplaceAll(strings.Join(a.Args, " "), active.dir, ""), strings.ReplaceAll(strings.Join(h.Args, " "), held.dir, ""))
			}
			relabelled := proto.CloneOf(held.record)
			relabelled.ModelStatus = modelv0.ModelStatus_MODEL_STATUS_ACTIVE
			require.True(t, proto.Equal(active.record, relabelled), "the status labels the record and changes nothing else")
		}
	}
}

// ariadne-kadmou[judged-run-records-are-byte-identical|tests|kadmos://oikos/invariants/2026/10/INV-00018-two-judged-runs-give-byte-identical-records.md#Statement]
func TestTwoJudgedRunsOfOneModelOnTheSameOutputsGiveByteIdenticalRecords(t *testing.T) {
	first := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "*")
	second := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "*")
	require.NotEqual(t, first.dir, second.dir)

	a, err := jsonform.Stable(first.record)
	require.NoError(t, err)
	b, err := jsonform.Stable(second.record)
	require.NoError(t, err)

	require.Equal(t, string(a), string(b))
	require.NotContains(t, string(a), first.dir, "the record carries no path of the run")
}

func TestACheckWhoseToolCannotBeStartedFailsAndTheRunGoesOn(t *testing.T) {
	captures := map[string]replay{"counter.mutex.no-lock": templateCaptures["counter.mutex.no-lock"]}

	r := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, captures, "counter.mutex", "counter.mutex.no-lock").record

	c := resultOf(t, r, "counter.mutex")
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, "the tool could not be run: no capture plays counter.mutex", c.GetReason())
	require.Nil(t, c.GetObserved())
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, resultOf(t, r, "counter.mutex.no-lock").GetVerdict())
}

func TestAnInterruptedRunJudgesNothingMoreAndReturnsNoRecord(t *testing.T) {
	dir := templateCopy(t)
	tools := &fakeTools{t: t, captures: templateCaptures}
	interrupted := false
	tools.before = func(Invocation) { interrupted = true }

	record, err := Run(Request{Model: Model{Name: "Counter", Manifest: templateManifest(t), ManifestText: templateManifestText(t), Reading: templateReading(), Mount: dir, Dir: "."}, Patterns: patterns(t, "*"),
		Image: testImage(t), Start: tools.start,
		Interrupted: func() (syscall.Signal, bool) { return syscall.SIGTERM, interrupted }})

	var stopped *InterruptedError
	require.ErrorAs(t, err, &stopped)
	require.Equal(t, syscall.SIGTERM, stopped.Signal)
	require.Nil(t, record)
	require.Len(t, tools.started, 1)
}

// ariadne-kadmou[a-tlc-check-on-a-generated-module-runs-its-translation|tests|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]
func TestATLCCheckOnAGeneratedModuleSelectedAloneRunsWithItsTranslationCheck(t *testing.T) {
	j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.quint.termination")

	require.NoError(t, j.err)
	require.Equal(t, map[string]string{"counter.quint.translation": "PASS", "counter.quint.termination": "PASS"}, verdicts(j.record))
	require.Len(t, j.tools.started, 2)
	require.Equal(t, "counter.quint.translation", j.tools.started[0].CheckID, "the translation runs first, in manifest order")
}

func TestAQuintCheckThatIsNotOnTLCAddsNoTranslationCheck(t *testing.T) {
	j := judgeTemplate(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, templateCaptures, "counter.quint.mutex", "counter.mutex")

	require.NoError(t, j.err)
	require.Equal(t, map[string]string{"counter.quint.mutex": "PASS", "counter.mutex": "PASS"}, verdicts(j.record))
}
