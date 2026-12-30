package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	"github.com/abrosimov/daidalos/internal/layout"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/validation"
)

type checkCmd struct {
	Patterns   []selection.Pattern `arg:"" name:"pattern" help:"A check id, or a pattern in which * stands for any run of id characters, such as counter.mutex*; '*' selects every check."`
	Record     string              `name:"record" placeholder:"PATH" help:"Write the record to PATH, relative to the working directory and inside the mount, instead of .build/run-record.json."`
	UpdateKept bool                `name:"update-kept" help:"Rewrite counterexamples/<check id>.json of every selected check that expects a violation and whose outcome matched, from this run, instead of comparing it, with the tool's own document its trace is derived from beside it, <check id>.native.tlc.txt or <check id>.native.itf.json. No other kept counterexample changes, and none is ever deleted."`
}

// judgedRun is a judged run of the working directory's model: how its
// manifest was read, its findings when it did not validate, otherwise its
// record and where it was written.
type judgedRun struct {
	reading    validation.Reading
	findings   []validation.Finding
	record     *evidencev0.RunRecord
	recordPath string
}

type judgeChecks func(patterns []selection.Pattern, record string, updateKept bool) (judgedRun, error)

func (c *checkCmd) Run(kctx *kong.Context, judge judgeChecks) error {
	r, err := judge(c.Patterns, c.Record, c.UpdateKept)
	if err := validation.WriteWarnings(kctx.Stderr, r.reading.Warnings); err != nil {
		return err
	}
	var unmatched *selection.UnmatchedError
	var interrupted *judging.InterruptedError
	switch {
	case errors.As(err, &unmatched):
		return &execution.RefusedError{Code: execution.ExitJudgedRunFailed, Err: fmt.Errorf("%w, so nothing was run and no record was written", err)}
	case errors.As(err, &interrupted):
		printError(kctx.Stderr, err)
		return toolExited(128 + int(interrupted.Signal))
	case err != nil:
		return err
	}
	if len(r.findings) > 0 {
		return refuseInvalid(kctx, r.reading.File, r.findings)
	}
	if err := judging.WriteSummary(kctx.Stdout, r.record, r.recordPath); err != nil {
		return err
	}
	if r.record.GetSucceeded() {
		return nil
	}
	return &execution.RefusedError{Code: execution.ExitJudgedRunFailed, Err: failure(r.record)}
}

func failure(r *evidencev0.RunRecord) error {
	failed := 0
	for _, c := range r.GetCheck() {
		if c.GetVerdict() != evidencev0.Verdict_VERDICT_PASS {
			failed++
		}
	}
	if failed == 0 {
		return fmt.Errorf("the judged run failed: every check passed, but no passing holding check establishes %d of the model's constructs", len(r.GetUnestablishedConstruct()))
	}
	return fmt.Errorf("the judged run failed: %d of %d checks did not pass", failed, len(r.GetCheck()))
}

func judgeWorkingDirectory(patterns []selection.Pattern, record string, updateKept bool, signals <-chan os.Signal) (judgedRun, error) {
	m, err := validateWorkingModel(signals)
	run := judgedRun{reading: m.validated.Reading, findings: m.validated.Findings}
	if err != nil || len(run.findings) > 0 {
		return run, err
	}
	recordPath, shown, err := recordPathIn(m, record)
	if err != nil {
		return run, err
	}
	set, err := pins.Load(filepath.Join(layout.Root, layout.PinsFile))
	if err != nil {
		return run, err
	}
	platform, err := pins.ParsePlatform(imagePlatform())
	if err != nil {
		return run, err
	}
	relay := relayInterruption(signals)
	defer relay.stop()
	r, err := judging.Run(judging.Request{
		Model: judging.Model{Name: filepath.Base(m.workDir), Manifest: m.validated.Manifest, ManifestText: m.validated.Text,
			Reading: m.validated.Reading, Mount: m.mount, Dir: m.dir},
		Patterns:   patterns,
		UpdateKept: updateKept,
		Image:      judging.Image{Version: imageVersion, Platform: toolsv0.Platform(platform), Pins: set},
		Start: func(inv judging.Invocation, out judging.Output) (execution.Ended, error) {
			runner := execution.Runner{
				Root:       layout.Root,
				Platform:   imagePlatform(),
				WorkDir:    m.workDir,
				ToolDir:    inv.Dir,
				Environ:    os.Environ(),
				Stdout:     out.Stdout,
				Stderr:     out.Stderr,
				Signals:    relay.signals,
				ModulePath: inv.ModulePath,
				Heap:       inv.Heap,
				Deadline:   inv.Deadline,
			}
			return runner.Execute(inv.Verifier, inv.Args)
		},
		Interrupted: relay.received,
	})
	if err != nil {
		return run, err
	}
	if err := judging.WriteRecord(recordPath, r); err != nil {
		return run, err
	}
	run.record, run.recordPath = r, shown
	return run, nil
}

// recordPathIn is where the record is written, and how the summary names it.
func recordPathIn(m workingModel, record string) (string, string, error) {
	if record == "" {
		return filepath.Join(m.workDir, filepath.FromSlash(judging.RecordFile)), judging.RecordFile, nil
	}
	target := record
	if !filepath.IsAbs(target) {
		target = filepath.Join(m.workDir, target)
	}
	target = filepath.Clean(target)
	if !inside(m.mount, target) {
		return "", "", &execution.RefusedError{Code: execution.ExitUsage,
			Err: fmt.Errorf("%s lies outside the mount %s, so the record would be lost with the container; name a path inside it", target, m.mount)}
	}
	return target, record, nil
}

// interruption passes the entrypoint's signals on to the running tool and
// remembers the first, after which the judged run stops (D-027).
type interruption struct {
	signals chan os.Signal
	first   atomic.Int32
	done    chan struct{}
	stopped chan struct{}
}

func relayInterruption(from <-chan os.Signal) *interruption {
	i := &interruption{signals: make(chan os.Signal, cap(from)), done: make(chan struct{}), stopped: make(chan struct{})}
	go func() {
		defer close(i.stopped)
		for {
			select {
			case <-i.done:
				return
			case s := <-from:
				if sig, ok := s.(syscall.Signal); ok {
					i.first.CompareAndSwap(0, int32(sig))
				}
				select {
				case i.signals <- s:
				default:
				}
			}
		}
	}()
	return i
}

func (i *interruption) received() (syscall.Signal, bool) {
	sig := i.first.Load()
	return syscall.Signal(sig), sig != 0
}

func (i *interruption) stop() {
	close(i.done)
	<-i.stopped
}
