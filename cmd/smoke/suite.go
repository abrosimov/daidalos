package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

// templateCPUs is the limit REQ-00034 measures the template under.
const templateCPUs = 2

// verifierCall is one pass-through call of a verifier on the template and a
// line its output must hold.
type verifierCall struct {
	verifier string
	args     []string
	keyLine  *regexp.Regexp
}

var verifierCalls = []verifierCall{
	{"sany", []string{"Counter.tla"}, regexp.MustCompile(`Semantic processing of module Counter`)},
	{"tlc", []string{"-workers", "1", "-config", "Counter.cfg", "Counter.tla"}, regexp.MustCompile(`Model checking completed\. No error has been found\.`)},
	{"pcal", []string{"Counter.tla"}, regexp.MustCompile(`Translation completed\.`)},
	{"apalache", []string{"typecheck", "ApaCounterMin.tla"}, regexp.MustCompile(`Type checker \[OK\]`)},
	{"tlapm", []string{"Counter_proof.tla"}, regexp.MustCompile(`All \d+ obligations proved\.`)},
}

type suite struct {
	docker      docker
	fixtures    string
	work        string
	budget      time.Duration
	ownedMode   string
	log         io.Writer
	problems    []string
	firstRecord []byte
}

func (s *suite) problem(format string, a ...any) {
	p := fmt.Sprintf(format, a...)
	s.problems = append(s.problems, p)
	_, _ = fmt.Fprintln(s.log, "smoke: problem: "+p)
}

func (s *suite) progress(format string, a ...any) {
	_, _ = fmt.Fprintf(s.log, "smoke: "+format+"\n", a...)
}

func (s *suite) run(ctx context.Context) (smokeresults.Results, error) {
	id, err := s.docker.imageID(ctx)
	if err != nil {
		return smokeresults.Results{}, err
	}
	r := smokeresults.Results{Image: s.docker.image, ImageID: id, Platform: s.docker.platform}
	r.Template = s.template(ctx)
	r.Verifiers, r.OwnedDirectory = s.ownedDirectory(ctx)
	r.Mutations = s.mutations(ctx)
	r.Problems = append([]string{}, s.problems...)
	r.Succeeded = len(r.Problems) == 0
	return r, nil
}

// templateCopy is a new directory holding the template as the image copies
// it.
func (s *suite) templateCopy(ctx context.Context) (string, error) {
	dir, err := os.MkdirTemp(s.work, "template-")
	if err != nil {
		return "", fmt.Errorf("creating a directory for the template: %w", err)
	}
	r, err := s.docker.entrypoint(ctx, mount{hostDir: dir}, nil, "template")
	if err != nil {
		return "", err
	}
	if r.exit != 0 {
		return "", fmt.Errorf("copying the template exited %d: %s", r.exit, r.output())
	}
	return dir, nil
}

// judgedRun runs every check of the template in dir under the CPU limit and
// returns how long it took and the record it wrote.
func (s *suite) judgedRun(ctx context.Context, dir string) (time.Duration, []byte, error) {
	r, err := s.docker.entrypoint(ctx, mount{hostDir: dir}, cpuLimit(), "check", "*")
	if err != nil {
		return 0, nil, err
	}
	if r.exit != 0 {
		return r.elapsed, nil, fmt.Errorf("the full judged run exited %d: %s", r.exit, r.output())
	}
	record, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(judging.RecordFile)))
	if err != nil {
		return r.elapsed, nil, fmt.Errorf("reading the run record: %w", err)
	}
	return r.elapsed, record, nil
}

func cpuLimit() []string {
	return []string{"--cpus", strconv.Itoa(templateCPUs)}
}

// ariadne-kadmou[smoke-template-checks-within-the-budget|tests|kadmos://oikos/scenarios/2026/11/SC-00046-the-template-checks-in-two-minutes-on-two-cpus.md]
// ariadne-kadmou[smoke-template-judged-twice-gives-identical-records|tests|kadmos://oikos/invariants/2026/10/INV-00018-two-judged-runs-give-byte-identical-records.md#Statement]

// template validates a copy of the template and runs its full judged run,
// timing both together against the budget, then runs the judged run again
// in a second copy and compares the two records byte for byte.
func (s *suite) template(ctx context.Context) smokeresults.TemplateRuns {
	t := smokeresults.TemplateRuns{CPUs: templateCPUs, BudgetSeconds: int(s.budget / time.Second)}
	first, err := s.templateCopy(ctx)
	if err != nil {
		s.problem("template: %v", err)
		return t
	}
	v, err := s.docker.entrypoint(ctx, mount{hostDir: first}, cpuLimit(), "validate")
	if err != nil {
		s.problem("template: %v", err)
		return t
	}
	t.ValidationSeconds = seconds(v.elapsed)
	if v.exit != 0 || v.output() != "" {
		s.problem("template: validation exited %d where it must exit 0 with no finding: %s", v.exit, v.output())
	}
	elapsed, record, err := s.judgedRun(ctx, first)
	t.JudgedRunSeconds = seconds(elapsed)
	total := v.elapsed + elapsed
	t.TotalSeconds = seconds(total)
	s.progress("template: validation %.1f s, full judged run %.1f s, together %.1f s of %d s", t.ValidationSeconds, t.JudgedRunSeconds, t.TotalSeconds, t.BudgetSeconds)
	if err != nil {
		s.problem("template: %v", err)
		return t
	}
	t.WithinBudget = total <= s.budget
	if !t.WithinBudget {
		s.problem("template: validation and the full judged run took %.1f s under --cpus %d, above the budget of %d s (SC-00046)", t.TotalSeconds, templateCPUs, t.BudgetSeconds)
	}
	s.firstRecord = record
	t.RecordBytes = len(record)
	t.RecordSHA256 = fmt.Sprintf("%x", sha256.Sum256(record))
	var rec evidencev0.RunRecord
	if err := protojson.Unmarshal(record, &rec); err != nil {
		s.problem("template: the run record cannot be read: %v", err)
	}
	t.Checks = len(rec.GetCheck())
	t.RunSucceeded = rec.GetSucceeded()

	second, err := s.templateCopy(ctx)
	if err != nil {
		s.problem("template: %v", err)
		return t
	}
	elapsed, again, err := s.judgedRun(ctx, second)
	t.SecondJudgedRunSeconds = seconds(elapsed)
	s.progress("template: second full judged run %.1f s", t.SecondJudgedRunSeconds)
	if err != nil {
		s.problem("template: the second run: %v", err)
		return t
	}
	t.SecondRecordSHA256 = fmt.Sprintf("%x", sha256.Sum256(again))
	t.RecordsIdentical = bytes.Equal(record, again)
	if !t.RecordsIdentical {
		s.problem("template: the two judged runs gave different records (INV-00018): %v", lineDifferences(record, again))
	}
	return t
}

// ariadne-kadmou[smoke-leaves-a-clean-tree-and-no-root-owned-file|tests|kadmos://oikos/scenarios/2026/11/SC-00047-the-smoke-suite-leaves-a-clean-tree-and-no-root-owned-file.md]
// ariadne-kadmou[smoke-judged-run-writes-only-under-the-scratch-directory|tests|kadmos://oikos/invariants/2026/10/INV-00011-a-judged-run-writes-only-under-the-scratch-directory.md#Statement]
// ariadne-kadmou[smoke-files-belong-to-the-directory-owner|tests|kadmos://oikos/invariants/2026/10/INV-00012-files-a-run-creates-belong-to-the-directorys-owner.md#Statement]

// ownedDirectory copies the template into a directory a non-root user owns,
// calls every verifier once on it, validates it and runs its full judged run
// there, then requires that nothing changed outside .build/ but the
// documented pass-through exception and that every entry belongs to the
// directory's owner.
func (s *suite) ownedDirectory(ctx context.Context) ([]smokeresults.VerifierCall, smokeresults.OwnedDirectory) {
	calls := []smokeresults.VerifierCall{}
	o := smokeresults.OwnedDirectory{Mode: s.ownedMode, EntriesByOwner: map[string]int{}, NotOwnedByOwner: []string{}, ChangesOutsideScratch: []string{}, PassThroughExceptions: []string{}}
	dir, err := newOwnedDirectory(ctx, s.docker, s.ownedMode, s.work)
	if err != nil {
		s.problem("owned directory: %v", err)
		return calls, o
	}
	defer dir.remove(ctx)
	o.Owner = dir.owner()
	r, err := s.docker.entrypoint(ctx, dir.mount(), nil, "template")
	switch {
	case err != nil:
		s.problem("owned directory: %v", err)
		return calls, o
	case r.exit != 0:
		s.problem("owned directory: copying the template exited %d: %s", r.exit, r.output())
		return calls, o
	}
	if err := dir.baseline(ctx); err != nil {
		s.problem("owned directory: %v", err)
		return calls, o
	}

	for _, v := range verifierCalls {
		calls = append(calls, s.verifier(ctx, dir.mount(), v))
	}
	o.JudgedRunSucceeded = s.validatedJudgedRun(ctx, dir.mount())

	entries, changes, err := dir.inspect(ctx)
	if err != nil {
		s.problem("owned directory: %v", err)
		return calls, o
	}
	assessed := assessTree(dir.owner(), entries, changes)
	assessed.Mode, assessed.JudgedRunSucceeded = o.Mode, o.JudgedRunSucceeded
	for _, c := range assessed.ChangesOutsideScratch {
		s.problem("owned directory: %s changed outside .build/ (SC-00047, INV-00011)", c)
	}
	for _, e := range assessed.NotOwnedByOwner {
		s.problem("owned directory: %s does not belong to the directory's owner %s (SC-00047, INV-00012)", e, dir.owner())
	}
	s.progress("owned directory (%s, owner %s): %d entries, %d changes outside .build/, %d not owned by the owner",
		assessed.Mode, assessed.Owner, assessed.Entries, len(assessed.ChangesOutsideScratch), len(assessed.NotOwnedByOwner))
	return calls, assessed
}

func (s *suite) verifier(ctx context.Context, m mount, v verifierCall) smokeresults.VerifierCall {
	call := smokeresults.VerifierCall{Verifier: v.verifier, Arguments: v.args, KeyLine: v.keyLine.String()}
	r, err := s.docker.entrypoint(ctx, m, nil, append([]string{v.verifier}, v.args...)...)
	if err != nil {
		s.problem("verifier %s: %v", v.verifier, err)
		return call
	}
	call.Exit, call.Seconds = r.exit, seconds(r.elapsed)
	call.Passed = r.exit == 0 && v.keyLine.MatchString(r.output())
	if !call.Passed {
		s.problem("verifier %s exited %d, or printed no line matching %q: %s", v.verifier, r.exit, v.keyLine, r.output())
	}
	s.progress("verifier %s: exit %d in %.1f s", v.verifier, r.exit, call.Seconds)
	return call
}

func (s *suite) validatedJudgedRun(ctx context.Context, m mount) bool {
	v, err := s.docker.entrypoint(ctx, m, nil, "validate")
	if err != nil {
		s.problem("owned directory: %v", err)
		return false
	}
	if v.exit != 0 {
		s.problem("owned directory: validation exited %d: %s", v.exit, v.output())
		return false
	}
	r, err := s.docker.entrypoint(ctx, m, nil, "check", "*")
	if err != nil {
		s.problem("owned directory: %v", err)
		return false
	}
	if r.exit != 0 {
		s.problem("owned directory: the full judged run exited %d: %s", r.exit, r.output())
		return false
	}
	return true
}
