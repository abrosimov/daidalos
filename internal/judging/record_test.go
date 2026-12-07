package judging

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func summaryRecord(status modelv0.ModelStatus) *evidencev0.RunRecord {
	return &evidencev0.RunRecord{
		Model:       "Counter",
		ModelStatus: status,
		Check: []*evidencev0.CheckResult{
			{Id: "counter.mutex", Verdict: evidencev0.Verdict_VERDICT_PASS, Reason: "outcome matches",
				Reach: &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_EXHAUSTIVE, Extent: "every reachable state of Counter.cfg"}},
			{Id: "counter.mutex.no-lock", Verdict: evidencev0.Verdict_VERDICT_FAIL, Reason: "expected a violation of MutualExclusion; none occurred",
				Reach: &evidencev0.Reach{Kind: evidencev0.ReachKind_REACH_KIND_BOUNDED, Extent: "every behaviour of up to 10 steps"}},
			{Id: "counter.slow", Verdict: evidencev0.Verdict_VERDICT_INCONCLUSIVE, Reason: "the check's deadline of 900 s stopped the tool"},
		},
	}
}

func TestTheSummaryNamesTheModelsStatusEveryVerdictAndTheRecord(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, WriteSummary(&out, summaryRecord(modelv0.ModelStatus_MODEL_STATUS_ACTIVE), ".build/run-record.json"))

	require.Equal(t, `Counter is an active model: the results of its checks are evidence.

ID                     VERDICT       REACH                                             REASON
counter.mutex          PASS          exhaustive: every reachable state of Counter.cfg  outcome matches
counter.mutex.no-lock  FAIL          bounded: every behaviour of up to 10 steps        expected a violation of MutualExclusion; none occurred
counter.slow           INCONCLUSIVE  -                                                 the check's deadline of 900 s stopped the tool

3 checks: 1 pass, 1 fail, 1 inconclusive. The record is .build/run-record.json.
`, out.String())
}

func TestEveryResultOfAHeldModelReadsAsHeld(t *testing.T) {
	var out bytes.Buffer
	r := summaryRecord(modelv0.ModelStatus_MODEL_STATUS_HELD)
	r.UnestablishedConstruct = []string{"mutual-exclusion"}

	require.NoError(t, WriteSummary(&out, r, "out/record.json"))

	require.Equal(t, `Counter is a held model: a candidate, so every result of its checks is held and none is evidence.

ID                     VERDICT              REACH                                             REASON
counter.mutex          PASS (held)          exhaustive: every reachable state of Counter.cfg  outcome matches
counter.mutex.no-lock  FAIL (held)          bounded: every behaviour of up to 10 steps        expected a violation of MutualExclusion; none occurred
counter.slow           INCONCLUSIVE (held)  -                                                 the check's deadline of 900 s stopped the tool

3 checks: 1 pass, 1 fail, 1 inconclusive, for a held model; no passing holding check establishes mutual-exclusion. The record is out/record.json.
`, out.String())
}

func TestTheSummaryOfOneCheckCountsOneCheck(t *testing.T) {
	var out bytes.Buffer
	r := summaryRecord(modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	r.Check = r.Check[:1]

	require.NoError(t, WriteSummary(&out, r, RecordFile))

	require.Contains(t, out.String(), "\n1 check: 1 pass, 0 fail, 0 inconclusive. The record is .build/run-record.json.\n")
}

func TestTheRecordIsWrittenInTheStableLayoutCreatingItsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out", "record.json")
	r := summaryRecord(modelv0.ModelStatus_MODEL_STATUS_ACTIVE)

	require.NoError(t, WriteRecord(path, r))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	want, err := jsonform.Stable(r)
	require.NoError(t, err)
	require.Equal(t, string(want), string(got))
}
