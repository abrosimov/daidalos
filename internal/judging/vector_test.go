package judging

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	vectorv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/vector/v0"
	"github.com/abrosimov/daidalos/internal/validation"
)

func vectorFile(dir, id string) string {
	return filepath.Join(dir, filepath.FromSlash(VectorPath(id)))
}

func readVector(t *testing.T, dir, id string) (*vectorv0.Vector, []byte) {
	t.Helper()
	data, err := os.ReadFile(vectorFile(dir, id))
	require.NoError(t, err)
	var v vectorv0.Vector
	require.NoError(t, protojson.Unmarshal(data, &v))
	return &v, data
}

func TestTheTemplatesWitnessWritesTheVectorOfItsTraceUnderTheScratchDirectory(t *testing.T) {
	dir := keptTemplateCopy(t)
	m := templateManifest(t)
	p := checkOf(t, m, witness).GetProject()
	require.Equal(t, "pc", p.GetEventVar())
	require.Equal(t, "counter", p.GetObservationVar())
	require.ElementsMatch(t, []string{"lock", "tmp", "done"}, p.GetHide())

	r := judgeDir(t, dir, m, templateCaptures, false, witness)

	c := resultOf(t, r, witness)
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict(), c.GetReason())
	require.Equal(t, "outcome matches; its vector was written to .build/vectors/counter.done.reachable.json", c.GetReason())
	v, data := readVector(t, dir, witness)
	stable, err := jsonform.Stable(v)
	require.NoError(t, err)
	require.Equal(t, string(stable), string(data), "the vector is written in the stable layout")
	kept := readKept(t, dir, witness)
	states := kept.GetTrace().GetState()
	require.Len(t, v.GetStep(), len(states)-1)
	require.True(t, proto.Equal(states[0].GetVariable()["counter"], v.GetSituation()))
	for k, step := range v.GetStep() {
		vars := states[k+1].GetVariable()
		require.True(t, proto.Equal(&vectorv0.Step{Event: vars["pc"], Observation: vars["counter"]}, step), "step %d", k+1)
	}
	require.True(t, proto.Equal(v.GetStep()[len(v.GetStep())-1].GetObservation(), v.GetObservableOutcome()))
	require.Equal(t, "daidalos.vector.v0", v.GetSchemaVersion())
	require.Equal(t, witness, v.GetName())
	require.Equal(t, checkOf(t, m, witness).GetClaim(), v.GetRationale())
	require.Equal(t, vectorStimulus, v.GetStimulus())
	require.Empty(t, v.GetClaimRef())
	require.True(t, proto.Equal(kept.GetProvenance(), v.GetProvenance()), "the vector's provenance is its kept counterexample's")
}

func TestAVectorIsWrittenOnlyForAPassedWitnessThatDeclaresProjectAndNoStaleOneSurvives(t *testing.T) {
	t.Run("a contrast declares no projection", func(t *testing.T) {
		dir := keptTemplateCopy(t)

		r := judgeDir(t, dir, templateManifest(t), templateCaptures, false, contrast)

		require.Equal(t, evidencev0.Verdict_VERDICT_PASS, resultOf(t, r, contrast).GetVerdict())
		require.NoDirExists(t, filepath.Join(dir, filepath.FromSlash(VectorDir)))
	})
	t.Run("a witness that fails leaves no vector of an earlier run", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		judgeDir(t, dir, templateManifest(t), templateCaptures, false, witness)
		require.FileExists(t, vectorFile(dir, witness))

		r := judgeDir(t, dir, templateManifest(t), capturesWith(map[string]replay{witness: {capture: "tlc-holds/captured/tool"}}), false, witness)

		require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, resultOf(t, r, witness).GetVerdict())
		require.NoFileExists(t, vectorFile(dir, witness))
	})
	t.Run("a witness whose kept counterexample differs writes none", func(t *testing.T) {
		dir := keptTemplateCopy(t)
		editKept(t, dir, witness, func(cx *evidencev0.Counterexample) { cx.Key.TraceLength++ })

		r := judgeDir(t, dir, templateManifest(t), templateCaptures, false, witness)

		require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED, resultOf(t, r, witness).GetKept().GetOutcome())
		require.NoFileExists(t, vectorFile(dir, witness))
	})
	t.Run("the update request writes the vector of the rewritten trace", func(t *testing.T) {
		dir := keptTemplateCopy(t)

		r := judgeDir(t, dir, templateManifest(t), templateCaptures, true, witness)

		require.Equal(t, "outcome matches; the kept counterexample was rewritten from this run; its vector was written to .build/vectors/counter.done.reachable.json",
			resultOf(t, r, witness).GetReason())
		require.FileExists(t, vectorFile(dir, witness))
	})
}

func TestAProjectionNamingAVariableTheTraceLacksFailsTheWitnessAndWritesNoVector(t *testing.T) {
	dir := keptTemplateCopy(t)
	m := templateManifest(t)
	checkOf(t, m, witness).Project.EventVar = "last"

	r := judgeDir(t, dir, m, templateCaptures, false, witness)

	c := resultOf(t, r, witness)
	require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
	require.Equal(t, "no vector could be projected from the trace: the trace has no variable last, which project names", c.GetReason())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome())
	require.NoFileExists(t, vectorFile(dir, witness))
}

func str(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: s}}
}

// projectedTrace is a trace whose state k has event "e<k>", observation k
// and a hidden variable.
func projectedTrace(n int) *tracev0.Trace {
	trace := &tracev0.Trace{Variable: []string{"ev", "hidden", "obs"}}
	for k := 1; k <= n; k++ {
		trace.State = append(trace.State, &tracev0.State{Index: uint32(k), Variable: map[string]*tracev0.Value{
			"ev": str("e" + strconv.Itoa(k)), "obs": canon.Int(int64(k)), "hidden": str("concealed" + strconv.Itoa(k)),
		}})
	}
	return trace
}

func steps(states ...int) []*vectorv0.Step {
	var out []*vectorv0.Step
	for _, k := range states {
		out = append(out, &vectorv0.Step{Event: str("e" + strconv.Itoa(k)), Observation: canon.Int(int64(k))})
	}
	return out
}

func TestAVectorTakesTheSituationFromState1AStepFromEveryLaterStateAndUnrollsALassoOnce(t *testing.T) {
	const claim = "A behaviour exists."
	check := &modelv0.Check{Id: "m.witness", Claim: claim, Project: &modelv0.Projection{EventVar: "ev", ObservationVar: "obs", Hide: []string{"hidden"}}}
	withLoop := func(n int, to uint32) *tracev0.Trace {
		trace := projectedTrace(n)
		trace.LoopTo = proto.Uint32(to)
		return trace
	}
	stuttering := func(n int) *tracev0.Trace {
		trace := projectedTrace(n)
		trace.Stuttering = true
		return trace
	}
	for _, tc := range []struct {
		name      string
		trace     *tracev0.Trace
		steps     []*vectorv0.Step
		outcome   int64
		rationale string
	}{
		{name: "a finite trace", trace: projectedTrace(3), steps: steps(2, 3), outcome: 3, rationale: claim},
		{name: "a trace of one state", trace: projectedTrace(1), outcome: 1, rationale: claim},
		{name: "a lasso back to a middle state", trace: withLoop(4, 2), steps: steps(2, 3, 4, 2), outcome: 2,
			rationale: claim + " The behaviour is a lasso unrolled once: step 4 returns to the state after step 1, from which the behaviour repeats."},
		{name: "a lasso back to the initial state", trace: withLoop(3, 1), steps: steps(2, 3, 1), outcome: 1,
			rationale: claim + " The behaviour is a lasso unrolled once: step 3 returns to the initial state, from which the behaviour repeats."},
		{name: "a stuttering trace", trace: stuttering(2), steps: steps(2, 2), outcome: 2,
			rationale: claim + " The behaviour stutters for ever in its last state; step 2 repeats the state after step 1 once."},
		{name: "a stuttering trace of one state", trace: stuttering(1), steps: steps(1), outcome: 1,
			rationale: claim + " The behaviour stutters for ever in its last state; step 1 repeats the initial state once."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := vector(check, tc.trace, validation.ManifestFile)

			require.NoError(t, err)
			require.True(t, proto.Equal(&vectorv0.Vector{
				SchemaVersion:     "daidalos.vector.v0",
				Name:              "m.witness",
				Situation:         canon.Int(1),
				Stimulus:          vectorStimulus,
				Step:              tc.steps,
				ObservableOutcome: canon.Int(tc.outcome),
				Rationale:         tc.rationale,
			}, v), "%v", v)
			data, err := jsonform.Stable(v)
			require.NoError(t, err)
			require.NotContains(t, string(data), "concealed", "no value of the hidden variable enters the vector")
		})
	}
}

func TestAVectorRefersToTheConstructsOfItsCheckInTheManifestFileItWasReadFrom(t *testing.T) {
	check := &modelv0.Check{Id: "m.witness", Constructs: []string{"progress", "mutual-exclusion"}, Project: &modelv0.Projection{EventVar: "ev", ObservationVar: "obs"}}
	for _, file := range []string{validation.ManifestFile, validation.LegacyManifestFile} {
		t.Run(file, func(t *testing.T) {
			v, err := vector(check, projectedTrace(2), file)

			require.NoError(t, err)
			require.Len(t, v.GetClaimRef(), 2)
			require.True(t, proto.Equal(&vectorv0.ClaimReference{Document: file, Invariant: "progress"}, v.GetClaimRef()[0]))
			require.True(t, proto.Equal(&vectorv0.ClaimReference{Document: file, Invariant: "mutual-exclusion"}, v.GetClaimRef()[1]))
		})
	}
}

func TestATraceTheProjectionCannotReadIsRefused(t *testing.T) {
	check := &modelv0.Check{Id: "m.witness", Project: &modelv0.Projection{EventVar: "ev", ObservationVar: "obs"}}
	for _, tc := range []struct {
		name   string
		trace  *tracev0.Trace
		reason string
	}{
		{name: "no state", trace: &tracev0.Trace{}, reason: "the run produced no trace of states"},
		{name: "no such variable", trace: &tracev0.Trace{State: []*tracev0.State{{Index: 1, Variable: map[string]*tracev0.Value{"ev": str("e")}}}},
			reason: "the trace has no variable obs, which project names"},
		{name: "a loop past the last state", trace: func() *tracev0.Trace { tr := projectedTrace(2); tr.LoopTo = proto.Uint32(3); return tr }(),
			reason: "the trace's loop returns to state 3 of 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := vector(check, tc.trace, validation.ManifestFile)

			require.EqualError(t, err, tc.reason)
		})
	}
}
