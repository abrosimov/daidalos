package listing

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/selection"
)

func conformanceManifest(t *testing.T) *modelv0.Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", "model", "v0", "testdata", "conformance.jsonc"))
	require.NoError(t, err)
	std, err := hujson.Standardize(data)
	require.NoError(t, err)
	var m modelv0.Manifest
	require.NoError(t, protojson.Unmarshal(std, &m))
	return &m
}

func patterns(t *testing.T, texts ...string) []selection.Pattern {
	t.Helper()
	var out []selection.Pattern
	for _, text := range texts {
		p, err := selection.Parse(text)
		require.NoError(t, err)
		out = append(out, p)
	}
	return out
}

func text(t *testing.T, l *modelv0.CheckListing) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, WriteText(&out, l))
	return out.String()
}

const conformanceListing = `Counter is an active model: the results of its checks are evidence.

ID                                TOOL      MODE                 EXPECTED             VIOLATES            KIND      CLAIM
counter.parse                     SANY      PARSE                PARSES               -                   -         Every module parses.
counter.translation               PLUSCAL   TRANSLATION_CURRENT  CURRENT              -                   -         The committed translation is the translation of the committed algorithm.
counter.mutex                     TLC       EXHAUSTIVE           HOLDS                -                   -         At most one process is in the critical section.
counter.mutex.no-lock             TLC       EXHAUSTIVE           INVARIANT_VIOLATED   MutualExclusion     CONTRAST  Without the lock, both processes enter the critical section.
counter.done.reachable            TLC       SIMULATE             INVARIANT_VIOLATED   NotAllDone          WITNESS   A behaviour in which both processes finish exists, so the termination check is not vacuous.
counter.termination.unfair        TLC       EXHAUSTIVE           PROPERTY_VIOLATED    Termination         FINDING   Without weak fairness a process can wait forever; the open question records the gap.
counter.stuck                     TLC       EXHAUSTIVE           DEADLOCK             -                   PROBE     With a lock that is never released, the system deadlocks.
counter.bound.zero                TLC       EXHAUSTIVE           ASSUMPTION_VIOLATED  BoundPositive       PROBE     A bound of zero increments contradicts the model's assumption.
counter.assert.overflow           TLC       EXHAUSTIVE           ASSERTION_VIOLATED   -                   CONTRAST  Without the bound check, the algorithm's assertion on the counter fails.
counter.typecheck                 APALACHE  TYPECHECK            TYPECHECKS           -                   -         The Apalache entry module is well typed.
counter.apalache.mutex            APALACHE  CHECK                HOLDS                -                   -         Mutual exclusion and the type invariant hold for every behaviour of up to twenty steps.
counter.apalache.mutex.no-lock    APALACHE  CHECK                INVARIANT_VIOLATED   MutualExclusion     CONTRAST  Without the lock, Apalache finds both processes in the critical section.
counter.apalache.simulate         APALACHE  SIMULATE             HOLDS                -                   -         Twenty random runs of ten steps find no violation of mutual exclusion; not an exhaustive result.
counter.apalache.increment        APALACHE  TEST                 HOLDS                -                   -         One increment from any prepared state raises the counter by one.
counter.apalache.increment.twice  APALACHE  TEST                 ASSERTION_VIOLATED   CounterRaisedByTwo  CONTRAST  One increment does not raise the counter by two.
counter.quint.typecheck           QUINT     TYPECHECK            TYPECHECKS           -                   -         The Quint model is well typed.
counter.quint.tests               QUINT     TEST                 HOLDS                -                   -         With the lock, every test of the instance passes in a hundred random runs.
counter.quint.both-read           QUINT     TEST                 ASSERTION_VIOLATED   bothReadTest        CONTRAST  Without the lock, the test expecting mutual exclusion fails.
counter.quint.simulate            QUINT     SIMULATE             HOLDS                -                   -         A thousand random runs of thirty steps find no violation of mutual exclusion; not an exhaustive result.
counter.quint.done.reachable      QUINT     SIMULATE             INVARIANT_VIOLATED   NeverAllDone        WITNESS   A run in which every process finishes exists.
counter.quint.mutex               QUINT     CHECK                HOLDS                -                   -         Mutual exclusion, the type invariant and the absence of deadlock hold for every behaviour of up to eighteen steps.
counter.quint.mutex.no-lock       QUINT     CHECK                INVARIANT_VIOLATED   MutualExclusion     CONTRAST  Without the lock, both processes enter the critical section.
counter.quint.stuck               QUINT     CHECK                DEADLOCK             -                   PROBE     Without PlusCal's stuttering step at termination, the finished system deadlocks.
counter.quint.translation         QUINT     TRANSLATION_CURRENT  CURRENT              -                   -         The committed counterLock.tla is what quint compile generates from counter.qnt.
counter.quint.termination         TLC       EXHAUSTIVE           HOLDS                -                   -         On the module generated from the Quint model, every process finishes under weak fairness.
counter.proof                     TLAPS     PROVE                PROVED               -                   -         Mutual exclusion is an inductive invariant, for any number of increments.
`

func TestTheListingOfTheConformanceSampleHasOneLinePerCheckInManifestOrder(t *testing.T) {
	l, err := Of("Counter", conformanceManifest(t), nil)
	require.NoError(t, err)

	require.Equal(t, conformanceListing, text(t, l))
}

func TestEveryListedCheckCarriesItsIDToolModeExpectedOutcomeAndClaim(t *testing.T) {
	m := conformanceManifest(t)

	l, err := Of("Counter", m, patterns(t, "counter.mutex*"))

	require.NoError(t, err)
	require.Equal(t, "Counter", l.GetModel())
	require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, l.GetStatus())
	require.Len(t, l.GetCheck(), 2)
	for i, c := range l.GetCheck() {
		declared := m.GetChecks()[2+i]
		require.Equal(t, declared.GetId(), c.GetId())
		require.Equal(t, declared.GetTool(), c.GetTool())
		require.Equal(t, declared.GetMode(), c.GetMode())
		require.True(t, proto.Equal(declared.GetExpect(), c.GetExpect()))
		require.Equal(t, declared.GetClaim(), c.GetClaim())
	}
}

func TestTheListingOfAnActiveModelNamesItActive(t *testing.T) {
	l, err := Of("Counter", conformanceManifest(t), patterns(t, "counter.parse"))
	require.NoError(t, err)

	require.True(t, strings.HasPrefix(text(t, l), "Counter is an active model: the results of its checks are evidence.\n"))
}

// ariadne-kadmou[held-listing-reads-as-held|tests|kadmos://oikos/invariants/2026/10/INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held.md#Statement]
func TestTheListingOfAHeldModelReadsAsHeld(t *testing.T) {
	m := conformanceManifest(t)
	m.Status = modelv0.ModelStatus_MODEL_STATUS_HELD

	l, err := Of("Counter", m, patterns(t, "counter.parse"))

	require.NoError(t, err)
	require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_HELD, l.GetStatus())
	require.True(t, strings.HasPrefix(text(t, l), "Counter is a held model: a candidate, so every result of its checks is held and none is evidence.\n"), text(t, l))
}

func TestAClaimSpanningLinesIsListedOnOneLine(t *testing.T) {
	m := conformanceManifest(t)
	m.GetChecks()[0].Claim = "Every module\n\tparses."

	l, err := Of("Counter", m, patterns(t, "counter.parse"))

	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(text(t, l), "\n"), "\n")
	require.Len(t, lines, 4)
	require.True(t, strings.HasSuffix(lines[3], "  Every module parses."), lines[3])
}

func TestAPatternMatchingNoCheckListsNothing(t *testing.T) {
	_, err := Of("Counter", conformanceManifest(t), patterns(t, "counter.mutx*"))

	var unmatched *selection.UnmatchedError
	require.ErrorAs(t, err, &unmatched)
}

func TestTheJSONFormIsTheListingInTheStableLayout(t *testing.T) {
	l, err := Of("Counter", conformanceManifest(t), patterns(t, "counter.mutex.no-lock"))
	require.NoError(t, err)

	var out bytes.Buffer
	require.NoError(t, WriteJSON(&out, l))

	require.Equal(t, `{
  "model": "Counter",
  "status": "MODEL_STATUS_ACTIVE",
  "check": [
    {
      "id": "counter.mutex.no-lock",
      "tool": "TOOL_TLC",
      "mode": "MODE_EXHAUSTIVE",
      "expect": {
        "violation": {
          "class": "VIOLATION_CLASS_INVARIANT_VIOLATED",
          "violates": "MutualExclusion",
          "kind": "KIND_CONTRAST"
        }
      },
      "claim": "Without the lock, both processes enter the critical section."
    }
  ]
}
`, out.String())
	var read modelv0.CheckListing
	require.NoError(t, protojson.Unmarshal(out.Bytes(), &read))
	require.True(t, proto.Equal(l, &read))
}
