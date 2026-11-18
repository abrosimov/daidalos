//go:build image

package imagetest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/judging"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	vectorv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/vector/v0"
)

// ariadne-kadmou[witness-declaring-a-projection-writes-a-vector|tests|kadmos://oikos/scenarios/2026/11/SC-00039-a-witness-check-that-declares-a-projection-writes-a-vector.md]
func TestTheTemplatesWitnessDeclaresAProjectionAndItsJudgedRunWritesTheVectorUnderTheScratchDirectory(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	out, code := validateModel(t, model)
	require.Equal(t, 0, code, out)
	require.Empty(t, out, "the template validates with no finding")
	data, err := os.ReadFile(filepath.Join(model, "manifest.txtpb"))
	require.NoError(t, err)
	var m modelv0.Manifest
	require.NoError(t, prototext.Unmarshal(data, &m))
	p := manifestCheck(t, &m, templateWitness).GetProject()
	require.NotEmpty(t, p.GetHide())

	out, code = judge(t, model, templateWitness)

	require.Equal(t, 0, code, out)
	c := onlyCheck(t, readRecord(t, model))
	require.Equal(t, evidencev0.Verdict_VERDICT_PASS, c.GetVerdict(), c.GetReason())
	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome(), "the declaration leaves the kept trace as it was")
	require.Equal(t, "outcome matches; its vector was written to "+judging.VectorPath(templateWitness), c.GetReason())
	written, err := os.ReadFile(filepath.Join(model, filepath.FromSlash(judging.VectorPath(templateWitness))))
	require.NoError(t, err)
	var v vectorv0.Vector
	require.NoError(t, protojson.Unmarshal(written, &v), "the vector reads strictly as daidalos.vector.v0.Vector")
	t.Logf("the vector, %d bytes:\n%s", len(written), written)

	require.Equal(t, "daidalos.vector.v0", v.GetSchemaVersion())
	require.Equal(t, templateWitness, v.GetName())
	require.Equal(t, templateWitness, v.GetProvenance().GetCheckId())
	states := readKeptFile(t, model, templateWitness).GetTrace().GetState()
	require.Len(t, v.GetStep(), len(states)-1)
	require.True(t, proto.Equal(states[0].GetVariable()[p.GetObservationVar()], v.GetSituation()))
	for k, step := range v.GetStep() {
		vars := states[k+1].GetVariable()
		require.True(t, proto.Equal(vars[p.GetEventVar()], step.GetEvent()), "step %d carries %s as its event", k+1, p.GetEventVar())
		require.True(t, proto.Equal(vars[p.GetObservationVar()], step.GetObservation()), "step %d carries %s as its observation", k+1, p.GetObservationVar())
		for _, hidden := range p.GetHide() {
			require.False(t, proto.Equal(vars[hidden], step.GetEvent()) || proto.Equal(vars[hidden], step.GetObservation()), "step %d carries the hidden %s", k+1, hidden)
		}
	}
	require.True(t, proto.Equal(v.GetStep()[len(v.GetStep())-1].GetObservation(), v.GetObservableOutcome()))
	require.NotContains(t, string(written), "boolValue", "lock, the model's only boolean variable, is hidden")
}
