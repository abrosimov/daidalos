package judging

import (
	"errors"
	"fmt"
	"os"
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
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/traceconv"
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
	Manifest *modelv0.Manifest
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
	Platform pinsv0.Platform
	Pins     *pinsv0.PinSet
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
	checks, err := selection.Checks(r.Model.Manifest.GetCheck(), r.Patterns)
	if err != nil {
		return nil, err
	}
	if len(checks) == 0 {
		return nil, &selection.UnmatchedError{Patterns: patternTexts(r.Patterns)}
	}
	scratch := r.Model.scratch()
	snapshot, err := takeSnapshot(r.Model, filepath.Join(scratch, snapshotDir))
	if err != nil {
		return nil, err
	}
	var results []*evidencev0.CheckResult
	for _, c := range checks {
		if sig, ok := r.interrupted(); ok {
			return nil, &InterruptedError{Signal: sig}
		}
		result, err := r.judge(c, snapshot, filepath.Join(scratch, checksDir, c.GetId()))
		if err != nil {
			return nil, err
		}
		if sig, ok := r.interrupted(); ok {
			return nil, &InterruptedError{Signal: sig}
		}
		results = append(results, result)
	}
	return assemble(r, checks, results)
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

// judge runs one check in a fresh directory of its own and judges it. An
// error is a failure to lay out the check's files, which no verdict answers.
func (r Request) judge(c *modelv0.Check, s *Snapshot, dir string) (*evidencev0.CheckResult, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, fmt.Errorf("check %s: removing its previous files %s: %w", c.GetId(), dir, err)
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
	observed, digest := read(c, inv, ended, dir, s, committed)
	result.Observed = observed
	result.Verdict, result.Reason = Judge(c, observed)
	result.Kept = kept(c, result.GetVerdict(), digest)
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
// behind, and the digest of the counterexample it produced, if any. A report
// or a trace the reader cannot read is UNREAD, with the reason. Only TLC's
// trace is digested: Apalache's check returns a different counterexample on
// each run of the same inputs, which would break INV-00018.
func read(c *modelv0.Check, inv Invocation, ended execution.Ended, dir string, s *Snapshot, committed []byte) (*evidencev0.ObservedOutcome, string) {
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
		return unread(run, err), ""
	}
	var observed *evidencev0.ObservedOutcome
	var trace *tracev0.Trace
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
	case modelv0.Tool_TOOL_APALACHE:
		if observed, err = outcome.ReadApalache(stdout, run); err == nil && isViolation(observed.GetOutcomeClass()) {
			trace, err = apalacheTrace(filepath.Join(dir, apalacheOutDir))
		}
	case modelv0.Tool_TOOL_TLAPS:
		observed, err = outcome.ReadTLAPM(stdout, stderr, run)
	default:
		err = fmt.Errorf("the tool %s has no reader", c.GetTool())
	}
	if err != nil {
		return unread(run, err), ""
	}
	if trace == nil || c.GetTool() != modelv0.Tool_TOOL_TLC {
		return observed, ""
	}
	digest, err := canon.TraceSHA256(trace)
	if err != nil {
		return unread(run, fmt.Errorf("digesting the counterexample: %w", err)), ""
	}
	return observed, digest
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
// output directory.
func apalacheTrace(outDir string) (*tracev0.Trace, error) {
	found, err := filepath.Glob(filepath.Join(outDir, apalacheRunGlob))
	if err != nil {
		return nil, fmt.Errorf("finding Apalache's trace: %w", err)
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("the report holds a counterexample, but %d files %s lie under Apalache's output directory instead of one", len(found), itfFile)
	}
	data, err := os.ReadFile(found[0])
	if err != nil {
		return nil, fmt.Errorf("reading Apalache's trace: %w", err)
	}
	trace, err := traceconv.FromITF(data)
	if err != nil {
		return nil, fmt.Errorf("converting Apalache's trace: %w", err)
	}
	return trace, nil
}

// kept is the comparison with the kept counterexample as far as this run
// goes: a holding check, or a check whose outcome did not match, compares
// nothing; an expected violation that matched waits for the comparison of
// WS-00019, and is absent unless it carries the digest of a TLC trace.
func kept(c *modelv0.Check, verdict evidencev0.Verdict, producedTraceSHA256 string) *evidencev0.KeptComparison {
	k := &evidencev0.KeptComparison{ProducedTraceSha256: producedTraceSHA256}
	if c.GetExpect().GetViolation() == nil || verdict != evidencev0.Verdict_VERDICT_PASS {
		k.Outcome = evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE
	}
	if proto.Equal(k, &evidencev0.KeptComparison{}) {
		return nil
	}
	return k
}

func notApplicable() *evidencev0.KeptComparison {
	return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE}
}
