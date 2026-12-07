//go:build image

package imagetest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/judging"
	"github.com/abrosimov/daidalos/internal/listing"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// The model is named after its directory (D-070), and the tests mount it at /model.
const (
	modelName        = "model"
	activeStatusLine = modelName + " is an active model: the results of its checks are evidence."
	heldStatusLine   = modelName + " is a held model: a candidate, so every result of its checks is held and none is evidence."
)

// templateModel is a copy of the template's files and kept counterexamples,
// the status of its manifest replaced by status.
func templateModel(t *testing.T, status modelv0.ModelStatus) string {
	t.Helper()
	model := t.TempDir()
	copyDir(t, templateDir(t), model)
	require.NoError(t, os.CopyFS(filepath.Join(model, judging.KeptDir), os.DirFS(filepath.Join(templateDir(t), judging.KeptDir))))
	path := filepath.Join(model, "manifest.txtpb")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	manifest := strings.Replace(string(data), "status: MODEL_STATUS_ACTIVE\n", "status: "+status.String()+"\n", 1)
	require.NoError(t, os.WriteFile(path, []byte(manifest), 0o644))
	return model
}

func list(t *testing.T, model string, args ...string) (string, int) {
	t.Helper()
	return runMounted(t, model, "/model", "/model", nil, append([]string{"list"}, args...))
}

type listedCheck struct {
	id, tool, mode, expected, violates, kind, claim string
}

// listed reads the text listing: the status line, a blank line, the column
// heads, then one line per check.
func listed(t *testing.T, out string) (string, []listedCheck) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	require.GreaterOrEqual(t, len(lines), 3, out)
	require.Empty(t, lines[1], out)
	require.Equal(t, []string{"ID", "TOOL", "MODE", "EXPECTED", "VIOLATES", "KIND", "CLAIM"}, strings.Fields(lines[2]), out)
	var checks []listedCheck
	for _, line := range lines[3:] {
		f := strings.Fields(line)
		require.GreaterOrEqual(t, len(f), 7, line)
		checks = append(checks, listedCheck{id: f[0], tool: f[1], mode: f[2], expected: f[3], violates: f[4], kind: f[5], claim: strings.Join(f[6:], " ")})
	}
	return lines[0], checks
}

// ariadne-kadmou[pattern-lists-only-the-checks-it-matches|tests|kadmos://oikos/scenarios/2026/11/SC-00024-a-pattern-lists-only-the-checks-it-matches.md]
func TestAPatternListsOnlyTheChecksItMatches(t *testing.T) {
	out, code := list(t, templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE), "counter.mutex*")

	require.Equal(t, 0, code, out)
	status, checks := listed(t, out)
	require.Equal(t, activeStatusLine, status)
	require.Equal(t, []listedCheck{
		{id: "counter.mutex", tool: "TLC", mode: "EXHAUSTIVE", expected: "HOLDS", violates: "-", kind: "-",
			claim: "With the lock, at most one process is in the critical section in every reachable state of two processes making two increments each."},
		{id: "counter.mutex.no-lock", tool: "TLC", mode: "EXHAUSTIVE", expected: "INVARIANT_VIOLATED", violates: "MutualExclusion", kind: "CONTRAST",
			claim: "Without the lock, both processes enter the critical section."},
		{id: "counter.mutex.simulate", tool: "TLC", mode: "SIMULATE", expected: "HOLDS", violates: "-", kind: "-",
			claim: "With the lock, a thousand random behaviours of three processes making three increments each show no violation of mutual exclusion; a simulation, not an exhaustive result."},
	}, checks)
}

// ariadne-kadmou[listing-names-the-model-status|tests|kadmos://oikos/scenarios/2026/11/SC-00025-a-listing-names-the-model-status.md]
func TestAListingNamesTheModelStatus(t *testing.T) {
	out, code := list(t, templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE))

	require.Equal(t, 0, code, out)
	status, checks := listed(t, out)
	require.Equal(t, activeStatusLine, status)
	var ids []string
	for _, c := range checks {
		ids = append(ids, c.id)
	}
	require.Equal(t, []string{
		"counter.parse", "counter.translation", "counter.mutex", "counter.mutex.no-lock", "counter.done.reachable", "counter.mutex.simulate",
		"counter.apalache.typecheck", "counter.apalache.mutex", "counter.apalache.mutex.no-lock", "counter.apalache.write", "counter.proof",
		"counter.quint.typecheck", "counter.quint.tests", "counter.quint.both-read", "counter.quint.simulate", "counter.quint.mutex",
		"counter.quint.mutex.no-lock", "counter.quint.done.reachable", "counter.quint.translation", "counter.quint.termination",
		"counter.quint.termination.unfair",
	}, ids)
}

func TestTheListingOfAHeldModelReadsAsHeld(t *testing.T) {
	out, code := list(t, templateModel(t, modelv0.ModelStatus_MODEL_STATUS_HELD), "counter.proof")

	require.Equal(t, 0, code, out)
	status, checks := listed(t, out)
	require.Equal(t, heldStatusLine, status)
	require.Len(t, checks, 1)
}

func TestTheListingAsProtobufJSONCarriesTheContentOfTheText(t *testing.T) {
	model := templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE)
	text, code := list(t, model, "counter.mutex*", "counter.proof")
	require.Equal(t, 0, code, text)

	out, code := list(t, model, "--json", "counter.mutex*", "counter.proof")

	require.Equal(t, 0, code, out)
	var l modelv0.CheckListing
	require.NoError(t, protojson.Unmarshal([]byte(out), &l), out)
	var laidOut, rendered bytes.Buffer
	require.NoError(t, listing.WriteJSON(&laidOut, &l))
	require.Equal(t, laidOut.String(), out, "the JSON is in the writer's own layout")
	require.NoError(t, listing.WriteText(&rendered, &l))
	require.Equal(t, text, rendered.String(), "the JSON carries the content of the text form")
	require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, l.GetStatus())
	require.Equal(t, "MutualExclusion", l.GetCheck()[1].GetExpect().GetViolation().GetViolates())
}

func TestAPatternThatMatchesNoCheckExitsWithTheUsageCode(t *testing.T) {
	out, code := list(t, templateModel(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE), "counter.mutex", "counter.mutx*")

	require.Equal(t, int(execution.ExitUsage), code, out)
	require.Equal(t, "daidalos: error: the pattern counter.mutx* matches no check of the manifest\n", out)
}

func TestTheListingOfAnInvalidModelIsItsFindingsWithTheInvalidManifestCode(t *testing.T) {
	fixture := validationFixture(t, "three-findings")
	validated := validate(t, fixture, 3)

	out, code := list(t, modelCopy(t, fixture))

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Equal(t, reportLines(validated), reportLines(out))
	require.Contains(t, out, "daidalos: error: manifest.txtpb is invalid: 3 findings\n")
}
