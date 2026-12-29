package validation

import (
	"bytes"
	"errors"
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

	require.Equal(t, `daidalos.jsonc:19:3: R1: not a daidalos.model.v0.Manifest: unknown field: expected
Counter.cfg:2: R3: not a TLC configuration
daidalos.jsonc: R7 check[counter.mutex.no-lock].expect.violation.violates: names no property
`, report.String())
}

func TestEveryWarningIsOneLineWithItsPositionTheWordWarningItsRuleAndField(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, WriteWarnings(&out, []Finding{
		{Rule: "R1", File: ManifestFile, Line: 19, Column: 3, Field: "checks[0].expected", Message: "expected is not a key of daidalos.model.v0.Check; did you mean expect?"},
		{Rule: "R1", File: ManifestFile, Line: 30, Message: "no column"},
		{Rule: "R1", File: ManifestFile, Message: "no position"},
	}))

	require.Equal(t, `daidalos.jsonc:19:3: warning: R1 checks[0].expected: expected is not a key of daidalos.model.v0.Check; did you mean expect?
daidalos.jsonc:30: warning: R1: no column
daidalos.jsonc: warning: R1: no position
`, out.String())
}

func TestNoWarningWritesNothing(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, WriteWarnings(&out, nil))

	require.Empty(t, out.String())
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestAWarningThatCannotBeWrittenIsAnErrorKeepingItsCause(t *testing.T) {
	cause := errors.New("stderr is closed")

	err := WriteWarnings(failingWriter{err: cause}, []Finding{{Rule: "R1", File: ManifestFile, Message: "x"}})

	require.ErrorIs(t, err, cause)
}
