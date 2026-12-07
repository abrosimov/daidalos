package judging

// ariadne-kadmou[write-each-results-reach|implements|kadmos://oikos/decisions/2026/12/D-082-every-result-line-states-how-far-its-result-reaches.md]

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
// finish by itself or reported no outcome its mode can reach with: an error,
// an unread report, or a class the mode does not admit. A static or proved
// reach is stated only on the outcome that says so; a violation is stated as
// found within the search, never as the search completed.
func Reach(c *modelv0.Check, o *evidencev0.ObservedOutcome) *evidencev0.Reach {
	if o == nil || o.GetTimedOut() || o.GetExit() == nil {
		return nil
	}
	class := o.GetOutcomeClass()
	static := func(what string, admitted evidencev0.OutcomeClass) *evidencev0.Reach {
		if class != admitted {
			return nil
		}
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_STATIC, Extent: what + "; no behaviour explored"}
	}
	search := func(kind evidencev0.ReachKind, extent string) *evidencev0.Reach {
		switch {
		case class == evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS:
			return &evidencev0.Reach{Kind: kind, Extent: extent}
		case isViolation(class):
			return &evidencev0.Reach{Kind: kind, Extent: "a violation found within " + extent}
		}
		return nil
	}
	bounded := func(extent string) *evidencev0.Reach {
		return search(evidencev0.ReachKind_REACH_KIND_BOUNDED, extent)
	}
	sampled := func(extent string) *evidencev0.Reach {
		return search(evidencev0.ReachKind_REACH_KIND_SAMPLED, extent)
	}
	switch c.GetTool() {
	case modelv0.Tool_TOOL_SANY:
		return static("the module parses", evidencev0.OutcomeClass_OUTCOME_CLASS_PARSES)
	case modelv0.Tool_TOOL_PLUSCAL:
		return static("the committed translation is current", evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT)
	case modelv0.Tool_TOOL_TLAPS:
		if class != evidencev0.OutcomeClass_OUTCOME_CLASS_PROVED {
			return nil
		}
		return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_PROVED, Extent: "every behaviour of every instance the proof's assumptions admit"}
	case modelv0.Tool_TOOL_TLC:
		if class != evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS && !isViolation(class) {
			return nil
		}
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
			return static("the module typechecks", evidencev0.OutcomeClass_OUTCOME_CLASS_TYPECHECKS)
		case modelv0.Mode_MODE_CHECK:
			return bounded(fmt.Sprintf("behaviours of up to %d steps%s", or(a.Length, apalacheDefaultLength), deadlock))
		case modelv0.Mode_MODE_SIMULATE:
			return sampled(fmt.Sprintf("%d runs of up to %d steps, no seed%s", or(a.MaxRun, apalacheDefaultMaxRun), or(a.Length, apalacheDefaultLength), deadlock))
		case modelv0.Mode_MODE_TEST:
			return bounded(fmt.Sprintf("one step of %s from the states %s admits", a.GetAction(), a.GetBefore()))
		}
	case modelv0.Tool_TOOL_QUINT:
		q := c.GetQuint()
		if q == nil {
			q = &modelv0.QuintOptions{}
		}
		switch c.GetMode() {
		case modelv0.Mode_MODE_TYPECHECK:
			return static("the module typechecks", evidencev0.OutcomeClass_OUTCOME_CLASS_TYPECHECKS)
		case modelv0.Mode_MODE_TRANSLATION_CURRENT:
			return static("the committed generated module is current", evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT)
		case modelv0.Mode_MODE_TEST:
			return sampled(fmt.Sprintf("%d %s of each test, seed %d", q.GetMaxSamples(), plural(uint64(q.GetMaxSamples()), "sample", "samples"), q.GetSeed()))
		case modelv0.Mode_MODE_SIMULATE:
			return sampled(fmt.Sprintf("%d %s of up to %d steps, seed %d%s", q.GetMaxSamples(), plural(uint64(q.GetMaxSamples()), "run", "runs"), or(q.MaxSteps, quintRunDefaultMaxSteps), q.GetSeed(), noDeadlock))
		case modelv0.Mode_MODE_CHECK:
			return bounded(fmt.Sprintf("behaviours of up to %d steps", or(q.MaxSteps, quintVerifyDefaultSteps)))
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
			Extent: violationFound(o, fmt.Sprintf("%s, seed %d%s", runs, s.GetSeed(), deadlock)),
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
		extent = "a violation found within the states of " + c.GetConfig() + " explored before TLC stopped"
	}
	if len(counts) > 0 {
		extent += " (" + strings.Join(counts, ", ") + ")"
	}
	return &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_EXHAUSTIVE, Extent: extent + deadlock}
}

// violationFound prefixes the extent of a search that stopped at a violation.
func violationFound(o *evidencev0.ObservedOutcome, extent string) string {
	if isViolation(o.GetOutcomeClass()) {
		return "a violation found within " + extent
	}
	return extent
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
