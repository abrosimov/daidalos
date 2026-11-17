package judging

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const repositoryRoot = "../.."

func holding(class modelv0.HoldingClass) *modelv0.ExpectedOutcome {
	return &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Holding{Holding: class}}
}

func violation(class modelv0.ViolationClass, violates string) *modelv0.ExpectedOutcome {
	return &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Violation{Violation: &modelv0.Violation{
		Class: class, Violates: violates, Kind: modelv0.Kind_KIND_CONTRAST,
	}}}
}

func tlcCheck(expect *modelv0.ExpectedOutcome) *modelv0.Check {
	return &modelv0.Check{Id: "counter.mutex.no-lock", Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_EXHAUSTIVE,
		Module: "Counter.tla", Config: "Counter_nolock.cfg", Expect: expect}
}

func observed(class evidencev0.OutcomeClass, named ...string) *evidencev0.ObservedOutcome {
	return &evidencev0.ObservedOutcome{
		Exit:         &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: 0}},
		OutcomeClass: class,
		Named:        named,
	}
}

func counted(o *evidencev0.ObservedOutcome, generated, distinct *uint64) *evidencev0.ObservedOutcome {
	o.Counts = &evidencev0.StateCounts{StatesGenerated: generated, DistinctStates: distinct}
	return o
}

// declarations are every holding class, and every violation class with no
// property, with MutualExclusion, and with TypeOK.
func declarations() []*modelv0.ExpectedOutcome {
	var out []*modelv0.ExpectedOutcome
	for v := range modelv0.HoldingClass_name {
		if v != 0 {
			out = append(out, holding(modelv0.HoldingClass(v)))
		}
	}
	for v := range modelv0.ViolationClass_name {
		if v == 0 {
			continue
		}
		for _, violates := range []string{"", "MutualExclusion", "TypeOK"} {
			out = append(out, violation(modelv0.ViolationClass(v), violates))
		}
	}
	return out
}

// ariadne-kadmou[judge-passes-only-on-the-declared-outcome-and-property|tests|kadmos://oikos/invariants/2026/10/INV-00001-a-check-passes-only-on-its-declared-outcome-and-property.md#Statement]
func TestAVerdictIsPassOnlyOnTheDeclaredClassWithExactlyTheDeclaredPropertyAndInconclusiveOnlyOnATimeout(t *testing.T) {
	namedSets := [][]string{nil, {"MutualExclusion"}, {"TypeOK"}, {"MutualExclusion", "TypeOK"}}
	for _, expect := range declarations() {
		wantClass, wantNamed := declaredClass(expect)
		for class := range evidencev0.OutcomeClass_name {
			for _, named := range namedSets {
				for _, timedOut := range []bool{false, true} {
					o := observed(evidencev0.OutcomeClass(class), named...)
					if timedOut {
						o = &evidencev0.ObservedOutcome{TimedOut: true}
					}

					verdict, reason := Judge(tlcCheck(expect), o)

					matches := !timedOut && evidencev0.OutcomeClass(class) == wantClass && slices.Equal(named, wantNamed)
					label := fmt.Sprintf("expect %v, observed %v %v, timed out %v", expect, evidencev0.OutcomeClass(class), named, timedOut)
					require.Equal(t, matches, verdict == evidencev0.Verdict_VERDICT_PASS, label)
					require.Equal(t, timedOut, verdict == evidencev0.Verdict_VERDICT_INCONCLUSIVE, label)
					require.NotEmpty(t, reason, label)
				}
			}
		}
	}
}

func TestEachVerdictGivesItsReason(t *testing.T) {
	mutualExclusion := violation(modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED, "MutualExclusion")
	zero, some := proto.Uint64(0), proto.Uint64(136)
	twoInvariants := &modelv0.Check{Id: "kernel.filled", Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_CHECK,
		Expect: holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS), Apalache: &modelv0.ApalacheOptions{Inv: []string{"Ranges", "Filled"}}}
	timeout := tlcCheck(mutualExclusion)
	timeout.Timeout = proto.Uint32(30)
	tests := []struct {
		name    string
		check   *modelv0.Check
		obs     *evidencev0.ObservedOutcome
		verdict evidencev0.Verdict
		reason  string
	}{
		{"a contrast whose violation occurs", tlcCheck(mutualExclusion),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, "MutualExclusion"),
			evidencev0.Verdict_VERDICT_PASS, "outcome matches"},
		{"a contrast whose violation disappears", tlcCheck(mutualExclusion),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS),
			evidencev0.Verdict_VERDICT_FAIL, "expected a violation of MutualExclusion; none occurred"},
		{"an expected deadlock that does not occur", tlcCheck(violation(modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK, "")),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS),
			evidencev0.Verdict_VERDICT_FAIL, "expected a deadlock; none occurred"},
		{"a contrast violating another invariant", tlcCheck(mutualExclusion),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, "TypeOK"),
			evidencev0.Verdict_VERDICT_FAIL, "expected INVARIANT_VIOLATED of MutualExclusion; observed INVARIANT_VIOLATED naming TypeOK"},
		{"a contrast violating a second property too", tlcCheck(mutualExclusion),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, "MutualExclusion", "TypeOK"),
			evidencev0.Verdict_VERDICT_FAIL, "expected INVARIANT_VIOLATED of MutualExclusion; observed INVARIANT_VIOLATED naming MutualExclusion and TypeOK"},
		{"a violation the report does not name", tlcCheck(mutualExclusion),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED),
			evidencev0.Verdict_VERDICT_FAIL, "expected INVARIANT_VIOLATED of MutualExclusion; observed INVARIANT_VIOLATED naming no property"},
		{"an Apalache violation of one of two listed invariants", twoInvariants,
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED),
			evidencev0.Verdict_VERDICT_FAIL, "expected HOLDS; observed INVARIANT_VIOLATED of one of Ranges and Filled, which the report does not name"},
		{"an error", tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS)),
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR),
			evidencev0.Verdict_VERDICT_FAIL, "expected HOLDS; observed ERROR"},
		{"a timeout", timeout, &evidencev0.ObservedOutcome{TimedOut: true},
			evidencev0.Verdict_VERDICT_INCONCLUSIVE, "the check's deadline of 30 s stopped the tool"},
		{"a holding search over distinct states", tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS)),
			counted(observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS), some, some),
			evidencev0.Verdict_VERDICT_PASS, "outcome matches"},
		{"a holding search over no distinct state", tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS)),
			counted(observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS), zero, zero),
			evidencev0.Verdict_VERDICT_FAIL, "no state was distinguished"},
		{"a holding simulation that generated no state", tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS)),
			counted(observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS), zero, nil),
			evidencev0.Verdict_VERDICT_FAIL, "no state was distinguished"},
		{"a holding outcome of a tool that counts no states", twoInvariants,
			observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS),
			evidencev0.Verdict_VERDICT_PASS, "outcome matches"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verdict, reason := Judge(tt.check, tt.obs)

			require.Equal(t, tt.verdict, verdict)
			require.Equal(t, tt.reason, reason)
		})
	}
}
