// Package judging runs the checks a valid manifest selects on one snapshot of
// the model's sources, judges what each tool reported against what the check
// declared, and assembles the run record.
package judging

// ariadne-kadmou[judge-declared-checks|implements|kadmos://oikos/requirements/2026/10/REQ-00019-run-declared-checks-and-judge-their-outcomes.md]

import (
	"fmt"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const (
	reasonMatches         = "outcome matches"
	reasonNoDistinctState = "no state was distinguished"
)

// Judge gives the verdict of one check on what its tool was read to report
// (rule R9, INV-00001): pass only when the observed class is the declared one
// and the properties the report names are exactly the one the check names, or
// none when it names none; a timeout is inconclusive; anything else fails. A
// holding outcome over no distinguished state fails (rule R32). The model's
// status is not an input, so a held model's check is judged as an active
// one's (INV-00016).
func Judge(c *modelv0.Check, o *evidencev0.ObservedOutcome) (evidencev0.Verdict, string) {
	if o.GetTimedOut() {
		return evidencev0.Verdict_VERDICT_INCONCLUSIVE, fmt.Sprintf("the check's deadline of %d s stopped the tool", Timeout(c))
	}
	want, wantNamed := declaredClass(c.GetExpect())
	got := o.GetOutcomeClass()
	if got == want && slices.Equal(o.GetNamed(), wantNamed) {
		if want == evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS && noStateDistinguished(o.GetCounts()) {
			return evidencev0.Verdict_VERDICT_FAIL, reasonNoDistinctState
		}
		return evidencev0.Verdict_VERDICT_PASS, reasonMatches
	}
	return evidencev0.Verdict_VERDICT_FAIL, mismatch(c, o)
}

// NeverStarted is the verdict of a check whose tool could not be started or
// awaited, so that nothing was observed.
func NeverStarted(err error) (evidencev0.Verdict, string) {
	return evidencev0.Verdict_VERDICT_FAIL, "the tool could not be run: " + err.Error()
}

// declaredClass is the observed class and the sorted property names that
// match the declaration.
func declaredClass(e *modelv0.ExpectedOutcome) (evidencev0.OutcomeClass, []string) {
	if v := e.GetViolation(); v != nil {
		class := evidencev0.OutcomeClass(evidencev0.OutcomeClass_value["OUTCOME_CLASS_"+strings.TrimPrefix(v.GetClass().String(), "VIOLATION_CLASS_")])
		if v.GetViolates() == "" {
			return class, nil
		}
		return class, []string{v.GetViolates()}
	}
	return evidencev0.OutcomeClass(evidencev0.OutcomeClass_value["OUTCOME_CLASS_"+strings.TrimPrefix(e.GetHolding().String(), "HOLDING_CLASS_")]), nil
}

// noStateDistinguished is a count of zero distinct states, or of zero states
// generated where the tool reports no distinct count (a simulation).
func noStateDistinguished(c *evidencev0.StateCounts) bool {
	if c == nil {
		return false
	}
	if c.DistinctStates != nil {
		return c.GetDistinctStates() == 0
	}
	return c.StatesGenerated != nil && c.GetStatesGenerated() == 0
}

var holdingClasses = []evidencev0.OutcomeClass{
	evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS,
	evidencev0.OutcomeClass_OUTCOME_CLASS_PROVED,
	evidencev0.OutcomeClass_OUTCOME_CLASS_PARSES,
	evidencev0.OutcomeClass_OUTCOME_CLASS_TYPECHECKS,
	evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT,
}

// namingClasses are the violations whose report names a property.
var namingClasses = []evidencev0.OutcomeClass{
	evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED,
	evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED,
	evidencev0.OutcomeClass_OUTCOME_CLASS_ASSUMPTION_VIOLATED,
}

func mismatch(c *modelv0.Check, o *evidencev0.ObservedOutcome) string {
	v := c.GetExpect().GetViolation()
	if v != nil && slices.Contains(holdingClasses, o.GetOutcomeClass()) {
		return "expected " + violationPhrase(v) + "; none occurred"
	}
	return "expected " + declaredPhrase(c.GetExpect()) + "; observed " + observedPhrase(c, o)
}

func violationPhrase(v *modelv0.Violation) string {
	switch {
	case v.GetViolates() != "":
		return "a violation of " + v.GetViolates()
	case v.GetClass() == modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK:
		return "a deadlock"
	case v.GetClass() == modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED:
		return "an assertion violation"
	}
	return "a violation"
}

func declaredPhrase(e *modelv0.ExpectedOutcome) string {
	class, named := declaredClass(e)
	phrase := className(class)
	if len(named) > 0 {
		phrase += " of " + named[0]
	}
	return phrase
}

func observedPhrase(c *modelv0.Check, o *evidencev0.ObservedOutcome) string {
	class := o.GetOutcomeClass()
	phrase := className(class)
	switch {
	case len(o.GetNamed()) > 0:
		return phrase + " naming " + names(o.GetNamed())
	case !slices.Contains(namingClasses, class):
		return phrase
	}
	if listed := listedFor(c, class); len(listed) > 1 {
		return phrase + " of one of " + names(listed) + ", which the report does not name"
	}
	return phrase + " naming no property"
}

// listedFor is what an Apalache check lists for the class, since Apalache
// numbers a violated property instead of naming it (REQ-00031).
func listedFor(c *modelv0.Check, class evidencev0.OutcomeClass) []string {
	if c.GetTool() == modelv0.Tool_TOOL_QUINT {
		return c.GetQuint().GetInvariant()
	}
	a := c.GetApalache()
	if class == evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED && len(a.GetTemporal()) > 0 {
		return a.GetTemporal()
	}
	return a.GetInv()
}

func className(class evidencev0.OutcomeClass) string {
	return strings.TrimPrefix(class.String(), "OUTCOME_CLASS_")
}

func names(n []string) string {
	if len(n) == 1 {
		return n[0]
	}
	return strings.Join(n[:len(n)-1], ", ") + " and " + n[len(n)-1]
}
