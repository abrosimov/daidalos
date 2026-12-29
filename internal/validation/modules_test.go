package validation

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func TestTwoListedModulesWithOneNameAreRefusedNamingBothPaths(t *testing.T) {
	findings := fixture(t, "two-modules-one-name")

	require.Equal(t, []Finding{{Rule: "INV-00021", File: "spec/Graph.tla",
		Message: "probes/Graph.tla and spec/Graph.tla both carry the module name Graph; a module name resolves to exactly one source, so the tools cannot tell which one a reference means"}}, findings)
}

// addModule leaves the manifest as it is: a module is a .tla file of the
// unit, which the manifest no longer lists (D-072); the case's files add it.
func addModule(string) func(*modelv0.Manifest) {
	return func(*modelv0.Manifest) {}
}

func extending(name string, extends ...string) string {
	text := "---- MODULE " + name + " ----\n"
	for _, e := range extends {
		text += "EXTENDS " + e + "\n"
	}
	return text + "====\n"
}

// ariadne-kadmou[validation-resolves-each-module-to-one-source|tests|kadmos://oikos/invariants/2026/10/INV-00021-every-module-reference-resolves-to-exactly-one-source.md#Statement]
func TestEveryModuleReferenceResolvesToExactlyOneSource(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "a module extending one in another subdirectory", change: func(m *modelv0.Manifest) {
			addModule("configs/MC_C1.tla")(m)
			addModule("spec/WorkflowVM.tla")(m)
		}, files: map[string]string{"configs/MC_C1.tla": extending("MC_C1", "WorkflowVM"), "spec/WorkflowVM.tla": extending("WorkflowVM", "Naturals")}},
		{name: "a module extending a source dependency and a declared library", change: addModule("Hosting.tla"),
			files: map[string]string{"Hosting.tla": extending("Hosting", "Locks, SequencesExt")}},
		{name: "two listed modules with one name", change: func(m *modelv0.Manifest) {
			addModule("spec/Graph.tla")(m)
			addModule("probes/Graph.tla")(m)
		}, files: map[string]string{"spec/Graph.tla": extending("Graph"), "probes/Graph.tla": extending("Graph")},
			want: []place{{Rule: "INV-00021", File: "spec/Graph.tla"}}, message: "probes/Graph.tla and spec/Graph.tla both carry the module name Graph"},
		{name: "a listed module named like a source dependency", change: addModule("lib/Locks.tla"),
			files:   map[string]string{"lib/Locks.tla": extending("Locks")},
			want:    []place{inManifest("INV-00021", "dependsOn[../shared/Locks.tla]")},
			message: "lib/Locks.tla and ../shared/Locks.tla both carry the module name Locks"},
		{name: "a model module named like a registry module", change: addModule("SequencesExt.tla"),
			files: map[string]string{"SequencesExt.tla": extending("SequencesExt")},
			want:  []place{{Rule: "R21", File: "SequencesExt.tla"}}, message: "SequencesExt.tla carries the name of the module SequencesExt of the registry library community-modules"},
		{name: "a name nothing provides", change: addModule("Extra.tla"), files: map[string]string{"Extra.tla": extending("Extra", "Missing")},
			want: []place{{Rule: "R20", File: "Extra.tla"}}, message: "EXTENDS Missing resolves to no source: no module of the unit, dependency or registry library is named Missing"},
		{name: "a declared library module the check's tool does not resolve", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.typecheck").Module = "Apa.tla"
			addModule("Apa.tla")(m)
		}, files: map[string]string{"Apa.tla": "---- MODULE Apa ----\nEXTENDS Naturals\nB == INSTANCE Bitwise\n====\n"},
			want: []place{{Rule: "R20", File: "Apa.tla"}}, message: "INSTANCE Bitwise does not resolve for APALACHE, the tool of check counter.typecheck: the registry says APALACHE does not resolve the module Bitwise of the library community-modules (D-034)"},
		{name: "a reference to a module nested in the same file", change: addModule("Outer.tla"),
			files: map[string]string{"Outer.tla": "---- MODULE Outer ----\n---- MODULE Inner ----\nX == 1\n====\nI == INSTANCE Inner\n====\n"}},
	})
}

func TestASourceDependencyLiesInsideTheMount(t *testing.T) {
	tests := []struct {
		name    string
		deps    []string
		want    []place
		message string
	}{
		{name: "outside the mount", deps: []string{"../../../hosting_lifecycle/HostingLifecycle.tla"},
			want: []place{inManifest("R22", "dependsOn[../../../hosting_lifecycle/HostingLifecycle.tla]")}, message: "lies outside the mount"},
		{name: "inside the mount and missing", deps: []string{"../hosting_lifecycle/HostingLifecycle.tla"},
			want: []place{inManifest("R3", "dependsOn[../hosting_lifecycle/HostingLifecycle.tla]")}, message: "names the module ../hosting_lifecycle/HostingLifecycle.tla, which does not exist"},
		{name: "absolute", deps: []string{"/models/shared/Locks.tla"},
			want: []place{inManifest("R22", "dependsOn[/models/shared/Locks.tla]")}},
		{name: "not a module", deps: []string{"../shared/Locks.cfg"},
			want: []place{inManifest("R22", "dependsOn[../shared/Locks.cfg]")}},
		{name: "empty", deps: []string{""}, want: []place{inManifest("R22", "dependsOn[#1]")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := validateFS(t, conformanceWith(t, func(m *modelv0.Manifest) { m.DependsOn = tt.deps }, nil))

			require.Equal(t, tt.want, placesOf(findings), "%v", findings)
			if tt.message != "" {
				require.Contains(t, findings[0].Message, tt.message)
			}
		})
	}
}

func TestADependencyResolvesOnlyWithItsDirectoryMounted(t *testing.T) {
	hosting := fstest.MapFS{
		"process_hosting/daidalos.jsonc":         {Data: readFile(t, filepath.Join("testdata", "undeclared-configuration", ManifestFile))},
		"process_hosting/Counter.tla":            {Data: []byte(extending("Counter", "HostingLifecycle"))},
		"process_hosting/Counter.cfg":            {Data: []byte("SPECIFICATION Spec\n")},
		"hosting_lifecycle/HostingLifecycle.tla": {Data: []byte(extending("HostingLifecycle", "Naturals"))},
	}
	withDependency := func(fsys fstest.MapFS) fstest.MapFS {
		out := fstest.MapFS{}
		for name, f := range fsys {
			out[name] = f
		}
		manifest := string(out["process_hosting/daidalos.jsonc"].Data)
		out["process_hosting/daidalos.jsonc"] = &fstest.MapFile{Data: []byte(laidOut(t, replaceOnce(t, manifest, `"status":   "MODEL_STATUS_ACTIVE",`,
			`"status":   "MODEL_STATUS_ACTIVE", "dependsOn": ["../hosting_lifecycle/HostingLifecycle.tla"],`)))}
		return out
	}
	parent := withDependency(hosting)

	require.Empty(t, validateWith(t, parent, "process_hosting", &fakeParser{}))

	alone, err := fs.Sub(parent, "process_hosting")
	require.NoError(t, err)
	findings := validateWith(t, alone, ".", &fakeParser{})
	require.Equal(t, []place{
		inManifest("R22", "dependsOn[../hosting_lifecycle/HostingLifecycle.tla]"),
		{Rule: "R20", File: "Counter.tla"},
	}, placesOf(findings))
}

func TestEveryListedModuleIsParsedWithTheDirectoriesOfTheModelsModules(t *testing.T) {
	parser := &fakeParser{}

	require.Empty(t, validateWith(t, mounted(conformanceModel(t, nil)), mountedModelDir, parser))

	require.Equal(t, []string{"models/counter/Counter.tla", "models/counter/Counter_proof.tla", "models/counter/MC_Counter.tla", "models/counter/counterLock.tla"}, parser.parsed)
	require.Equal(t, []string{"models/counter", "models/shared"}, parser.searchPath)
}

func TestAModuleThatDoesNotParseIsReportedWithSANYsMessage(t *testing.T) {
	parser := &fakeParser{reports: map[string]string{"models/counter/Counter.tla": sanyParseError}}

	findings := validateWith(t, mounted(conformanceModel(t, nil)), mountedModelDir, parser)

	require.Equal(t, []Finding{{Rule: "R4", File: "Counter.tla",
		Message: `does not parse with the pinned SANY: ***Parse Error***; Encountered "====" at line 4, column 1 and token "+"; In module Counter; Could not parse module Counter from file Counter.tla`}}, findings)
	require.Equal(t, []string{"models/counter/Counter.tla", "models/counter/counterLock.tla"}, parser.parsed, "the modules extending Counter are not parsed")
}

func TestAModuleWithANameThatDoesNotResolveIsNotParsed(t *testing.T) {
	parser := &fakeParser{}
	fsys := conformanceWith(t, nil, map[string]string{"MC_Counter.tla": extending("MC_Counter", "Counter, Missing")})

	findings := validateWith(t, mounted(fsys), mountedModelDir, parser)

	require.Equal(t, []place{{Rule: "R20", File: "MC_Counter.tla"}}, placesOf(findings))
	require.Equal(t, 2, findings[0].Line)
	require.NotContains(t, parser.parsed, "models/counter/MC_Counter.tla")
}

func TestAnExpectedAssumptionViolationNamesANamedAssumeOfItsModules(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "an ASSUME no module declares", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.bound.zero").Expect.GetViolation().Violates = "BoundSmall"
		}, want: []place{inManifest("R7", "check[counter.bound.zero].expect.violation.violates")},
			message: "names BoundSmall, which no named ASSUME of Counter.tla or of the modules it uses declares, so the run cannot violate it; they declare BoundPositive"},
		{name: "an ASSUME of a module the check's module extends", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.bound.zero").Module = "MC_Counter.tla"
		}},
		{name: "an ASSUME inside a comment", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.bound.zero").Expect.GetViolation().Violates = "BoundSmall"
		}, files: map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n\\* ASSUME BoundSmall == TRUE\n====\n"},
			want: []place{inManifest("R7", "check[counter.bound.zero].expect.violation.violates")}},
	})
}

func TestAModelDirectoryBelowTheMountIsReportedRelativeToItself(t *testing.T) {
	findings := validateWith(t, os.DirFS("testdata"), "undeclared-configuration", &fakeParser{})

	require.Equal(t, []place{{Rule: "R3", File: "Counter_extra.cfg"}}, placesOf(findings))
}
