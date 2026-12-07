package judging

import (
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/abrosimov/daidalos/internal/execution"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// DefaultTimeout is a check's deadline in seconds when it declares none.
const DefaultTimeout = 900

// The fingerprint polynomial and seed of every judged TLC run, so that the
// fingerprint function and the banner are the same on every run (D-062); a
// simulation's own seed takes the seed's place.
const (
	tlcFingerprint = 1
	tlcSeed        = "1"
)

// The files of one check's run, in its directory under the scratch.
const (
	stdoutFile      = "stdout.txt"
	stderrFile      = "stderr.txt"
	tlcTraceFile    = "trace.json"
	stateGraphFile  = "state-graph.dot"
	apalacheOutDir  = "apalache-out"
	translationDir  = "translation"
	itfFile         = "violation.itf.json"
	apalacheRunGlob = "*/*/" + itfFile
	// quintTraceFile is the ITF trace quint run and quint verify write.
	quintTraceFile = "trace.itf.json"
)

// quintVerbosity keeps Quint to its verdict and the names of what it found
// violated; above it, Quint prints an example run and Apalache's log.
const quintVerbosity = "1"

func Timeout(c *modelv0.Check) uint32 {
	if c.Timeout != nil {
		return c.GetTimeout()
	}
	return DefaultTimeout
}

// Workers is TLC's worker count: one for an expected violation and a
// simulation, whatever the check declares (D-038), the declared count or one
// otherwise.
func Workers(c *modelv0.Check) uint32 {
	if c.GetExpect().GetViolation() != nil || c.GetMode() != modelv0.Mode_MODE_EXHAUSTIVE || c.Workers == nil {
		return 1
	}
	return c.GetWorkers()
}

// Invocation is one check's run of its tool, for the starter to run through
// the image's execution path with its pass-through defaults.
type Invocation struct {
	CheckID  string
	Verifier execution.Verifier
	// Args are the tool's arguments, before the defaults are added.
	Args []string
	// Dir is the directory the tool runs in: the model directory of the
	// snapshot, or the check's own directory for a translation.
	Dir        string
	ModulePath []string
	Heap       string
	Deadline   time.Duration
}

// invocation is the run of check c on the snapshot, with its files under
// checkDir.
func invocation(c *modelv0.Check, s *Snapshot, checkDir string) (Invocation, error) {
	inv := Invocation{
		CheckID:    c.GetId(),
		Dir:        s.Dir,
		ModulePath: s.SearchPath,
		Heap:       c.GetHeap(),
		Deadline:   time.Duration(Timeout(c)) * time.Second,
	}
	switch c.GetTool() {
	case modelv0.Tool_TOOL_SANY:
		inv.Verifier, inv.Args = execution.SANY, []string{c.GetModule()}
	case modelv0.Tool_TOOL_PLUSCAL:
		inv.Verifier, inv.Dir = execution.PlusCal, filepath.Join(checkDir, translationDir)
		inv.Args = []string{path.Base(c.GetModule())}
	case modelv0.Tool_TOOL_TLC:
		inv.Verifier, inv.Args = execution.TLC, tlcArgs(c, checkDir)
	case modelv0.Tool_TOOL_APALACHE:
		args, err := apalacheArgs(c, checkDir)
		if err != nil {
			return Invocation{}, err
		}
		inv.Verifier, inv.Args = execution.Apalache, args
	case modelv0.Tool_TOOL_TLAPS:
		inv.Verifier, inv.Args = execution.TLAPS, []string{c.GetModule()}
	case modelv0.Tool_TOOL_QUINT:
		args, err := quintArgs(c, checkDir)
		if err != nil {
			return Invocation{}, err
		}
		inv.Verifier, inv.Args = execution.Quint, args
	default:
		return Invocation{}, fmt.Errorf("check %s: the tool %s has no judged run", c.GetId(), c.GetTool())
	}
	return inv, nil
}

// tlcArgs reads the outcome from -tool, writes the trace for a later reader
// with -dumpTrace, and pins the worker count, the fingerprint and the seed.
func tlcArgs(c *modelv0.Check, checkDir string) []string {
	sim := c.GetSimulate()
	if sim == nil {
		sim = &modelv0.SimulateOptions{}
	}
	seed := tlcSeed
	if sim.Seed != nil {
		seed = strconv.FormatInt(sim.GetSeed(), 10)
	}
	args := []string{
		"-tool",
		"-dumpTrace", "json", filepath.Join(checkDir, tlcTraceFile),
		"-workers", strconv.FormatUint(uint64(Workers(c)), 10),
		"-fp", strconv.Itoa(tlcFingerprint),
		"-seed", seed,
	}
	if c.GetMode() == modelv0.Mode_MODE_SIMULATE {
		if sim.Traces != nil {
			args = append(args, "-simulate", "num="+strconv.FormatUint(sim.GetTraces(), 10))
		} else {
			args = append(args, "-simulate")
		}
		if sim.Depth != nil {
			args = append(args, "-depth", strconv.FormatUint(uint64(sim.GetDepth()), 10))
		}
	}
	if c.GetDumpDot() {
		args = append(args, "-dump", "dot", filepath.Join(checkDir, stateGraphFile))
	}
	return append(args, "-config", c.GetConfig(), c.GetModule())
}

func apalacheArgs(c *modelv0.Check, checkDir string) ([]string, error) {
	a := c.GetApalache()
	if a == nil {
		a = &modelv0.ApalacheOptions{}
	}
	outDir := "--out-dir=" + filepath.Join(checkDir, apalacheOutDir)
	joined := func(option string, values []string) []string {
		if len(values) == 0 {
			return nil
		}
		return []string{option + "=" + strings.Join(values, ",")}
	}
	named := func(option, value string) []string {
		if value == "" {
			return nil
		}
		return []string{option + "=" + value}
	}
	switch c.GetMode() {
	case modelv0.Mode_MODE_TYPECHECK:
		return []string{"typecheck", outDir, c.GetModule()}, nil
	case modelv0.Mode_MODE_TEST:
		args := append([]string{"test"}, named("--cinit", a.GetCinit())...)
		return append(args, outDir, c.GetModule(), a.GetBefore(), a.GetAction(), a.GetAssertion()), nil
	case modelv0.Mode_MODE_CHECK, modelv0.Mode_MODE_SIMULATE:
		command := "check"
		if c.GetMode() == modelv0.Mode_MODE_SIMULATE {
			command = "simulate"
		}
		args := []string{command}
		args = append(args, named("--init", a.GetInit())...)
		args = append(args, named("--next", a.GetNext())...)
		args = append(args, named("--cinit", a.GetCinit())...)
		args = append(args, joined("--inv", a.GetInv())...)
		args = append(args, joined("--temporal", a.GetTemporal())...)
		if a.Length != nil {
			args = append(args, "--length="+strconv.FormatUint(uint64(a.GetLength()), 10))
		}
		if a.MaxRun != nil {
			args = append(args, "--max-run="+strconv.FormatUint(uint64(a.GetMaxRun()), 10))
		}
		if a.Deadlock != nil && !a.GetDeadlock() {
			args = append(args, "--no-deadlock")
		}
		return append(args, outDir, c.GetModule()), nil
	}
	return nil, fmt.Errorf("check %s: Apalache has no mode %s", c.GetId(), c.GetMode())
}

// quintArgs runs one Quint subcommand per mode (D-078). The simulator runs
// on one thread with the Rust evaluator, so that a seed gives one trace;
// compile writes the generated module to standard output, which the reader
// compares with the committed one.
func quintArgs(c *modelv0.Check, checkDir string) ([]string, error) {
	q := c.GetQuint()
	if q == nil {
		q = &modelv0.QuintOptions{}
	}
	named := func(option, value string) []string {
		if value == "" {
			return nil
		}
		return []string{option + "=" + value}
	}
	number := func(option string, set bool, value uint64) []string {
		if !set {
			return nil
		}
		return []string{option + "=" + strconv.FormatUint(value, 10)}
	}
	verbosity := "--verbosity=" + quintVerbosity
	trace := "--out-itf=" + filepath.Join(checkDir, quintTraceFile)
	invariants := func() []string {
		if len(q.GetInvariant()) == 0 {
			return nil
		}
		return append([]string{"--invariants"}, q.GetInvariant()...)
	}
	switch c.GetMode() {
	case modelv0.Mode_MODE_TYPECHECK:
		return []string{"typecheck", c.GetModule()}, nil
	case modelv0.Mode_MODE_TEST:
		args := []string{"test", c.GetModule()}
		args = append(args, named("--main", q.GetMain())...)
		args = append(args, named("--match", q.GetMatch())...)
		args = append(args, number("--max-samples", q.MaxSamples != nil, uint64(q.GetMaxSamples()))...)
		args = append(args, number("--seed", q.Seed != nil, q.GetSeed())...)
		return append(args, verbosity), nil
	case modelv0.Mode_MODE_SIMULATE, modelv0.Mode_MODE_CHECK:
		args := []string{"verify", c.GetModule()}
		if c.GetMode() == modelv0.Mode_MODE_SIMULATE {
			args = []string{"run", c.GetModule(), "--backend=rust", "--n-threads=1"}
		}
		args = append(args, named("--main", q.GetMain())...)
		args = append(args, named("--init", q.GetInit())...)
		args = append(args, named("--step", q.GetStep())...)
		args = append(args, number("--max-steps", q.MaxSteps != nil, uint64(q.GetMaxSteps()))...)
		args = append(args, number("--max-samples", q.MaxSamples != nil, uint64(q.GetMaxSamples()))...)
		args = append(args, number("--seed", q.Seed != nil, q.GetSeed())...)
		args = append(args, verbosity, trace)
		// --invariants takes every argument after it, so it comes last.
		return append(args, invariants()...), nil
	case modelv0.Mode_MODE_TRANSLATION_CURRENT:
		args := []string{"compile", c.GetModule(), "--target=tlaplus"}
		args = append(args, named("--main", q.GetMain())...)
		args = append(args, named("--init", q.GetInit())...)
		args = append(args, named("--step", q.GetStep())...)
		args = append(args, named("--invariant", strings.Join(q.GetInvariant(), ","))...)
		args = append(args, named("--temporal", strings.Join(q.GetTemporal(), ","))...)
		return append(args, verbosity), nil
	}
	return nil, fmt.Errorf("check %s: Quint has no mode %s", c.GetId(), c.GetMode())
}
