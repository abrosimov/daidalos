package judging

// ariadne-kadmou[result-states-its-reach|implements|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]

import (
	"fmt"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// The defaults of the pinned tools for a bound a check leaves out, as their
// help states them.
const (
	tlcDefaultDepth         = 100
	apalacheDefaultLength   = 10
	apalacheDefaultMaxRun   = 100
	quintRunDefaultMaxSteps = 20
	quintVerifyDefaultSteps = 10
)

const noDeadlock = "; deadlock not checked"

// Reach is how far the check's result reaches, or nil when the tool did not
// finish by itself.
func Reach(c *modelv0.Check, o *evidencev0.ObservedOutcome) *evidencev0.Reach {
	if o == nil || o.GetTimedOut() || o.GetExit() == nil {
		return nil
	}
	static := func(what string) *evidencev0.Reach {
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_STATIC, Extent: what + "; no behaviour explored"}
	}
	bounded := func(extent string) *evidencev0.Reach {
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_BOUNDED, Extent: extent}
	}
	sampled := func(extent string) *evidencev0.Reach {
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_SAMPLED, Extent: extent}
	}
	switch c.GetTool() {
	case modelv0.Tool_TOOL_SANY:
		return static("the module parses")
	case modelv0.Tool_TOOL_PLUSCAL:
		return static("the committed translation")
	case modelv0.Tool_TOOL_TLAPS:
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_PROVED, Extent: "every behaviour of every instance the proof's assumptions admit"}
	case modelv0.Tool_TOOL_TLC:
		return tlcReach(c, o)
	case modelv0.Tool_TOOL_APALACHE:
		a := c.GetApalache()
		if a == nil {
			a = &modelv0.ApalacheOptions{}
		}
		deadlock := ""
		if a.Deadlock != nil && !a.GetDeadlock() {
			deadlock = noDeadlock
		}
		switch c.GetMode() {
		case modelv0.Mode_MODE_TYPECHECK:
			return static("the module typechecks")
		case modelv0.Mode_MODE_CHECK:
			return bounded(fmt.Sprintf("every behaviour of up to %d steps%s", or(a.Length, apalacheDefaultLength), deadlock))
		case modelv0.Mode_MODE_SIMULATE:
			return sampled(fmt.Sprintf("%d runs of up to %d steps, no seed%s", or(a.MaxRun, apalacheDefaultMaxRun), or(a.Length, apalacheDefaultLength), deadlock))
		case modelv0.Mode_MODE_TEST:
			return bounded(fmt.Sprintf("one step of %s from every state %s admits", a.GetAction(), a.GetBefore()))
		}
	case modelv0.Tool_TOOL_QUINT:
		q := c.GetQuint()
		if q == nil {
			q = &modelv0.QuintOptions{}
		}
		switch c.GetMode() {
		case modelv0.Mode_MODE_TYPECHECK:
			return static("the module typechecks")
		case modelv0.Mode_MODE_TRANSLATION_CURRENT:
			return static("the committed generated module")
		case modelv0.Mode_MODE_TEST:
			return sampled(fmt.Sprintf("%d %s of each test, seed %d", q.GetMaxSamples(), plural(uint64(q.GetMaxSamples()), "sample", "samples"), q.GetSeed()))
		case modelv0.Mode_MODE_SIMULATE:
			return sampled(fmt.Sprintf("%d %s of up to %d steps, seed %d%s", q.GetMaxSamples(), plural(uint64(q.GetMaxSamples()), "run", "runs"), or(q.MaxSteps, quintRunDefaultMaxSteps), q.GetSeed(), noDeadlock))
		case modelv0.Mode_MODE_CHECK:
			return bounded(fmt.Sprintf("every behaviour of up to %d steps", or(q.MaxSteps, quintVerifyDefaultSteps)))
		}
	}
	return nil
}

func tlcReach(c *modelv0.Check, o *evidencev0.ObservedOutcome) *evidencev0.Reach {
	deadlock := ""
	if c.GetDeadlockReason() != "" {
		deadlock = noDeadlock
	}
	if c.GetMode() == modelv0.Mode_MODE_SIMULATE {
		s := c.GetSimulate()
		if s == nil {
			s = &modelv0.SimulateOptions{}
		}
		runs := fmt.Sprintf("behaviours of up to %d steps until the deadline", or(s.Depth, tlcDefaultDepth))
		if s.Traces != nil {
			runs = fmt.Sprintf("%d %s of up to %d steps", s.GetTraces(), plural(s.GetTraces(), "behaviour", "behaviours"), or(s.Depth, tlcDefaultDepth))
		}
		return &evidencev0.Reach{
			Kind:   evidencev0.ReachKind_REACH_KIND_SAMPLED,
			Extent: fmt.Sprintf("%s, seed %d%s", runs, s.GetSeed(), deadlock),
		}
	}
	var counts []string
	n := o.GetCounts()
	if n == nil {
		n = &evidencev0.StateCounts{}
	}
	if n := n.DistinctStates; n != nil {
		counts = append(counts, fmt.Sprintf("%d distinct states", *n))
	}
	if d := n.Depth; d != nil {
		counts = append(counts, fmt.Sprintf("depth %d", *d))
	}
	extent := "every reachable state of " + c.GetConfig()
	if o.GetOutcomeClass() != evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS {
		extent = "the states of " + c.GetConfig() + " explored before TLC stopped"
	}
	if len(counts) > 0 {
		extent += " (" + strings.Join(counts, ", ") + ")"
	}
	return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_EXHAUSTIVE, Extent: extent + deadlock}
}

func or(v *uint32, def uint32) uint32 {
	if v == nil {
		return def
	}
	return *v
}

func plural(n uint64, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
