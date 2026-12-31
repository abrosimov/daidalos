package judging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/outcome"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/traceconv"
	"github.com/abrosimov/daidalos/internal/validation"
)

// The judged run's directories under the model's scratch directory.
const (
	snapshotDir = "snapshot"
	checksDir   = "checks"
	// RecordFile is where the record is written unless the caller names a
	// path, relative to the model directory.
	RecordFile = execution.ScratchDir + "/run-record.json"
)

// Model is a manifest that validated with no finding, and where it lies.
type Model struct {
	// Name is the model's name, the unit directory's name (D-070).
	Name     string
	Manifest *modelv0.Manifest
	// ManifestText is the bytes of the manifest file Manifest was read from,
	// as validation read them; the record names their digest (D-080).
	ManifestText []byte
	// Reading is how validation read the manifest: its file, both revisions,
	// the warnings and the ignored keys, which the record carries (D-072).
	Reading validation.Reading
	// Mount is the absolute path of the mount; Dir the model directory inside
	// it, slash-separated, "." for the mount itself.
	Mount string
	Dir   string
}

func (m Model) scratch() string {
	return filepath.Join(m.Mount, filepath.FromSlash(m.Dir), execution.ScratchDir)
}

// Image is what the record says about the image the run executed in.
type Image struct {
	Version  string
	Platform toolsv0.Platform
	Pins     *pins.Set
}

// Output is where a started tool writes.
type Output struct {
	Stdout *os.File
	Stderr *os.File
}

// Start runs an invocation through the image's execution path and returns
// how the tool ended; an error means the tool could not be started or
// awaited.
type Start func(Invocation, Output) (execution.Ended, error)

// Request is one judged run.
type Request struct {
	Model    Model
	Patterns []selection.Pattern
	Image    Image
	Start    Start
	// UpdateKept is the update request: the kept counterexample of every
	// selected check whose expected violation matched is rewritten from this
	// run instead of compared.
	UpdateKept bool
	// Interrupted reports the signal that asked the run to stop, once one
	// has; the run then judges nothing more and writes no record.
	Interrupted func() (syscall.Signal, bool)
}

// InterruptedError is a run stopped by a signal.
type InterruptedError struct {
	Signal syscall.Signal
}

func (e *InterruptedError) Error() string {
	return fmt.Sprintf("the judged run was interrupted by signal %d (%s); no record was written", int(e.Signal), e.Signal)
}

// Run selects the checks the patterns match, snapshots the model's sources,
// runs and judges every selected check in manifest order, and returns the
// record. A pattern that selects no check is a selection.UnmatchedError and
// nothing runs (INV-00002).
func Run(r Request) (*evidencev0.RunRecord, error) {
	checks, err := selection.Checks(r.Model.Manifest.GetChecks(), r.Patterns)
	if err != nil {
		return nil, err
	}
	if len(checks) == 0 {
		return nil, &selection.UnmatchedError{Patterns: patternTexts(r.Patterns)}
	}
	checks = withTranslations(r.Model.Manifest.GetChecks(), checks)
	if len(r.Model.ManifestText) == 0 {
		return nil, errors.New("the model carries no manifest text, so the record could not name the manifest's digest")
	}
	if r.Model.Reading.File == "" {
		return nil, errors.New("the model names no manifest file, so the record could not name the manifest it read")
	}
	scratch := r.Model.scratch()
	snapshot, err := takeSnapshot(r.Model, filepath.Join(scratch, snapshotDir))
	if err != nil {
		return nil, err
	}
	modelDir := filepath.Join(r.Model.Mount, filepath.FromSlash(r.Model.Dir))
	root, err := os.OpenRoot(modelDir)
	if err != nil {
		return nil, fmt.Errorf("opening the model directory %s for its kept counterexamples: %w", modelDir, err)
	}
	defer func() { _ = root.Close() }()
	files := keptFiles{root: root, update: r.UpdateKept}
	var results []*evidencev0.CheckResult
	for _, c := range checks {
		if sig, ok := r.interrupted(); ok {
			return nil, &InterruptedError{Signal: sig}
		}
		result, err := r.judge(c, snapshot, filepath.Join(scratch, checksDir, c.GetId()), files)
		if err != nil {
			return nil, err
		}
		if sig, ok := r.interrupted(); ok {
			return nil, &InterruptedError{Signal: sig}
		}
		results = append(results, result)
	}
	return assemble(r, checks, snapshot, results)
}

// withTranslations adds to the selection every Quint translation check whose
// generated module a selected TLC check runs on, in manifest order, so that a
// TLC result on a generated module is never reported without the check that
// the module is what Quint generates now (D-078).
//
// ariadne-kadmou[a-generated-module-is-judged-with-its-translation|implements|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]
func withTranslations(all, selected []*modelv0.Check) []*modelv0.Check {
	modules := map[string]bool{}
	chosen := map[string]bool{}
	for _, c := range selected {
		chosen[c.GetId()] = true
		if c.GetTool() == modelv0.Tool_TOOL_TLC {
			modules[path.Clean(c.GetModule())] = true
		}
	}
	var out []*modelv0.Check
	for _, c := range all {
		translation := c.GetTool() == modelv0.Tool_TOOL_QUINT && c.GetMode() == modelv0.Mode_MODE_TRANSLATION_CURRENT &&
			modules[path.Clean(c.GetQuint().GetGenerated())]
		if chosen[c.GetId()] || translation {
			out = append(out, c)
		}
	}
	return out
}

func (r Request) interrupted() (syscall.Signal, bool) {
	if r.Interrupted == nil {
		return 0, false
	}
	return r.Interrupted()
}

func patternTexts(patterns []selection.Pattern) []string {
	texts := make([]string, 0, len(patterns))
	for _, p := range patterns {
		texts = append(texts, p.String())
	}
	return texts
}

// judge runs one check in a fresh directory of its own, judges it and applies
// the rule of kept counterexamples, then writes the vector of a passed witness
// that declares `project`. An error is a failure to lay out the check's files
// or to write its kept counterexample or vector, which no verdict answers.
func (r Request) judge(c *modelv0.Check, s *Snapshot, dir string, files keptFiles) (*evidencev0.CheckResult, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, fmt.Errorf("check %s: removing its previous files %s: %w", c.GetId(), dir, err)
	}
	if err := r.Model.removeVector(c.GetId()); err != nil {
		return nil, err
	}
	inv, err := invocation(c, s, dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("check %s: creating its directory: %w", c.GetId(), err)
	}
	var committed []byte
	if c.GetTool() == modelv0.Tool_TOOL_PLUSCAL {
		if err := os.MkdirAll(inv.Dir, 0o755); err != nil {
			return nil, fmt.Errorf("check %s: creating the directory of its translation: %w", c.GetId(), err)
		}
		if committed, err = s.file(c.GetModule()); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(inv.Dir, inv.Args[0]), committed, 0o644); err != nil {
			return nil, fmt.Errorf("check %s: copying %s to retranslate it: %w", c.GetId(), c.GetModule(), err)
		}
	}
	out, closeOutput, err := createOutput(dir)
	if err != nil {
		return nil, fmt.Errorf("check %s: %w", c.GetId(), err)
	}
	ended, startErr := r.Start(inv, out)
	if err := closeOutput(); err != nil {
		return nil, fmt.Errorf("check %s: %w", c.GetId(), err)
	}
	result := &evidencev0.CheckResult{
		Id:       c.GetId(),
		Tool:     c.GetTool(),
		Mode:     c.GetMode(),
		Expected: proto.CloneOf(c.GetExpect()),
	}
	if startErr != nil {
		result.Verdict, result.Reason = NeverStarted(startErr)
		result.Kept = notApplicable()
		return result, nil
	}
	observed, p := read(c, inv, ended, dir, s, committed)
	result.Observed = observed
	result.Verdict, result.Reason = Judge(c, observed)
	if result.Kept, err = r.keep(files, c, s, result, p); err != nil {
		return nil, err
	}
	if c.GetProject() != nil && result.GetVerdict() == evidencev0.Verdict_VERDICT_PASS {
		if err := r.writeVector(c, s, result, p); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func createOutput(dir string) (Output, func() error, error) {
	stdout, err := os.Create(filepath.Join(dir, stdoutFile))
	if err != nil {
		return Output{}, nil, fmt.Errorf("creating the file for the tool's output: %w", err)
	}
	stderr, err := os.Create(filepath.Join(dir, stderrFile))
	if err != nil {
		_ = stdout.Close()
		return Output{}, nil, fmt.Errorf("creating the file for the tool's errors: %w", err)
	}
	return Output{Stdout: stdout, Stderr: stderr}, func() error {
		return errors.Join(stdout.Close(), stderr.Close())
	}, nil
}

// read is the outcome reader of the check's tool on what the run left
// behind, and the counterexample's trace in written form with its digest, if
// the run produced one. A report or a trace the reader cannot read is UNREAD,
// with the reason.
func read(c *modelv0.Check, inv Invocation, ended execution.Ended, dir string, s *Snapshot, committed []byte) (*evidencev0.ObservedOutcome, produced) {
	run := outcome.Run{
		Arguments:        slices.Concat([]string{string(inv.Verifier)}, inv.Args),
		WorkingDirectory: inv.Dir,
		DeadlineReached:  ended.DeadlineReached,
	}
	if !ended.DeadlineReached {
		run.Exit = exitStatus(ended)
	}
	stdout, errOut := os.ReadFile(filepath.Join(dir, stdoutFile))
	stderr, errErr := os.ReadFile(filepath.Join(dir, stderrFile))
	if err := errors.Join(errOut, errErr); err != nil {
		return unread(run, err), produced{}
	}
	var observed *evidencev0.ObservedOutcome
	var trace *tracev0.Trace
	var native []byte
	var err error
	switch c.GetTool() {
	case modelv0.Tool_TOOL_SANY:
		observed, err = outcome.ReadSANY(stdout, stderr, run)
	case modelv0.Tool_TOOL_PLUSCAL:
		var retranslated []byte
		if retranslated, err = os.ReadFile(filepath.Join(inv.Dir, inv.Args[0])); err == nil {
			observed, err = outcome.ReadPlusCal(stdout, stderr, committed, retranslated, run)
		}
	case modelv0.Tool_TOOL_TLC:
		observed, trace, err = outcome.ReadTLC(stdout, s.Modules, run)
		native = stdout
	case modelv0.Tool_TOOL_APALACHE:
		if observed, err = outcome.ReadApalache(stdout, run); err == nil && isViolation(observed.GetOutcomeClass()) {
			trace, native, err = apalacheTrace(filepath.Join(dir, apalacheOutDir))
		}
	case modelv0.Tool_TOOL_TLAPS:
		observed, err = outcome.ReadTLAPM(stdout, stderr, run)
	case modelv0.Tool_TOOL_QUINT:
		var generated []byte
		if g := c.GetQuint().GetGenerated(); g != "" && c.GetMode() == modelv0.Mode_MODE_TRANSLATION_CURRENT {
			if generated, err = s.file(g); err != nil {
				break
			}
		}
		if observed, err = outcome.ReadQuint(stdout, stderr, generated, run); err == nil && isViolation(observed.GetOutcomeClass()) {
			trace, native, err = quintTrace(filepath.Join(dir, quintTraceFile))
		}
	default:
		err = fmt.Errorf("the tool %s has no reader", c.GetTool())
	}
	if err != nil {
		return unread(run, err), produced{}
	}
	if trace == nil {
		return observed, produced{}
	}
	if trace, err = canon.Written(trace); err != nil {
		return unread(run, fmt.Errorf("the counterexample's trace: %w", err)), produced{}
	}
	digest, err := canon.TraceSHA256(trace)
	if err != nil {
		return unread(run, fmt.Errorf("digesting the counterexample: %w", err)), produced{}
	}
	return observed, produced{trace: trace, digest: digest, native: native}
}

func exitStatus(ended execution.Ended) *evidencev0.ExitStatus {
	if ended.Signal != 0 {
		return &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Signal{Signal: uint32(ended.Signal)}}
	}
	return &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: uint32(ended.Code)}}
}

func unread(run outcome.Run, err error) *evidencev0.ObservedOutcome {
	return &evidencev0.ObservedOutcome{
		Exit:         run.Exit,
		TimedOut:     run.DeadlineReached,
		OutcomeClass: evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD,
		Message:      strings.ReplaceAll(err.Error(), strings.TrimSuffix(run.WorkingDirectory, "/")+"/", ""),
	}
}

func isViolation(class evidencev0.OutcomeClass) bool {
	return class >= evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED && class <= evidencev0.OutcomeClass_OUTCOME_CLASS_ASSERTION_VIOLATED
}

// apalacheTrace converts the ITF trace of the one run under the check's own
// output directory, and returns the document with it.
func apalacheTrace(outDir string) (*tracev0.Trace, []byte, error) {
	found, err := filepath.Glob(filepath.Join(outDir, apalacheRunGlob))
	if err != nil {
		return nil, nil, fmt.Errorf("finding Apalache's trace: %w", err)
	}
	if len(found) != 1 {
		return nil, nil, fmt.Errorf("the report holds a counterexample, but %d files %s lie under Apalache's output directory instead of one", len(found), itfFile)
	}
	data, err := os.ReadFile(found[0])
	if err != nil {
		return nil, nil, fmt.Errorf("reading Apalache's trace: %w", err)
	}
	trace, err := traceconv.FromITF(data)
	if err != nil {
		return nil, nil, fmt.Errorf("converting Apalache's trace: %w", err)
	}
	return trace, data, nil
}

// quintTrace converts the ITF trace quint run or quint verify wrote, and
// returns the document with it; a failed
// test writes none, and its counterexample has an empty trace.
func quintTrace(file string) (*tracev0.Trace, []byte, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("reading Quint's trace: %w", err)
	}
	trace, err := traceconv.FromITF(data)
	if err != nil {
		return nil, nil, fmt.Errorf("converting Quint's trace: %w", err)
	}
	return trace, data, nil
}

func notApplicable() *evidencev0.KeptComparison {
	return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE}
}
