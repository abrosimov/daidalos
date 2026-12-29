//go:build image

package imagetest

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"

	"github.com/abrosimov/daidalos/internal/execution"
)

func validationFixture(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join(repositoryRoot(t), "internal", "validation", "testdata", name)
}

// templateWithUnknownKey is a copy of the template whose manifest has old
// replaced by replacement, which carries key, a key the manifest schema does
// not declare; it returns the copy and the line and column at which the
// reader reports key.
func templateWithUnknownKey(t *testing.T, old, replacement, key string) (string, string) {
	t.Helper()
	model := modelCopy(t, templateDir(t))
	path := filepath.Join(model, "manifest.txtpb")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), old)
	text := strings.Replace(string(data), old, replacement, 1)
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	at := strings.Index(text, replacement) + strings.Index(replacement, key)
	line := strings.Count(text[:at], "\n") + 1
	column := at - (strings.LastIndex(text[:at], "\n") + 1) + 1
	return model, fmt.Sprintf("%d:%d", line, column)
}

// modelCopy copies the fixture directory, subdirectories included, to a
// directory of its own.
func modelCopy(t *testing.T, dir string) string {
	t.Helper()
	model := t.TempDir()
	require.NoError(t, os.CopyFS(model, os.DirFS(dir)))
	return model
}

// snapshot is every file and directory of the model outside .build/, with
// its mode and the sha256 of its content.
func snapshot(t *testing.T, model string) map[string]string {
	t.Helper()
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(model, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(model, p)
		if err != nil {
			return err
		}
		if rel == execution.ScratchDir {
			return fs.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[rel] = info.Mode().String()
		if d.Type().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			files[rel] += " " + fmt.Sprintf("%x", sha256.Sum256(data))
		}
		return nil
	}))
	return files
}

// validateModel validates the model directory in the image and requires
// that nothing outside .build/ changed (INV-00011).
func validateModel(t *testing.T, model string) (string, int) {
	t.Helper()
	before := snapshot(t, model)

	out, code := runMounted(t, model, "/model", "/model", nil, []string{"validate"})

	require.Equal(t, before, snapshot(t, model), "validation changes nothing outside %s/", execution.ScratchDir)
	return out, code
}

// manifestFileOf is the manifest file the image reads in dir: daidalos.jsonc
// when the directory holds one, manifest.txtpb otherwise.
func manifestFileOf(t *testing.T, dir string) string {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "daidalos.jsonc")); err == nil {
		return "daidalos.jsonc"
	}
	return "manifest.txtpb"
}

func validate(t *testing.T, dir string, findings int) string {
	t.Helper()
	out, code := validateModel(t, modelCopy(t, dir))

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	noun := "findings"
	if findings == 1 {
		noun = "finding"
	}
	require.Contains(t, out, "daidalos: error: "+manifestFileOf(t, dir)+" is invalid: "+strconv.Itoa(findings)+" "+noun+"\n")
	require.Len(t, reportLines(out), findings, out)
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
	model, position := templateWithUnknownKey(t, "  expect {\n", "  expected {\n", "expected")

	out := validate(t, model, 1)

	require.Contains(t, out, "manifest.txtpb:"+position+": R1: not a daidalos.model.v0.Manifest: unknown field: expected\n")
}

// ariadne-kadmou[counterexample-policy-field-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused.md]
func TestAManifestThatDeclaresACounterexamplePolicyIsRefused(t *testing.T) {
	model, position := templateWithUnknownKey(t, "status: MODEL_STATUS_ACTIVE\n", "status: MODEL_STATUS_ACTIVE\ncounterexamples: DERIVED\n", "counterexamples")

	out := validate(t, model, 1)

	require.Contains(t, out, "manifest.txtpb:"+position+": R1: not a daidalos.model.v0.Manifest: unknown field: counterexamples\n")
}

// ariadne-kadmou[expected-violation-without-property-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00018-an-expected-violation-without-a-property-is-reported.md]
func TestAnExpectedViolationWithoutAPropertyIsReported(t *testing.T) {
	out := validate(t, validationFixture(t, "expected-violation-without-property"), 1)

	require.Contains(t, out, "daidalos.jsonc: R7 check[counter.mutex.no-lock].expect.violation.violates: the check expects INVARIANT_VIOLATED and names no property")
}

// ariadne-kadmou[apalache-contrast-two-invariants-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00019-an-apalache-contrast-listing-two-invariants-is-refused.md]
func TestAnApalacheContrastListingTwoInvariantsIsRefused(t *testing.T) {
	out := validate(t, validationFixture(t, "apalache-contrast-two-invariants"), 1)

	require.Contains(t, out, "daidalos.jsonc: R7 check[kernel.filled.contrast].apalache.inv: the check expects Filled violated and lists the invariants Ranges and Filled")
}

// ariadne-kadmou[construct-without-holding-check-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00020-a-construct-no-holding-check-establishes-is-reported.md]
func TestAConstructNoHoldingCheckEstablishesIsReported(t *testing.T) {
	out := validate(t, validationFixture(t, "construct-only-by-contrast"), 1)

	require.Contains(t, out, "daidalos.jsonc: INV-00023 constructs[mutual-exclusion]: no check expecting a holding outcome establishes mutual-exclusion")
}

// ariadne-kadmou[three-findings-in-one-run|tests|kadmos://oikos/requirements/2026/10/REQ-00017-validate-a-model-directory.md]
func TestThreeFindingsInOneDirectoryAreReportedInOneRun(t *testing.T) {
	out := validate(t, validationFixture(t, "three-findings"), 3)

	require.Equal(t, []string{
		"daidalos.jsonc: INV-00024 check[#3].id: counter.mutex is already the id of check #1; check ids are unique within the manifest",
		"daidalos.jsonc: R7 check[counter.mutex.no-lock].expect.violation.violates: the check expects INVARIANT_VIOLATED and names no property; violates names the one property that must be violated, an INVARIANT of Counter_nolock.cfg",
		"daidalos.jsonc: R10 check[#3].deadlockReason: required: Counter_done.cfg sets CHECK_DEADLOCK FALSE, and the check states no reason why deadlock checking is off",
	}, reportLines(out))
}

// ariadne-kadmou[undeclared-configuration-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00021-an-undeclared-configuration-is-reported.md]
func TestAnUndeclaredConfigurationIsReported(t *testing.T) {
	out := validate(t, validationFixture(t, "undeclared-configuration"), 1)

	require.Equal(t, []string{
		"Counter_extra.cfg: R3: no check names this configuration, so it is never checked; name it in a check's config, or remove it",
	}, reportLines(out))
}

// ariadne-kadmou[two-modules-with-one-name-refused|tests|kadmos://oikos/scenarios/2026/11/SC-00022-two-listed-modules-with-one-name-are-refused.md]
func TestTwoListedModulesWithOneNameAreRefused(t *testing.T) {
	out := validate(t, validationFixture(t, "two-modules-one-name"), 1)

	require.Equal(t, []string{
		"spec/Graph.tla: INV-00021: probes/Graph.tla and spec/Graph.tla both carry the module name Graph; a module name resolves to exactly one source, so the tools cannot tell which one a reference means",
	}, reportLines(out))
}

// Split so that this file declares no code anchor of its own.
const anchorMarker = "ariadne-" + "kadmou"

// ariadne-kadmou[held-model-evidences-anchor-reported|tests|kadmos://oikos/scenarios/2026/11/SC-00023-a-held-model-with-an-evidences-anchor-is-reported.md]
func TestAHeldModelWithAnEvidencesAnchorIsReported(t *testing.T) {
	model := modelCopy(t, validationFixture(t, "held-model-with-evidences-anchor"))
	manifest := filepath.Join(model, "daidalos.jsonc")
	data, err := os.ReadFile(manifest)
	require.NoError(t, err)
	anchor := "// " + anchorMarker + "[counter-mutex-evidence|evidences|kadmos://oikos/concepts/counter/counter-mutual-exclusion.md]\n"
	require.Contains(t, string(data), "// EVIDENCES ANCHOR\n")
	text := strings.Replace(string(data), "// EVIDENCES ANCHOR\n", anchor, 1)
	require.NoError(t, os.WriteFile(manifest, []byte(text), 0o644))
	anchorLine := strings.Count(text[:strings.Index(text, anchor)], "\n") + 1

	out := validate(t, model, 1)

	require.Equal(t, []string{
		"daidalos.jsonc:" + strconv.Itoa(anchorLine) + ": R31: the model is MODEL_STATUS_HELD and the anchor counter-mutex-evidence is an evidences link; a held model is a candidate, not a contract, so its results are no evidence: remove the anchor or make the model MODEL_STATUS_ACTIVE",
	}, reportLines(out))
}

func TestAModuleThatDoesNotParseIsReportedWithSANYsMessage(t *testing.T) {
	model := modelCopy(t, validationFixture(t, "undeclared-configuration"))
	require.NoError(t, os.Remove(filepath.Join(model, "Counter_extra.cfg")))
	module := filepath.Join(model, "Counter.tla")
	data, err := os.ReadFile(module)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(module, []byte(strings.Replace(string(data), "vars == <<pc, lock>>", "vars == <<pc, lock>> +", 1)), 0o644))

	out := validate(t, model, 1)

	lines := reportLines(out)
	require.True(t, strings.HasPrefix(lines[0], "Counter.tla: R4: does not parse with the pinned SANY: ***Parse Error***; "), lines[0])
	require.Contains(t, lines[0], "Could not parse module Counter from file /model/Counter.tla")
}

// hostingModels lays out two sibling models: process_hosting, whose module
// Hosting.tla extends the module of its dependency
// ../hosting_lifecycle/HostingLifecycle.tla.
func hostingModels(t *testing.T) string {
	t.Helper()
	parent := t.TempDir()
	model := filepath.Join(parent, "process_hosting")
	require.NoError(t, os.CopyFS(model, os.DirFS(validationFixture(t, "undeclared-configuration"))))
	require.NoError(t, os.Remove(filepath.Join(model, "Counter_extra.cfg")))
	manifest := filepath.Join(model, "daidalos.jsonc")
	data, err := os.ReadFile(manifest)
	require.NoError(t, err)
	const status = `"revision": 1,`
	require.Contains(t, string(data), status)
	text := strings.Replace(string(data), status, status+` "dependsOn": ["../hosting_lifecycle/HostingLifecycle.tla"],`, 1)
	laidOut, err := hujson.Format([]byte(text))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(manifest, laidOut, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(model, "Hosting.tla"), []byte("---- MODULE Hosting ----\nEXTENDS HostingLifecycle\n====\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(parent, "hosting_lifecycle"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(parent, "hosting_lifecycle", "HostingLifecycle.tla"),
		[]byte("---- MODULE HostingLifecycle ----\nEXTENDS Naturals\nStates == 1..3\n====\n"), 0o644))
	return parent
}

func TestASourceDependencyResolvesWhenTheDirectoryHoldingBothModelsIsMounted(t *testing.T) {
	parent := hostingModels(t)

	out, code := runMounted(t, parent, "/work", "/work/process_hosting", nil, []string{"validate"})

	require.Equal(t, 0, code, out)
	require.Empty(t, out)
}

func TestASourceDependencyOutsideTheMountIsReportedByPath(t *testing.T) {
	parent := hostingModels(t)

	out, code := runMounted(t, filepath.Join(parent, "process_hosting"), "/model", "/model", nil, []string{"validate"})

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Equal(t, []string{
		"daidalos.jsonc: R22 dependsOn[../hosting_lifecycle/HostingLifecycle.tla]: ../hosting_lifecycle/HostingLifecycle.tla lies outside the mount; mount the directory that holds both models, such as their repository, and validate in the model directory",
		"Hosting.tla:2: R20: EXTENDS HostingLifecycle resolves to no source: no module of the unit, dependency or registry library is named HostingLifecycle",
	}, reportLines(out))
}

// ariadne-kadmou[validation-writes-only-under-the-scratch-directory|tests|kadmos://oikos/invariants/2026/10/INV-00011-a-judged-run-writes-only-under-the-scratch-directory.md#Statement]
func TestValidationChangesNothingOutsideTheScratchDirectory(t *testing.T) {
	model := modelCopy(t, validationFixture(t, "undeclared-configuration"))
	orphan := filepath.Join(model, "counterexamples", "counter.mutex.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(orphan), 0o755))
	require.NoError(t, os.WriteFile(orphan, []byte("{}\n"), 0o644))

	out, code := validateModel(t, model)

	require.Equal(t, int(execution.ExitInvalidManifest), code, out)
	require.Len(t, reportLines(out), 2, out)
	require.FileExists(t, orphan, "validation never deletes a kept counterexample")
	require.DirExists(t, filepath.Join(model, execution.ScratchDir), "SANY parsed the module under the scratch directory")
}
