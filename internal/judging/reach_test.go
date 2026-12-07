package judging

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// ariadne-kadmou[result-states-its-reach|tests|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]
func TestEveryFinishedResultStatesHowFarItReaches(t *testing.T) {
	exited := func(class evidencev0.OutcomeClass) *evidencev0.ObservedOutcome {
		return &evidencev0.ObservedOutcome{Exit: &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{}}, OutcomeClass: class}
	}
	holds := exited(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS)
	counted := exited(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS)
	counted.Counts = &evidencev0.StateCounts{DistinctStates: proto.Uint64(136), Depth: proto.Uint32(19)}
	violated := exited(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED)
	violated.Counts = &evidencev0.StateCounts{DistinctStates: proto.Uint64(13), Depth: proto.Uint32(5)}
	const (
		static     = evidencev0.ReachKind_REACH_KIND_STATIC
		exhaustive = evidencev0.ReachKind_REACH_KIND_EXHAUSTIVE
		bounded    = evidencev0.ReachKind_REACH_KIND_BOUNDED
		sampled    = evidencev0.ReachKind_REACH_KIND_SAMPLED
		proved     = evidencev0.ReachKind_REACH_KIND_PROVED
	)
	cases := []struct {
		name     string
		check    *modelv0.Check
		observed *evidencev0.ObservedOutcome
		kind     evidencev0.ReachKind
		extent   string
	}{
		{"SANY", &modelv0.Check{Tool: modelv0.Tool_TOOL_SANY, Mode: modelv0.Mode_MODE_PARSE}, holds, static, "the module parses; no behaviour explored"},
		{"PlusCal", &modelv0.Check{Tool: modelv0.Tool_TOOL_PLUSCAL, Mode: modelv0.Mode_MODE_TRANSLATION_CURRENT}, holds, static, "the committed translation; no behaviour explored"},
		{"TLC holds", &modelv0.Check{Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_EXHAUSTIVE, Config: "Counter.cfg"}, counted, exhaustive,
			"every reachable state of Counter.cfg (136 distinct states, depth 19)"},
		{"TLC violated, deadlock off", &modelv0.Check{Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_EXHAUSTIVE, Config: "Counter_nolock.cfg", DeadlockReason: "terminates"}, violated, exhaustive,
			"the states of Counter_nolock.cfg explored before TLC stopped (13 distinct states, depth 5); deadlock not checked"},
		{"TLC simulate", &modelv0.Check{Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_SIMULATE,
			Simulate: &modelv0.SimulateOptions{Traces: proto.Uint64(1000), Depth: proto.Uint32(50), Seed: proto.Int64(20261117)}}, holds, sampled,
			"1000 behaviours of up to 50 steps, seed 20261117"},
		{"TLC simulate with defaults", &modelv0.Check{Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_SIMULATE,
			Simulate: &modelv0.SimulateOptions{Seed: proto.Int64(1)}}, holds, sampled, "behaviours of up to 100 steps until the deadline, seed 1"},
		{"Apalache typecheck", &modelv0.Check{Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_TYPECHECK}, holds, static, "the module typechecks; no behaviour explored"},
		{"Apalache check", &modelv0.Check{Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_CHECK,
			Apalache: &modelv0.ApalacheOptions{Length: proto.Uint32(18)}}, holds, bounded, "every behaviour of up to 18 steps"},
		{"Apalache check, default length, deadlock off", &modelv0.Check{Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_CHECK,
			Apalache: &modelv0.ApalacheOptions{Deadlock: proto.Bool(false)}}, holds, bounded, "every behaviour of up to 10 steps; deadlock not checked"},
		{"Apalache simulate", &modelv0.Check{Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_SIMULATE,
			Apalache: &modelv0.ApalacheOptions{Length: proto.Uint32(20)}}, holds, sampled, "100 runs of up to 20 steps, no seed"},
		{"Apalache test", &modelv0.Check{Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_TEST,
			Apalache: &modelv0.ApalacheOptions{Before: "TestBefore", Action: "TestAction"}}, holds, bounded, "one step of TestAction from every state TestBefore admits"},
		{"TLAPS", &modelv0.Check{Tool: modelv0.Tool_TOOL_TLAPS, Mode: modelv0.Mode_MODE_PROVE}, holds, proved, "every behaviour of every instance the proof's assumptions admit"},
		{"Quint typecheck", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_TYPECHECK}, holds, static, "the module typechecks; no behaviour explored"},
		{"Quint translation", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_TRANSLATION_CURRENT}, holds, static, "the committed generated module; no behaviour explored"},
		{"Quint test", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_TEST,
			Quint: &modelv0.QuintOptions{MaxSamples: proto.Uint32(1), Seed: proto.Uint64(7)}}, holds, sampled, "1 sample of each test, seed 7"},
		{"Quint simulate", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_SIMULATE,
			Quint: &modelv0.QuintOptions{MaxSteps: proto.Uint32(30), MaxSamples: proto.Uint32(1000), Seed: proto.Uint64(20261207)}}, holds, sampled,
			"1000 runs of up to 30 steps, seed 20261207; deadlock not checked"},
		{"Quint simulate, default steps", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_SIMULATE,
			Quint: &modelv0.QuintOptions{MaxSamples: proto.Uint32(10), Seed: proto.Uint64(1)}}, holds, sampled,
			"10 runs of up to 20 steps, seed 1; deadlock not checked"},
		{"Quint check", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_CHECK,
			Quint: &modelv0.QuintOptions{MaxSteps: proto.Uint32(18)}}, holds, bounded, "every behaviour of up to 18 steps"},
		{"Quint check, default steps", &modelv0.Check{Tool: modelv0.Tool_TOOL_QUINT, Mode: modelv0.Mode_MODE_CHECK,
			Quint: &modelv0.QuintOptions{}}, holds, bounded, "every behaviour of up to 10 steps"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := Reach(tc.check, tc.observed)

			require.NotNil(t, r)
			require.Equal(t, tc.kind, r.GetKind())
			require.Equal(t, tc.extent, r.GetExtent())
		})
	}
}

func TestAResultTheToolDidNotFinishStatesNoReach(t *testing.T) {
	c := &modelv0.Check{Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_EXHAUSTIVE, Config: "Counter.cfg"}

	require.Nil(t, Reach(c, nil))
	require.Nil(t, Reach(c, &evidencev0.ObservedOutcome{TimedOut: true}))
}
