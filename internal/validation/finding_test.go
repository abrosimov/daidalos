package validation

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTheReportHasOneLineAFindingWithItsFileLineRuleAndField(t *testing.T) {
	var report bytes.Buffer

	require.NoError(t, WriteReport(&report, []Finding{
		{Rule: "R1", File: ManifestFile, Line: 19, Column: 3, Message: "not a daidalos.model.v0.Manifest: unknown field: expected"},
		{Rule: "R3", File: "Counter.cfg", Line: 2, Message: "not a TLC configuration"},
		{Rule: "R7", File: ManifestFile, Field: "check[counter.mutex.no-lock].expect.violation.violates", Message: "names no property"},
	}))

	require.Equal(t, `manifest.txtpb:19:3: R1: not a daidalos.model.v0.Manifest: unknown field: expected
Counter.cfg:2: R3: not a TLC configuration
manifest.txtpb: R7 check[counter.mutex.no-lock].expect.violation.violates: names no property
`, report.String())
}
