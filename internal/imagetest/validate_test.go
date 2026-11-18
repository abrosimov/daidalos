//go:build image

package imagetest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
)

func validationFixture(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join(repositoryRoot(t), "internal", "validation", "testdata", name)
}

func sampleAsManifest(t *testing.T, sample string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot(t), "proto", "daidalos", "model", "v0", "testdata", sample))
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "manifest.txtpb"), data, 0o644))
	return dir
}

func validate(t *testing.T, dir string, findings int) string {
	t.Helper()
	model, out, code := runInImage(t, dir, "validate")

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	noun := "findings"
	if findings == 1 {
		noun = "finding"
	}
	require.Contains(t, out, "daidalos: error: manifest.txtpb is invalid: "+strconv.Itoa(findings)+" "+noun+"\n")
	require.Len(t, reportLines(out), findings, out)
	require.NoDirExists(t, filepath.Join(model, execution.ScratchDir), "nothing ran")
	return out
}

func reportLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if line != "" && !strings.HasPrefix(line, "daidalos: error: ") {
			lines = append(lines, line)
		}
	}
	return lines
}

// ariadne-kadmou[misspelt-manifest-key-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00014-a-misspelt-key-in-a-manifest-is-refused.md]
func TestAMisspeltKeyInAManifestIsRefused(t *testing.T) {
	out := validate(t, sampleAsManifest(t, "refused-misspelt-expect.txtpb"), 1)

	require.Contains(t, out, "manifest.txtpb:19:3: R1: not a daidalos.model.v0.Manifest: unknown field: expected\n")
}

// ariadne-kadmou[counterexample-policy-field-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused.md]
func TestAManifestThatDeclaresACounterexamplePolicyIsRefused(t *testing.T) {
	out := validate(t, sampleAsManifest(t, "refused-counterexamples-field.txtpb"), 1)

	require.Contains(t, out, "manifest.txtpb:9:1: R1: not a daidalos.model.v0.Manifest: unknown field: counterexamples\n")
}

// ariadne-kadmou[expected-violation-without-property-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00018-an-expected-violation-without-a-property-is-reported.md]
func TestAnExpectedViolationWithoutAPropertyIsReported(t *testing.T) {
	out := validate(t, validationFixture(t, "expected-violation-without-property"), 1)

	require.Contains(t, out, "manifest.txtpb: R7 check[counter.mutex.no-lock].expect.violation.violates: the check expects INVARIANT_VIOLATED and names no property")
}

// ariadne-kadmou[apalache-contrast-two-invariants-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00019-an-apalache-contrast-listing-two-invariants-is-refused.md]
func TestAnApalacheContrastListingTwoInvariantsIsRefused(t *testing.T) {
	out := validate(t, validationFixture(t, "apalache-contrast-two-invariants"), 1)

	require.Contains(t, out, "manifest.txtpb: R7 check[kernel.filled.contrast].apalache.inv: the check expects Filled violated and lists the invariants Ranges and Filled")
}

// ariadne-kadmou[construct-without-holding-check-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00020-a-construct-no-holding-check-establishes-is-reported.md]
func TestAConstructNoHoldingCheckEstablishesIsReported(t *testing.T) {
	out := validate(t, validationFixture(t, "construct-only-by-contrast"), 1)

	require.Contains(t, out, "manifest.txtpb: INV-00023 constructs[mutual-exclusion]: no check expecting a holding outcome establishes mutual-exclusion")
}

// ariadne-kadmou[three-findings-in-one-run|tests|kadmos://oikos/requirements/2026/10/REQ-00017-validate-a-model-directory.md]
func TestThreeFindingsInOneDirectoryAreReportedInOneRun(t *testing.T) {
	out := validate(t, validationFixture(t, "three-findings"), 3)

	require.Equal(t, []string{
		"manifest.txtpb: INV-00024 check[#3].id: counter.mutex is already the id of check #1; check ids are unique within the manifest",
		"manifest.txtpb: R7 check[counter.mutex.no-lock].expect.violation.violates: the check expects INVARIANT_VIOLATED and names no property; violates names the one property that must be violated, an INVARIANT of Counter_nolock.cfg",
		"manifest.txtpb: R10 check[#3].deadlock_reason: required: Counter_done.cfg sets CHECK_DEADLOCK FALSE, and the check states no reason why deadlock checking is off",
	}, reportLines(out))
}
