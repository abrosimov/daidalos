package judging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	vectorv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/vector/v0"
)

// VectorDir is the directory of the vectors a judged run writes, relative to
// the model directory: under the scratch directory, never kept (INV-00011).
const VectorDir = execution.ScratchDir + "/vectors"

const (
	vectorStimulus = "Drive the implementation with each step's event in step order and compare what it exposes after each event with that step's observation."
	reasonNoVector = "no vector could be projected from the trace"
)

// VectorPath is the vector of a check, relative to the model directory.
func VectorPath(checkID string) string {
	return VectorDir + "/" + checkID + ".json"
}

func (m Model) vectorFile(checkID string) string {
	return filepath.Join(m.Mount, filepath.FromSlash(m.Dir), filepath.FromSlash(VectorPath(checkID)))
}

// removeVector removes the vector a previous run left for the check, so that
// a vector on disk always comes from the latest run of its check.
func (m Model) removeVector(checkID string) error {
	if err := os.Remove(m.vectorFile(checkID)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("check %s: removing its previous vector %s: %w", checkID, VectorPath(checkID), err)
	}
	return nil
}

// vector projects a witness check's trace in written form onto the check's
// projection (D-047, D-064): the first state's observation is the situation,
// every later state gives one step, and a lasso is unrolled once. An error is
// a trace the projection cannot be applied to. Each claim names the
// construct in manifestFile, the manifest it is declared in.
func vector(c *modelv0.Check, trace *tracev0.Trace, manifestFile string) (*vectorv0.Vector, error) {
	p := c.GetProject()
	states := trace.GetState()
	if len(states) == 0 {
		return nil, errors.New("the run produced no trace of states")
	}
	for _, name := range []string{p.GetEventVar(), p.GetObservationVar()} {
		if _, ok := states[0].GetVariable()[name]; !ok {
			return nil, fmt.Errorf("the trace has no variable %s, which project names", name)
		}
	}
	visited := slices.Clone(states[1:])
	returnsTo, lasso, err := cycleStart(trace)
	if err != nil {
		return nil, err
	}
	if lasso {
		visited = append(visited, states[returnsTo-1])
	}
	steps := make([]*vectorv0.Step, 0, len(visited))
	for _, s := range visited {
		steps = append(steps, &vectorv0.Step{Event: s.GetVariable()[p.GetEventVar()], Observation: s.GetVariable()[p.GetObservationVar()]})
	}
	situation := states[0].GetVariable()[p.GetObservationVar()]
	outcome := situation
	if len(steps) > 0 {
		outcome = steps[len(steps)-1].GetObservation()
	}
	rationale := c.GetClaim()
	if lasso {
		rationale += " " + lassoSentence(trace, len(steps), returnsTo)
	}
	claims := make([]*vectorv0.ClaimReference, 0, len(c.GetConstructs()))
	for _, name := range c.GetConstructs() {
		claims = append(claims, &vectorv0.ClaimReference{Document: manifestFile, Invariant: name})
	}
	return &vectorv0.Vector{
		SchemaVersion:     string(vectorv0.File_daidalos_vector_v0_vector_proto.Package()),
		Name:              c.GetId(),
		Situation:         situation,
		Stimulus:          vectorStimulus,
		Step:              steps,
		ObservableOutcome: outcome,
		Rationale:         rationale,
		ClaimRef:          claims,
	}, nil
}

// cycleStart is the index, from 1, of the state a lasso returns to after its
// last state: `loop_to`, or the last state itself when the trace stutters.
func cycleStart(trace *tracev0.Trace) (int, bool, error) {
	n := len(trace.GetState())
	switch {
	case trace.LoopTo != nil:
		to := int(trace.GetLoopTo())
		if to < 1 || to > n {
			return 0, false, fmt.Errorf("the trace's loop returns to state %d of %d", to, n)
		}
		return to, true, nil
	case trace.GetStuttering():
		return n, true, nil
	}
	return 0, false, nil
}

// lassoSentence tells, in the rationale, where the unrolled behaviour repeats
// from, naming states by the step after which they hold.
func lassoSentence(trace *tracev0.Trace, last, returnsTo int) string {
	target := "the initial state"
	if returnsTo > 1 {
		target = fmt.Sprintf("the state after step %d", returnsTo-1)
	}
	if trace.LoopTo == nil {
		return fmt.Sprintf("The behaviour stutters for ever in its last state; step %d repeats %s once.", last, target)
	}
	return fmt.Sprintf("The behaviour is a lasso unrolled once: step %d returns to %s, from which the behaviour repeats.", last, target)
}

// writeVector writes the vector of a passed witness check that declares
// `project`, and notes it in the reason; a trace the projection does not fit
// fails the check instead.
func (r Request) writeVector(c *modelv0.Check, s *Snapshot, result *evidencev0.CheckResult, p produced) error {
	v, err := vector(c, p.trace, r.Model.Reading.File)
	if err != nil {
		result.Verdict = evidencev0.Verdict_VERDICT_FAIL
		result.Reason = reasonNoVector + ": " + err.Error()
		return nil
	}
	if v.Provenance, err = r.provenance(c, s); err != nil {
		return err
	}
	data, err := jsonform.Stable(v)
	if err != nil {
		return fmt.Errorf("check %s: laying out its vector: %w", c.GetId(), err)
	}
	file := r.Model.vectorFile(c.GetId())
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("check %s: creating %s: %w", c.GetId(), VectorDir, err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return fmt.Errorf("check %s: writing %s: %w", c.GetId(), VectorPath(c.GetId()), err)
	}
	result.Reason += "; its vector was written to " + VectorPath(c.GetId())
	return nil
}
