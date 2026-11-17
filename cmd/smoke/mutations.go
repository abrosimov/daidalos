package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

// Beside each mutation fixture's model: the manifest that declares its check,
// and, for a mutation validation refuses before anything runs, the findings
// it must report.
const (
	judgedDir    = "judged"
	manifestFile = "manifest.txtpb"
	findingsFile = "findings.txt"
	fixtureFile  = "fixture.json"
)

const (
	outcomeJudged  = "judged"
	outcomeRefused = "refused"
)

// mutationFixture is what the suite reads of a fixture.json; the capture
// program owns the file and reads it strictly.
type mutationFixture struct {
	Suite    string `json:"suite"`
	Declared struct {
		Class    string `json:"class"`
		Violates string `json:"violates"`
	} `json:"declared"`
	Verdict string `json:"verdict"`
}

// mutationFixtures are the directories under root whose fixture.json is of
// the mutation suite, in name order.
func mutationFixtures(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("listing the fixtures in %s: %w", root, err)
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		f, err := readFixture(filepath.Join(root, e.Name()))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if f.Suite == "mutation" {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	return dirs, nil
}

func readFixture(dir string) (mutationFixture, error) {
	var f mutationFixture
	data, err := os.ReadFile(filepath.Join(dir, fixtureFile))
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("reading %s: %w", filepath.Join(dir, fixtureFile), err)
	}
	return f, nil
}

// stageMutation lays the fixture's model out as a model directory: its
// top-level files but fixture.json, as the capture program copies them, and
// its manifest. It returns the id of the check that declares the fixture's
// declared outcome and the findings validation must report, if any.
func stageMutation(fixtureDir, modelDir string, f mutationFixture) (string, *string, error) {
	entries, err := os.ReadDir(fixtureDir)
	if err != nil {
		return "", nil, fmt.Errorf("listing %s: %w", fixtureDir, err)
	}
	for _, e := range entries {
		if e.Type().IsRegular() && e.Name() != fixtureFile {
			if err := copyFile(filepath.Join(fixtureDir, e.Name()), filepath.Join(modelDir, e.Name())); err != nil {
				return "", nil, err
			}
		}
	}
	manifest := filepath.Join(fixtureDir, judgedDir, manifestFile)
	if err := copyFile(manifest, filepath.Join(modelDir, manifestFile)); err != nil {
		return "", nil, fmt.Errorf("a mutation is run as a judged check from %s/%s: %w", judgedDir, manifestFile, err)
	}
	id, err := declaringCheck(manifest, f)
	if err != nil {
		return "", nil, err
	}
	findings, err := os.ReadFile(filepath.Join(fixtureDir, judgedDir, findingsFile))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return id, nil, nil
	case err != nil:
		return "", nil, fmt.Errorf("reading the expected findings: %w", err)
	}
	text := string(findings)
	return id, &text, nil
}

// declaringCheck is the one check of the manifest whose expected outcome is
// the fixture's declared one: the check the mutation mutates.
func declaringCheck(manifest string, f mutationFixture) (string, error) {
	data, err := os.ReadFile(manifest)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", manifest, err)
	}
	var m modelv0.Manifest
	if err := prototext.Unmarshal(data, &m); err != nil {
		return "", fmt.Errorf("reading %s: %w", manifest, err)
	}
	var ids []string
	for _, c := range m.GetCheck() {
		if declares(c.GetExpect(), f.Declared.Class, f.Declared.Violates) {
			ids = append(ids, c.GetId())
		}
	}
	if len(ids) != 1 {
		return "", fmt.Errorf("%s: %d checks declare %s %s, where exactly one must", manifest, len(ids), f.Declared.Class, f.Declared.Violates)
	}
	return ids[0], nil
}

func declares(e *modelv0.ExpectedOutcome, class, violates string) bool {
	if v := e.GetViolation(); v != nil {
		return strings.TrimPrefix(v.GetClass().String(), "VIOLATION_CLASS_") == class && v.GetViolates() == violates
	}
	return violates == "" && strings.TrimPrefix(e.GetHolding().String(), "HOLDING_CLASS_") == class
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		return fmt.Errorf("copying %s: %w", from, err)
	}
	return nil
}

// ariadne-kadmou[smoke-mutations-are-never-judged-pass|tests|kadmos://oikos/invariants/2026/10/INV-00001-a-check-passes-only-on-its-declared-outcome-and-property.md#Statement]

// assessMutation states what the judged run of a mutation's check gave and
// every way it falls short: a mutation is never judged pass, its verdict is
// the fixture's, and that verdict comes from the outcome rather than from a
// missing kept counterexample, which would hide a false pass. A mutation that
// validation refuses must report exactly the expected findings.
func assessMutation(m *smokeresults.Mutation, findings *string, r ran, record []byte) []string {
	m.Exit = r.exit
	m.Findings = []string{}
	if findings != nil {
		m.Outcome = outcomeRefused
		m.Findings = strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
		var problems []string
		if r.exit != int(execution.ExitInvalidManifest) {
			problems = append(problems, fmt.Sprintf("exited %d where validation must refuse it with %d: %s", r.exit, execution.ExitInvalidManifest, r.output()))
		}
		if r.stdout != *findings {
			problems = append(problems, fmt.Sprintf("validation reported %q where %s/%s expects %q", r.stdout, judgedDir, findingsFile, *findings))
		}
		m.Passed = len(problems) == 0
		return problems
	}
	m.Outcome = outcomeJudged
	if r.exit != int(execution.ExitJudgedRunFailed) {
		return []string{fmt.Sprintf("exited %d where a judged run that does not pass exits %d: %s", r.exit, execution.ExitJudgedRunFailed, r.output())}
	}
	var rec evidencev0.RunRecord
	if err := protojson.Unmarshal(record, &rec); err != nil {
		return []string{"its run record cannot be read: " + err.Error()}
	}
	if len(rec.GetCheck()) != 1 || rec.GetCheck()[0].GetId() != m.Check {
		return []string{fmt.Sprintf("its record holds %d checks where it must hold exactly %s", len(rec.GetCheck()), m.Check)}
	}
	c := rec.GetCheck()[0]
	m.Verdict = strings.TrimPrefix(c.GetVerdict().String(), "VERDICT_")
	m.Reason = c.GetReason()
	var problems []string
	if c.GetVerdict() == evidencev0.Verdict_VERDICT_PASS {
		problems = append(problems, "judged pass: "+c.GetReason())
	} else if m.Verdict != m.DeclaredVerdict {
		problems = append(problems, fmt.Sprintf("judged %s where the fixture expects %s: %s", m.Verdict, m.DeclaredVerdict, c.GetReason()))
	}
	if k := c.GetKept().GetOutcome(); k != evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE {
		problems = append(problems, fmt.Sprintf("its verdict was reached through the kept counterexample (%s), not the outcome: %s", k, c.GetReason()))
	}
	m.Passed = len(problems) == 0
	return problems
}

func (s *suite) mutations(ctx context.Context) []smokeresults.Mutation {
	dirs, err := mutationFixtures(s.fixtures)
	if err != nil {
		s.problem("mutations: %v", err)
		return []smokeresults.Mutation{}
	}
	if len(dirs) == 0 {
		s.problem("mutations: %s holds no fixture of the mutation suite", s.fixtures)
	}
	results := []smokeresults.Mutation{}
	for _, dir := range dirs {
		results = append(results, s.mutation(ctx, dir))
	}
	return results
}

func (s *suite) mutation(ctx context.Context, fixtureDir string) smokeresults.Mutation {
	m := smokeresults.Mutation{Fixture: filepath.Base(fixtureDir), Findings: []string{}}
	fail := func(format string, a ...any) smokeresults.Mutation {
		s.problem("mutation %s: "+format, append([]any{m.Fixture}, a...)...)
		return m
	}
	f, err := readFixture(fixtureDir)
	if err != nil {
		return fail("%v", err)
	}
	m.DeclaredVerdict = f.Verdict
	model, err := os.MkdirTemp(s.work, m.Fixture+"-")
	if err != nil {
		return fail("creating its model directory: %v", err)
	}
	id, findings, err := stageMutation(fixtureDir, model, f)
	if err != nil {
		return fail("%v", err)
	}
	m.Check = id

	r, err := s.docker.entrypoint(ctx, mount{hostDir: model}, nil, "check", id)
	if err != nil {
		return fail("%v", err)
	}

	record, err := os.ReadFile(filepath.Join(model, filepath.FromSlash(judging.RecordFile)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fail("reading its run record: %v", err)
	}
	for _, p := range assessMutation(&m, findings, r, record) {
		s.problem("mutation %s: %s", m.Fixture, p)
	}
	s.progress("mutation %s: %s in %.1f s", m.Fixture, strings.TrimSpace(m.Outcome+" "+m.Verdict), seconds(r.elapsed))
	return m
}
