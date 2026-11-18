package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
)

const (
	fixtureFile = "fixture.json"
	capturedDir = "captured"
)

// Suites: the outcomes of D-028's vocabulary, the outcomes outside it, and
// the mutation suite of the domain analysis's quality metrics.
const (
	suiteVocabulary = "vocabulary"
	suiteOutside    = "outside"
	suiteMutation   = "mutation"
)

// modes are the glossary's modes per tool; COVERAGE is left out until OQ-005
// is answered.
var modes = map[string][]string{
	"SANY":     {"PARSE"},
	"PLUSCAL":  {"TRANSLATION_CURRENT"},
	"TLC":      {"EXHAUSTIVE", "SIMULATE"},
	"APALACHE": {"TYPECHECK", "CHECK", "SIMULATE", "TEST"},
	"TLAPS":    {"PROVE"},
}

// classes are the observed classes of the glossary (the expected-outcome
// classes, UNREAD and ERROR), and TIMED_OUT for a run stopped at its
// deadline, which the glossary records as e.timedOut rather than as a class.
var classes = []string{
	"HOLDS", "PROVED", "PARSES", "TYPECHECKS", "CURRENT",
	"INVARIANT_VIOLATED", "PROPERTY_VIOLATED", "DEADLOCK", "ASSUMPTION_VIOLATED", "ASSERTION_VIOLATED",
	"UNREAD", "ERROR", "TIMED_OUT",
}

var verdicts = []string{"FAIL", "INCONCLUSIVE"}

var namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Fixture is one fixture directory's fixture.json: what the fixture shows and
// the runs that capture it.
type Fixture struct {
	ID  string `json:"-"`
	Dir string `json:"-"`

	Suite    string   `json:"suite"`
	Tool     string   `json:"tool"`
	Mode     string   `json:"mode"`
	Class    string   `json:"class"`
	Violates []string `json:"violates,omitempty"`
	Outcome  string   `json:"outcome"`
	Purpose  string   `json:"purpose"`
	// Declared and Verdict belong to a mutation: the outcome the unmutated
	// check declares and the verdict a judge must give on the capture.
	Declared *Declared `json:"declared,omitempty"`
	Verdict  string    `json:"verdict,omitempty"`
	Runs     []Run     `json:"runs"`
}

type Declared struct {
	Class    string `json:"class"`
	Violates string `json:"violates,omitempty"`
}

// Run is one command of a fixture. Args follow the image name of the
// pass-through form; Entrypoint, when set, replaces the image's entrypoint so
// that a tool's behaviour without the injected defaults can be seen.
type Run struct {
	Name           string   `json:"name"`
	Entrypoint     string   `json:"entrypoint,omitempty"`
	Args           []string `json:"args"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
	Exit           int      `json:"exit"`
	KeyLines       []string `json:"key_lines"`
}

func (r Run) PassThrough() bool { return r.Entrypoint == "" }

func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("trailing data after the JSON value")
	}
	return nil
}

func loadFixture(dir string) (Fixture, error) {
	data, err := os.ReadFile(filepath.Join(dir, fixtureFile))
	if err != nil {
		return Fixture{}, err
	}
	var f Fixture
	if err := decodeStrict(data, &f); err != nil {
		return Fixture{}, fmt.Errorf("%s: %w", filepath.Join(dir, fixtureFile), err)
	}
	f.ID = filepath.Base(dir)
	f.Dir = dir
	if err := f.validate(); err != nil {
		return Fixture{}, fmt.Errorf("%s: %w", filepath.Join(dir, fixtureFile), err)
	}
	return f, nil
}

func (f Fixture) validate() error {
	var errs []error
	fail := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if !namePattern.MatchString(f.ID) {
		fail("fixture id %q is not lowercase kebab-case", f.ID)
	}
	if !slices.Contains([]string{suiteVocabulary, suiteOutside, suiteMutation}, f.Suite) {
		fail("suite %q is not vocabulary, outside or mutation", f.Suite)
	}
	toolModes, ok := modes[f.Tool]
	if !ok {
		fail("tool %q names no tool", f.Tool)
	} else if !slices.Contains(toolModes, f.Mode) {
		fail("mode %q is not a mode of %s", f.Mode, f.Tool)
	}
	if !slices.Contains(classes, f.Class) {
		fail("class %q is not an observed class", f.Class)
	}
	if f.Outcome == "" || f.Purpose == "" {
		fail("outcome and purpose are required")
	}
	if f.Suite == suiteMutation {
		if f.Declared == nil || !slices.Contains(classes, f.Declared.Class) {
			fail("a mutation declares the class of the check it mutates")
		}
		if !slices.Contains(verdicts, f.Verdict) {
			fail("a mutation's verdict is FAIL or INCONCLUSIVE, not %q", f.Verdict)
		}
	} else if f.Declared != nil || f.Verdict != "" {
		fail("only a mutation carries declared and verdict")
	}
	if len(f.Runs) == 0 {
		fail("a fixture has at least one run")
	}
	seen := map[string]bool{}
	for _, r := range f.Runs {
		if !namePattern.MatchString(r.Name) || seen[r.Name] {
			fail("run name %q is not kebab-case or not unique", r.Name)
		}
		seen[r.Name] = true
		if len(r.Args) == 0 {
			fail("run %s has no arguments", r.Name)
		}
		if r.Entrypoint != "" && !path.IsAbs(r.Entrypoint) {
			fail("run %s: entrypoint %q is not an absolute path in the image", r.Name, r.Entrypoint)
		}
		if r.TimeoutSeconds < 0 || r.Exit < 0 || r.Exit > 255 {
			fail("run %s: timeout or exit out of range", r.Name)
		}
		if len(r.KeyLines) == 0 {
			fail("run %s names no key line", r.Name)
		}
	}
	return errors.Join(errs...)
}

// loadFixtures reads every fixture directory under root, in name order.
func loadFixtures(root string) ([]Fixture, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var fixtures []Fixture
	var errs []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, fixtureFile)); errors.Is(err, os.ErrNotExist) {
			continue
		}
		f, err := loadFixture(dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		fixtures = append(fixtures, f)
	}
	sort.Slice(fixtures, func(i, j int) bool { return fixtures[i].ID < fixtures[j].ID })
	return fixtures, errors.Join(errs...)
}

// modelFiles are the regular files of a fixture directory that a run copies
// into its working directory: everything at the top level except fixture.json.
func modelFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.Type().IsRegular() && e.Name() != fixtureFile {
			files = append(files, e.Name())
		}
	}
	return files, nil
}
