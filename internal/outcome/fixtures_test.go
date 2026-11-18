package outcome_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/outcome"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

const (
	fixtureCount = 54
	runCount     = 101
	timedOut     = "TIMED_OUT"
)

type fixture struct {
	id       string
	dir      string
	Tool     string   `json:"tool"`
	Class    string   `json:"class"`
	Violates []string `json:"violates"`
	Declared *struct {
		Class    string `json:"class"`
		Violates string `json:"violates"`
	} `json:"declared"`
	Verdict string `json:"verdict"`
	Runs    []struct {
		Name       string   `json:"name"`
		Entrypoint string   `json:"entrypoint"`
		Args       []string `json:"args"`
	} `json:"runs"`
}

type capture struct {
	Exit     uint32 `json:"exit"`
	TimedOut bool   `json:"timed_out"`
}

func loadFixtures(t *testing.T) []fixture {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(repositoryRoot, "fixtures", "*", "fixture.json"))
	require.NoError(t, err)
	fixtures := make([]fixture, 0, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		require.NoError(t, err)
		var f fixture
		require.NoError(t, json.Unmarshal(data, &f), p)
		f.dir = filepath.Dir(p)
		f.id = filepath.Base(f.dir)
		fixtures = append(fixtures, f)
	}
	return fixtures
}

func readCaptured(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	return data
}

// skipReason says why a run is not read by a judged check's reader: TLC is
// judged from its `-tool` output, and tlapm's `--help` run proves nothing.
func skipReason(tool string, args []string, deadline bool) string {
	switch {
	case tool == "TLC" && !slices.Contains(args, "-tool") && !deadline:
		return "TLC is read from its -tool output; this run printed the plain report"
	case tool == "TLAPS" && !slices.ContainsFunc(args, func(a string) bool { return strings.HasSuffix(a, ".tla") }):
		return "the run names no module and proves nothing"
	}
	return ""
}

type observation struct {
	observed *evidencev0.ObservedOutcome
	report   string
}

func observe(t *testing.T, f fixture, runDir string, args []string, run outcome.Run) observation {
	t.Helper()
	stdout := readCaptured(t, runDir, "stdout.txt")
	stderr := readCaptured(t, runDir, "stderr.txt")
	report := string(stdout) + string(stderr)
	var o *evidencev0.ObservedOutcome
	var err error
	switch f.Tool {
	case "SANY":
		o, err = outcome.ReadSANY(stdout, stderr, run)
	case "PLUSCAL":
		module := args[len(args)-1]
		committed := readCaptured(t, f.dir, module)
		retranslated := readCaptured(t, filepath.Join(runDir, "files"), module)
		if retranslated == nil {
			retranslated = committed
		}
		o, err = outcome.ReadPlusCal(stdout, stderr, committed, retranslated, run)
	case "TLC":
		var modules [][]byte
		paths, globErr := filepath.Glob(filepath.Join(f.dir, "*.tla"))
		require.NoError(t, globErr)
		for _, p := range paths {
			modules = append(modules, readCaptured(t, f.dir, filepath.Base(p)))
			report += string(modules[len(modules)-1])
		}
		o, _, err = outcome.ReadTLC(stdout, modules, run)
	case "APALACHE":
		o, err = outcome.ReadApalache(stdout, run)
	case "TLAPS":
		o, err = outcome.ReadTLAPM(stdout, stderr, run)
	default:
		t.Fatalf("fixture %s names no tool a reader reads", f.id)
	}
	require.NoError(t, err)
	return observation{observed: o, report: report}
}

func classOf(o *evidencev0.ObservedOutcome) string {
	if o.GetTimedOut() {
		return timedOut
	}
	return strings.TrimPrefix(o.GetOutcomeClass().String(), "OUTCOME_CLASS_")
}

// ariadne-kadmou[readers-name-only-from-the-report|tests|kadmos://oikos/invariants/2026/10/INV-00006-a-violated-property-is-named-only-from-the-tools-report.md#Statement]
func TestEveryReaderObservesTheClassItsFixtureRecords(t *testing.T) {
	fixtures := loadFixtures(t)
	require.Len(t, fixtures, fixtureCount)

	runs := 0
	for _, f := range fixtures {
		t.Run(f.id, func(t *testing.T) {
			read := 0
			for _, r := range f.Runs {
				runs++
				runDir := filepath.Join(f.dir, "captured", r.Name)
				var c capture
				require.NoError(t, json.Unmarshal(readCaptured(t, runDir, "run.json"), &c))
				if reason := skipReason(f.Tool, r.Args, c.TimedOut); reason != "" {
					t.Logf("run %s not read: %s", r.Name, reason)
					continue
				}
				read++
				run := outcome.Run{
					Entrypoint:       r.Entrypoint,
					Arguments:        r.Args,
					WorkingDirectory: "/work",
					Exit:             &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: c.Exit}},
					DeadlineReached:  c.TimedOut,
				}

				got := observe(t, f, runDir, r.Args, run)

				require.Equal(t, f.Class, classOf(got.observed), "run %s", r.Name)
				// A fixture records what is violated, which the report may not identify (SC-00031).
				if len(f.Violates) > 0 && len(got.observed.GetNamed()) > 0 {
					require.Equal(t, sortedCopy(f.Violates), got.observed.GetNamed(), "run %s", r.Name)
				}
				for _, name := range got.observed.GetNamed() {
					require.Contains(t, got.report, name, "run %s: %q is named but appears nowhere in what the tool printed or the module", r.Name, name)
				}
				if f.Declared != nil {
					requireMutationDiffers(t, f, got.observed)
				}
			}
			require.Positive(t, read, "a reader reads at least one run of every fixture")
		})
	}
	require.Equal(t, runCount, runs)
}

func requireMutationDiffers(t *testing.T, f fixture, o *evidencev0.ObservedOutcome) {
	t.Helper()
	matches := !o.GetTimedOut() &&
		classOf(o) == f.Declared.Class &&
		slices.Equal(o.GetNamed(), []string{f.Declared.Violates})
	require.False(t, matches, "the mutation's observed outcome equals the declared one")
	switch f.Verdict {
	case "INCONCLUSIVE":
		require.True(t, o.GetTimedOut(), "only a timeout is inconclusive")
	case "FAIL":
		require.False(t, o.GetTimedOut(), "a timeout is not a failure")
	}
}

func sortedCopy(names []string) []string {
	return slices.Sorted(slices.Values(names))
}
