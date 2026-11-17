package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

func mutationRecord(t *testing.T, id string, verdict evidencev0.Verdict, kept evidencev0.KeptOutcome) []byte {
	t.Helper()
	data, err := protojson.Marshal(&evidencev0.RunRecord{Check: []*evidencev0.CheckResult{{
		Id:      id,
		Verdict: verdict,
		Reason:  "expected a violation of MutualExclusion; none occurred",
		Kept:    &evidencev0.KeptComparison{Outcome: kept},
	}}})
	require.NoError(t, err)
	return data
}

func judgedMutation() smokeresults.Mutation {
	return smokeresults.Mutation{Fixture: "mutation-violation-removed-tlc", Check: "counter.mutex.no-lock", DeclaredVerdict: "FAIL"}
}

func TestAMutationJudgedAsItsFixtureExpectsPasses(t *testing.T) {
	m := judgedMutation()
	record := mutationRecord(t, m.Check, evidencev0.Verdict_VERDICT_FAIL, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE)

	problems := assessMutation(&m, nil, ran{exit: 69}, record)

	require.Empty(t, problems)
	require.True(t, m.Passed)
	require.Equal(t, outcomeJudged, m.Outcome)
	require.Equal(t, "FAIL", m.Verdict)
	require.Equal(t, "expected a violation of MutualExclusion; none occurred", m.Reason)
}

func TestAMutationJudgedPassIsAProblem(t *testing.T) {
	m := judgedMutation()
	record := mutationRecord(t, m.Check, evidencev0.Verdict_VERDICT_PASS, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE)

	problems := assessMutation(&m, nil, ran{exit: 69}, record)

	require.Equal(t, []string{"judged pass: expected a violation of MutualExclusion; none occurred"}, problems)
	require.False(t, m.Passed)
}

func TestAMutationFailedOnlyForWantOfAKeptCounterexampleIsAProblem(t *testing.T) {
	m := judgedMutation()
	record := mutationRecord(t, m.Check, evidencev0.Verdict_VERDICT_FAIL, evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING)

	problems := assessMutation(&m, nil, ran{exit: 69}, record)

	require.Len(t, problems, 1)
	require.Contains(t, problems[0], "its verdict was reached through the kept counterexample (KEPT_OUTCOME_MISSING)")
}

func TestAMutationJudgedOtherwiseThanItsFixtureExpectsIsAProblem(t *testing.T) {
	m := judgedMutation()
	m.DeclaredVerdict = "INCONCLUSIVE"
	record := mutationRecord(t, m.Check, evidencev0.Verdict_VERDICT_FAIL, evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE)

	problems := assessMutation(&m, nil, ran{exit: 69}, record)

	require.Len(t, problems, 1)
	require.Contains(t, problems[0], "judged FAIL where the fixture expects INCONCLUSIVE")
}

func TestAMutationWhoseRunSucceedsIsAProblem(t *testing.T) {
	m := judgedMutation()

	problems := assessMutation(&m, nil, ran{exit: 0, stdout: "1 check: 1 pass"}, nil)

	require.Equal(t, []string{"exited 0 where a judged run that does not pass exits 69: 1 check: 1 pass"}, problems)
	require.False(t, m.Passed)
}

func TestAMutationRefusedWithExactlyTheExpectedFindingsPasses(t *testing.T) {
	m := judgedMutation()
	findings := "manifest.txtpb: R7 check[counter.mutex.no-lock]: one\n"

	problems := assessMutation(&m, &findings, ran{exit: 67, stdout: findings}, nil)

	require.Empty(t, problems)
	require.True(t, m.Passed)
	require.Equal(t, outcomeRefused, m.Outcome)
	require.Equal(t, []string{"manifest.txtpb: R7 check[counter.mutex.no-lock]: one"}, m.Findings)
}

func TestAMutationRefusedWithOtherFindingsIsAProblem(t *testing.T) {
	m := judgedMutation()
	findings := "manifest.txtpb: R7 check[counter.mutex.no-lock]: one\n"

	problems := assessMutation(&m, &findings, ran{exit: 67, stdout: "manifest.txtpb: R3 Counter.cfg: two\n"}, nil)

	require.Len(t, problems, 1)
	require.Contains(t, problems[0], "validation reported")
	require.False(t, m.Passed)
}

func TestEveryMutationFixtureStagesAsAModelDirectoryWithOneMutatedCheck(t *testing.T) {
	dirs, err := mutationFixtures(filepath.Join("..", "..", "fixtures"))
	require.NoError(t, err)
	require.NotEmpty(t, dirs)

	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := readFixture(dir)
			require.NoError(t, err)
			model := t.TempDir()

			id, _, err := stageMutation(dir, model, f)

			require.NoError(t, err)
			require.NotEmpty(t, id)
			require.FileExists(t, filepath.Join(model, manifestFile))
			require.NoFileExists(t, filepath.Join(model, fixtureFile))
			staged, err := os.ReadDir(model)
			require.NoError(t, err)
			for _, e := range staged {
				require.False(t, e.IsDir(), "%s: only the fixture's top-level files and its manifest are staged", e.Name())
			}
		})
	}
}
