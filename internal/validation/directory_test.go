package validation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func TestAnUndeclaredConfigurationIsReportedAsR3(t *testing.T) {
	findings := fixture(t, "undeclared-configuration")

	require.Equal(t, []Finding{{Rule: "R3", File: "Counter_extra.cfg",
		Message: "no check names this configuration, so it is never checked; name it in a check's config, or remove it"}}, findings)
}

// ariadne-kadmou[validation-matches-the-directory-and-the-manifest|tests|kadmos://oikos/invariants/2026/10/INV-00017-the-manifest-and-the-directory-name-the-same-files.md#Statement]
func TestTheManifestAndTheDirectoryNameTheSameModulesAndConfigurations(t *testing.T) {
	const module = "---- MODULE Extra ----\n====\n"
	runRuleCases(t, []ruleCase{
		{name: "an undeclared configuration", files: map[string]string{"Counter_extra.cfg": "SPECIFICATION Spec\n"},
			want: []place{{Rule: "R3", File: "Counter_extra.cfg"}}},
		{name: "the tools' generated files", files: map[string]string{
			"Counter_TTrace_1700000000.tla":                            module,
			"states/26-11-17/MC.tla":                                   module,
			"_apalache-out/Counter.tla":                                module,
			".tlacache/Counter.tlaps/fingerprints.history/Counter.tla": module,
		}},
		{name: "the reserved directories", files: map[string]string{
			".build/tmp/Extra.tla":       module,
			"counterexamples/Extra.cfg":  "SPECIFICATION Spec\n",
			"counterexamples/Extra.json": "{}\n",
		}, want: []place{{Rule: "R24", File: "counterexamples/Extra.cfg"}, {Rule: "R24", File: "counterexamples/Extra.json"}}},
		{name: "a module in a subdirectory", files: map[string]string{"spec/Extra.tla": module}},
		{name: "a listed configuration that is missing, reported once where the manifest names it", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Config = "Counter_missing.cfg"
		}, remove: []string{"Counter_stuck.cfg"}, want: []place{inManifest("R3", "check[counter.stuck].config")}},
		{name: "files other than modules and configurations", files: map[string]string{"README.md": "# Counter\n", "Counter.tla.old": module}},
	})
}

// ariadne-kadmou[validation-reports-orphan-kept-counterexamples|tests|kadmos://oikos/invariants/2026/11/INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten.md#Statement]
func TestEveryKeptCounterexampleIsNamedAfterACheckExpectingAViolation(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "the kept file of a contrast, a witness, a finding and a probe", files: map[string]string{
			"counterexamples/counter.mutex.no-lock.json":      "{}\n",
			"counterexamples/counter.done.reachable.json":     "{}\n",
			"counterexamples/counter.termination.unfair.json": "{}\n",
			"counterexamples/counter.stuck.json":              "{}\n",
		}},
		{name: "the native document beside a kept file", files: map[string]string{
			"counterexamples/counter.mutex.no-lock.json":           "{}\n",
			"counterexamples/counter.mutex.no-lock.native.tlc.txt": "report\n",
		}},
		{name: "an orphan with its native document, reported once", files: map[string]string{
			"counterexamples/counter.mutex.json":           "{}\n",
			"counterexamples/counter.mutex.native.tlc.txt": "report\n",
		}, want: []place{{Rule: "R24", File: "counterexamples/counter.mutex.json"}}},
		{name: "a native document an orphan left behind", files: map[string]string{
			"counterexamples/counter.mutex.native.tlc.txt":    "report\n",
			"counterexamples/counter.renamed.native.itf.json": "{}\n",
		}, want: []place{{Rule: "R24", File: "counterexamples/counter.mutex.native.tlc.txt"}, {Rule: "R24", File: "counterexamples/counter.renamed.native.itf.json"}}},
		{name: "the native document of another tool", files: map[string]string{
			"counterexamples/counter.mutex.no-lock.json":            "{}\n",
			"counterexamples/counter.mutex.no-lock.native.itf.json": "{}\n",
		}, want: []place{{Rule: "R24", File: "counterexamples/counter.mutex.no-lock.native.itf.json"}},
			message: "orphan: check counter.mutex.no-lock runs another tool"},
		{name: "a file named after a check expecting a holding outcome", files: map[string]string{"counterexamples/counter.mutex.json": "{}\n"},
			want:    []place{{Rule: "R24", File: "counterexamples/counter.mutex.json"}},
			message: "orphan: check counter.mutex expects a holding outcome, so it owns no kept counterexample"},
		{name: "a file named after no check", files: map[string]string{"counterexamples/counter.renamed.json": "{}\n"},
			want:    []place{{Rule: "R24", File: "counterexamples/counter.renamed.json"}},
			message: "orphan: no check of the manifest has the id counter.renamed; a renamed or removed check left it; the tool never deletes a kept counterexample"},
		{name: "a file that is not a kept counterexample", files: map[string]string{
			"counterexamples/counter.mutex.no-lock.txt":      "trace\n",
			"counterexamples/old/counter.mutex.no-lock.json": "{}\n",
		}, want: []place{{Rule: "R24", File: "counterexamples/counter.mutex.no-lock.txt"}, {Rule: "R24", File: "counterexamples/old/counter.mutex.no-lock.json"}}},
		{name: "counterexamples as a file", files: map[string]string{"counterexamples": "{}\n"},
			want: []place{{Rule: "R24", File: "counterexamples"}}},
	})
}

func TestValidationLeavesAnOrphanInPlace(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "undeclared-configuration"))))
	orphan := filepath.Join(dir, "counterexamples", "counter.mutex.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(orphan), 0o755))
	require.NoError(t, os.WriteFile(orphan, []byte("{}\n"), 0o644))

	findings := validateWith(t, os.DirFS(dir), ".", &fakeParser{})

	require.Contains(t, placesOf(findings), place{Rule: "R24", File: "counterexamples/counter.mutex.json"})
	require.FileExists(t, orphan)
}
