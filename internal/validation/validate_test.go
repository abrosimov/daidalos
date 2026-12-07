package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func fixture(t *testing.T, name string) []Finding {
	t.Helper()
	return validateWith(t, os.DirFS(filepath.Join("testdata", name)), ".", &fakeParser{})
}

func TestTheConformanceSampleWithTheFilesItNamesHasNoFinding(t *testing.T) {
	require.Empty(t, validateFS(t, conformanceModel(t, nil)))
}

func TestAValidManifestIsReturnedWithTheBytesItWasReadFrom(t *testing.T) {
	fsys := conformanceModel(t, nil)

	m, text, findings, err := ValidManifest(Input{Mount: mounted(fsys), Dir: mountedModelDir, Registry: imageRegistry(t), Parser: &fakeParser{}})

	require.NoError(t, err)
	require.Empty(t, findings)
	require.NotNil(t, m)
	require.Equal(t, fsys[ManifestFile].Data, text)
}

func TestAnAbsentManifestIsOneR1Finding(t *testing.T) {
	findings := validateFS(t, fstest.MapFS{"Counter.tla": &fstest.MapFile{Data: []byte("---- MODULE Counter ----\n====\n")}})

	require.Equal(t, []place{inManifest("R1", "")}, placesOf(findings))
}

func TestAnExpectedViolationWithoutAPropertyIsReportedAsR7(t *testing.T) {
	findings := fixture(t, "expected-violation-without-property")

	require.Equal(t, []place{inManifest("R7", "check[counter.mutex.no-lock].expect.violation.violates")}, placesOf(findings))
	require.Equal(t, "the check expects INVARIANT_VIOLATED and names no property; violates names the one property that must be violated, an INVARIANT of Counter_nolock.cfg", findings[0].Message)
}

func TestAnApalacheContrastListingTwoInvariantsIsRefusedNamingR7AndBoth(t *testing.T) {
	findings := fixture(t, "apalache-contrast-two-invariants")

	require.Equal(t, []place{inManifest("R7", "check[kernel.filled.contrast].apalache.inv")}, placesOf(findings))
	require.Contains(t, findings[0].Message, "lists the invariants Ranges and Filled")
}

func TestAConstructNamedOnlyByAContrastIsReportedAsEstablishedByNoHoldingCheck(t *testing.T) {
	findings := fixture(t, "construct-only-by-contrast")

	require.Equal(t, []place{inManifest("INV-00023", "constructs[mutual-exclusion]")}, placesOf(findings))
	require.Equal(t, "no check expecting a holding outcome establishes mutual-exclusion; only counter.mutex.no-lock, expecting a violation, names it", findings[0].Message)
}

func TestThreeFindingsInOneDirectoryAreReportedInOneRun(t *testing.T) {
	findings := fixture(t, "three-findings")

	require.Equal(t, []place{
		inManifest("INV-00024", "check[#3].id"),
		inManifest("R7", "check[counter.mutex.no-lock].expect.violation.violates"),
		inManifest("R10", "check[#3].deadlock_reason"),
	}, placesOf(findings))
}

// ariadne-kadmou[manifest-sample-refuses-a-misspelt-key|tests|kadmos://oikos/scenarios/2026/11/SC-00051-a-misspelt-key-in-a-manifest-of-the-readers-revision-is-refused-with-a-hint.md]
func TestAMisspeltKeyIsRefusedWithTheKeyAndItsLine(t *testing.T) {
	_, err := readSample(t, "refused-misspelt-expect.jsonc")
	require.ErrorContains(t, err, `unknown field "expected"`)

	text := replaceOnce(t, string(manifestText(t, conformanceManifest(t))), "  expect {\n", "  expected {\n")
	findings := validateFS(t, fstest.MapFS{ManifestFile: &fstest.MapFile{Data: []byte(text)}})

	require.Len(t, findings, 1)
	require.Equal(t, place{Rule: "R1", File: ManifestFile}, placesOf(findings)[0])
	require.Equal(t, "not a daidalos.model.v0.Manifest: unknown field: expected", findings[0].Message)
	require.Positive(t, findings[0].Line)
}

// ariadne-kadmou[validation-refuses-a-counterexample-policy|tests|kadmos://oikos/invariants/2026/11/INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared.md#Statement]
func TestAManifestDeclaringACounterexamplePolicyIsRefusedAsCarryingAnUndeclaredField(t *testing.T) {
	_, err := readSample(t, "refused-counterexamples-field.jsonc")
	require.ErrorContains(t, err, `unknown field "counterexamples"`)

	text := replaceOnce(t, string(manifestText(t, conformanceManifest(t))), "status: MODEL_STATUS_ACTIVE\n", "status: MODEL_STATUS_ACTIVE\ncounterexamples: DERIVED\n")
	findings := validateFS(t, fstest.MapFS{ManifestFile: &fstest.MapFile{Data: []byte(text)}})

	require.Equal(t, []place{{Rule: "R1", File: ManifestFile}}, placesOf(findings))
	require.Equal(t, "not a daidalos.model.v0.Manifest: unknown field: counterexamples", findings[0].Message)
}

func TestAValueOfTheWrongTypeIsRefusedWithItsLine(t *testing.T) {
	text := "# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\nschema: \"daidalos.model.v0\"\nstatus: \"ACTIVE\"\n"

	findings := validateFS(t, fstest.MapFS{ManifestFile: &fstest.MapFile{Data: []byte(text)}})

	require.Len(t, findings, 1)
	require.Equal(t, place{Rule: "R1", File: ManifestFile}, placesOf(findings)[0])
	require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: 5, Column: 9,
		Message: `not a daidalos.model.v0.Manifest: invalid value for enum type: "ACTIVE"`}, findings[0])
}

func TestTheManifestNamesItsSchemaAndIsLaidOutByTheFormatter(t *testing.T) {
	sample := string(manifestText(t, conformanceManifest(t)))
	header := "# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\n"
	tests := []struct {
		name string
		text string
		want []Finding
	}{
		{name: "no header", text: replaceOnce(t, sample, header, ""),
			want: []Finding{
				{Rule: "R1", File: ManifestFile, Line: 1, Message: `the header names proto-file ""; it names the schema, ` + "`# proto-file: proto/daidalos/model/v0/manifest.proto`"},
				{Rule: "R1", File: ManifestFile, Line: 1, Message: `the header names proto-message ""; it names ` + "`# proto-message: daidalos.model.v0.Manifest`"},
			}},
		{name: "another message", text: replaceOnce(t, sample, "daidalos.model.v0.Manifest", "daidalos.model.v1.Manifest"),
			want: []Finding{
				{Rule: "R1", File: ManifestFile, Line: 1, Message: `the header names proto-message "daidalos.model.v1.Manifest"; it names ` + "`# proto-message: daidalos.model.v0.Manifest`"},
			}},
		{name: "not laid out", text: replaceOnce(t, sample, "status: MODEL_STATUS_ACTIVE\n", "status:   MODEL_STATUS_ACTIVE\n"),
			want: []Finding{{Rule: "R1", File: ManifestFile, Line: 6,
				Message: "not laid out by txtpbfmt from this line on; format the manifest with txtpbfmt"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := conformanceModel(t, nil)
			fsys[ManifestFile] = &fstest.MapFile{Data: []byte(tt.text)}

			require.Equal(t, tt.want, validateFS(t, fsys))
		})
	}
}

func TestAnEnumNumberTheSchemaDoesNotDeclareIsRefused(t *testing.T) {
	findings := validateFS(t, conformanceWith(t, func(m *modelv0.Manifest) {
		checkOf(t, m, "counter.proof").Tool = modelv0.Tool(9)
	}, nil))

	require.Equal(t, []place{inManifest("R1", "checks[#26].tool")}, placesOf(findings))
	require.Equal(t, "9 is not a value of daidalos.model.v0.Tool", findings[0].Message)
}

func TestTheManifestsOwnRequiredFieldsAreReported(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "no schema", change: func(m *modelv0.Manifest) { m.Schema = "" },
			want: []place{inManifest("R1", "schema")}},
		{name: "another package", change: func(m *modelv0.Manifest) { m.Schema = "daidalos.model.v1" },
			want: []place{inManifest("R1", "schema")}},
		{name: "no revision", change: func(m *modelv0.Manifest) { m.Revision = 0 },
			want: []place{inManifest("R1", "revision")}},
		{name: "no status", change: func(m *modelv0.Manifest) { m.Status = modelv0.ModelStatus_MODEL_STATUS_UNSPECIFIED },
			want: []place{inManifest("R29", "status")}},
		{name: "no claim", change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.proof").Claim = "" },
			want: []place{inManifest("R1", "check[counter.proof].claim")}},
		{name: "a construct declared twice", change: func(m *modelv0.Manifest) {
			m.Constructs = append(m.Constructs, &modelv0.Construct{Name: "mutual-exclusion", Claim: "again"})
		}, want: []place{inManifest("R1", "constructs[mutual-exclusion].name")}},
	})
}

func TestEveryFileTheManifestNamesLiesInTheDirectoryAndExists(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "a configuration that does not exist, named by one check", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Config = "Counter_missing.cfg"
		}, remove: []string{"Counter_stuck.cfg"}, want: []place{inManifest("R3", "check[counter.stuck].config")}, message: "names the configuration Counter_missing.cfg, which does not exist"},
		{name: "a configuration outside the directory", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Config = "../Counter_stuck.cfg"
		}, remove: []string{"Counter_stuck.cfg"}, want: []place{inManifest("R3", "check[counter.stuck].config")}},
		{name: "a module under a reserved directory is not a module of the unit", files: map[string]string{".build/Extra.tla": "---- MODULE Extra ----\n====\n"}},
	})
}

func TestAConfigurationThatIsNotOneIsReportedOnceAtItsLine(t *testing.T) {
	fsys := conformanceWith(t, func(m *modelv0.Manifest) {
		checkOf(t, m, "counter.mutex.no-lock").Config = "Counter.cfg"
	}, map[string]string{"Counter.cfg": "SPECIFICATION Spec\nCHECK_DEADLOCK maybe\n"})
	delete(fsys, "Counter_nolock.cfg")

	findings := validateFS(t, fsys)

	require.Equal(t, []Finding{{Rule: "R3", File: "Counter.cfg", Line: 2,
		Message: `not a TLC configuration: CHECK_DEADLOCK takes TRUE or FALSE, not "maybe"`}}, findings)
}

// ariadne-kadmou[validation-refuses-a-check-without-one-expected-outcome|tests|kadmos://oikos/invariants/2026/10/INV-00003-every-check-declares-exactly-one-expected-outcome.md#Statement]
func TestEveryCheckDeclaresExactlyOneExpectedOutcome(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "no expect", change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.parse").Expect = nil },
			want: []place{inManifest("R6", "check[counter.parse].expect")}},
		{name: "an empty expect", change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.parse").Expect = &modelv0.ExpectedOutcome{} },
			want: []place{inManifest("R6", "check[counter.parse].expect")}},
		{name: "an unspecified holding class", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.parse").Expect = &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Holding{}}
		}, want: []place{inManifest("R6", "check[counter.parse].expect.holding")}},
		{name: "an unspecified violation class", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Expect.GetViolation().Class = modelv0.ViolationClass_VIOLATION_CLASS_UNSPECIFIED
		}, want: []place{inManifest("R6", "check[counter.stuck].expect.violation.class")}},
	})

	t.Run("a holding outcome and a violation at once", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		sample := string(fsys[ManifestFile].Data)
		twice := "  expect {\n    holding: HOLDING_CLASS_PARSES\n    violation {\n      class: VIOLATION_CLASS_DEADLOCK\n      kind: KIND_PROBE\n    }\n  }\n"
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte(replaceOnce(t, sample, "  expect {\n    holding: HOLDING_CLASS_PARSES\n  }\n", twice))}

		findings := validateFS(t, fsys)

		require.Len(t, findings, 1)
		require.Equal(t, place{Rule: "R1", File: ManifestFile}, placesOf(findings)[0])
		require.Equal(t, 21, findings[0].Line)
	})
}

func replaceOnce(t *testing.T, s, old, replacement string) string {
	t.Helper()
	require.Contains(t, s, old)
	return strings.Replace(s, old, replacement, 1)
}

func TestAViolationHasAKindAndAFindingNamesItsGapInNotes(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "no kind", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Expect.GetViolation().Kind = modelv0.Kind_KIND_UNSPECIFIED
		}, want: []place{inManifest("R8", "check[counter.stuck].expect.violation.kind")}},
		{name: "a finding without notes", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.termination.unfair").Notes = nil
		}, want: []place{inManifest("R8", "check[counter.termination.unfair].notes")}},
	})
}

// ariadne-kadmou[validation-requires-a-violated-property-the-run-checks|tests|kadmos://oikos/invariants/2026/10/INV-00004-an-expected-violation-names-a-property-its-run-checks.md#Statement]
func TestAnExpectedViolationNamesAPropertyItsRunChecks(t *testing.T) {
	violation := func(m *modelv0.Manifest, id string) *modelv0.Violation {
		return checkOf(t, m, id).Expect.GetViolation()
	}
	runRuleCases(t, []ruleCase{
		{name: "an invariant the configuration does not list", change: func(m *modelv0.Manifest) {
			violation(m, "counter.mutex.no-lock").Violates = "TypeOK"
		}, want: []place{inManifest("R7", "check[counter.mutex.no-lock].expect.violation.violates")},
			message: "names TypeOK, which Counter_nolock.cfg does not list under INVARIANT, so the run cannot violate it; it lists MutualExclusion"},
		{name: "a property listed only as an invariant", change: func(m *modelv0.Manifest) {
			violation(m, "counter.termination.unfair").Violates = "MutualExclusion"
		}, want: []place{inManifest("R7", "check[counter.termination.unfair].expect.violation.violates")}},
		{name: "an Apalache invariant not in inv", change: func(m *modelv0.Manifest) {
			violation(m, "counter.apalache.mutex.no-lock").Violates = "TypeOK"
		}, want: []place{inManifest("R7", "check[counter.apalache.mutex.no-lock].expect.violation.violates")}},
		{name: "a Quint invariant not in invariant", change: func(m *modelv0.Manifest) {
			violation(m, "counter.quint.mutex.no-lock").Violates = "TypeOK"
		}, want: []place{inManifest("R7", "check[counter.quint.mutex.no-lock].expect.violation.violates")},
			message: "names TypeOK, which quint.invariant does not list, so the run cannot violate it; it lists MutualExclusion"},
		{name: "a Quint test the module does not define", change: func(m *modelv0.Manifest) {
			violation(m, "counter.quint.both-read").Violates = "noSuchTest"
			checkOf(t, m, "counter.quint.both-read").Quint.Match = ""
		}, want: []place{inManifest("R7", "check[counter.quint.both-read].expect.violation.violates")}},
		{name: "a Quint test its match does not select", change: func(m *modelv0.Manifest) {
			violation(m, "counter.quint.both-read").Violates = "p1AloneTest"
		}, want: []place{inManifest("R7", "check[counter.quint.both-read].quint.match")}},
		{name: "an Apalache test naming another operator than its assertion", change: func(m *modelv0.Manifest) {
			violation(m, "counter.apalache.increment.twice").Violates = "CounterRaisedByOne"
		}, want: []place{inManifest("R7", "check[counter.apalache.increment.twice].expect.violation.violates")}},
		{name: "a named property missing", change: func(m *modelv0.Manifest) {
			violation(m, "counter.apalache.increment.twice").Violates = ""
		}, want: []place{inManifest("R7", "check[counter.apalache.increment.twice].expect.violation.violates")}},
		{name: "a deadlock naming a property", change: func(m *modelv0.Manifest) {
			violation(m, "counter.stuck").Violates = "MutualExclusion"
		}, want: []place{inManifest("R7", "check[counter.stuck].expect.violation.violates")}},
		{name: "a TLC assertion naming a property", change: func(m *modelv0.Manifest) {
			violation(m, "counter.assert.overflow").Violates = "Overflow"
		}, want: []place{inManifest("R7", "check[counter.assert.overflow].expect.violation.violates")}},
		{name: "an assumption with no name", change: func(m *modelv0.Manifest) {
			violation(m, "counter.bound.zero").Violates = ""
		}, want: []place{inManifest("R7", "check[counter.bound.zero].expect.violation.violates")}},
	})
}

// ariadne-kadmou[validation-requires-an-identifiable-violation|tests|kadmos://oikos/invariants/2026/10/INV-00005-an-expected-violation-is-identifiable-from-the-tools-report.md#Statement]
func TestAnExpectedViolationIsOneTheToolsReportCanIdentify(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "an Apalache invariant among two", change: func(m *modelv0.Manifest) {
			c := checkOf(t, m, "counter.apalache.mutex")
			c.Expect = &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Violation{Violation: &modelv0.Violation{
				Class: modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED, Violates: "MutualExclusion", Kind: modelv0.Kind_KIND_CONTRAST}}}
			c.Constructs = nil
		}, want: []place{inManifest("R7", "check[counter.apalache.mutex].apalache.inv")},
			message: "the check expects MutualExclusion violated and lists the invariants MutualExclusion and TypeOK; Apalache's report does not say which of them failed, so a check expecting a named violation lists only MutualExclusion"},
		{name: "a TLC invariant among two, which TLC names", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex.no-lock").Config = "Counter_two.cfg"
		}, files: map[string]string{"Counter_two.cfg": "SPECIFICATION Spec\nINVARIANTS TypeOK MutualExclusion\n"},
			remove: []string{"Counter_nolock.cfg"}},
	})
}

// ariadne-kadmou[validation-reports-unestablished-constructs|tests|kadmos://oikos/invariants/2026/10/INV-00023-every-declared-construct-is-established-by-a-holding-check.md#Statement]
func TestEveryDeclaredConstructIsEstablishedByAHoldingCheck(t *testing.T) {
	unname := func(m *modelv0.Manifest, ids ...string) {
		for _, id := range ids {
			checkOf(t, m, id).Constructs = nil
		}
	}
	runRuleCases(t, []ruleCase{
		{name: "named only by a contrast", change: func(m *modelv0.Manifest) {
			unname(m, "counter.mutex", "counter.apalache.mutex", "counter.quint.simulate", "counter.quint.mutex", "counter.proof")
			checkOf(t, m, "counter.mutex.no-lock").Constructs = []string{"mutual-exclusion"}
		}, want: []place{inManifest("INV-00023", "constructs[mutual-exclusion]")}},
		{name: "named by no check", change: func(m *modelv0.Manifest) {
			unname(m, "counter.mutex", "counter.apalache.mutex", "counter.quint.simulate", "counter.quint.mutex", "counter.proof")
		}, want: []place{inManifest("INV-00023", "constructs[mutual-exclusion]")},
			message: "no check expecting a holding outcome establishes mutual-exclusion; no check names it"},
		{name: "declared twice and named by no check", change: func(m *modelv0.Manifest) {
			unname(m, "counter.mutex", "counter.apalache.mutex", "counter.quint.simulate", "counter.quint.mutex", "counter.proof")
			m.Constructs = append(m.Constructs, &modelv0.Construct{Name: "mutual-exclusion", Claim: "again"})
		}, want: []place{inManifest("R1", "constructs[mutual-exclusion].name"), inManifest("INV-00023", "constructs[mutual-exclusion]")}},
		{name: "named by one holding check", change: func(m *modelv0.Manifest) {
			unname(m, "counter.apalache.mutex", "counter.quint.simulate", "counter.quint.mutex", "counter.proof")
		}},
		{name: "a check naming an undeclared construct", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex").Constructs = append(checkOf(t, m, "counter.mutex").Constructs, "mutex")
		}, want: []place{inManifest("INV-00026", "check[counter.mutex].constructs")},
			message: "names the construct mutex, which the manifest does not declare"},
	})
}

// ariadne-kadmou[validation-refuses-duplicate-check-ids|tests|kadmos://oikos/invariants/2026/10/INV-00024-check-ids-are-unique-and-stable.md#Statement]
func TestCheckIDsAreUniqueWithinAManifest(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "two checks with one id", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.typecheck").Id = "counter.parse"
		}, want: []place{inManifest("INV-00024", "check[#10].id")},
			message: "counter.parse is already the id of check #1; check ids are unique within the manifest"},
		{name: "an id that is not a dotted id", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.typecheck").Id = "../counter"
		}, want: []place{inManifest("INV-00024", "check[../counter].id")}},
		{name: "no id", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.typecheck").Id = ""
		}, want: []place{inManifest("R1", "check[#10].id")}},
	})
}

// ariadne-kadmou[validation-requires-a-reason-for-deadlock-off|tests|kadmos://oikos/invariants/2026/10/INV-00025-deadlock-checking-is-off-only-with-a-stated-reason.md#Statement]
func TestDeadlockCheckingIsOffOnlyWithAStatedReason(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "a TLC configuration off with no reason", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.done.reachable").DeadlockReason = ""
		}, want: []place{inManifest("R10", "check[counter.done.reachable].deadlock_reason")},
			message: "required: Counter_done.cfg sets CHECK_DEADLOCK FALSE"},
		{name: "a reason for a TLC configuration that leaves it on", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex").DeadlockReason = "The counter stops."
		}, want: []place{inManifest("R10", "check[counter.mutex].deadlock_reason")}},
		{name: "a TLC configuration that sets it on with a reason", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.done.reachable").Config = "Counter_on.cfg"
		}, files: map[string]string{"Counter_on.cfg": "SPECIFICATION Spec\nINVARIANT NotAllDone\nCHECK_DEADLOCK TRUE\n"},
			remove: []string{"Counter_done.cfg"}, want: []place{inManifest("R10", "check[counter.done.reachable].deadlock_reason")}},
		{name: "Apalache off with no reason", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.mutex.no-lock").DeadlockReason = ""
		}, want: []place{inManifest("R10", "check[counter.apalache.mutex.no-lock].deadlock_reason")}},
		{name: "a reason for Apalache with deadlock checked", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.mutex.no-lock").Apalache.Deadlock = nil
		}, want: []place{inManifest("R10", "check[counter.apalache.mutex.no-lock].deadlock_reason")}},
		{name: "a deadlock expected with checking off", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Config = "Counter_done.cfg"
		}, remove: []string{"Counter_stuck.cfg"}, want: []place{inManifest("R10", "check[counter.stuck].expect.violation.class")}},
		{name: "a reason on a tool without deadlock checking", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.parse").DeadlockReason = "SANY never deadlocks."
		}, want: []place{inManifest("R10", "check[counter.parse].deadlock_reason")}},
	})
}

// ariadne-kadmou[validation-refuses-ill-formed-checks|tests|kadmos://oikos/invariants/2026/10/INV-00026-a-check-is-well-formed-for-its-tool-and-mode.md#Statement]
func TestACheckIsWellFormedForItsToolAndMode(t *testing.T) {
	u32 := func(n uint32) *uint32 { return &n }
	runRuleCases(t, []ruleCase{
		{name: "a mode its tool does not offer", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.parse").Mode = modelv0.Mode_MODE_CHECK
		}, want: []place{inManifest("INV-00026", "check[counter.parse].mode")}, message: "TOOL_SANY offers no MODE_CHECK; it offers MODE_PARSE"},
		{name: "TLC coverage", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.stuck").Mode = modelv0.Mode_MODE_COVERAGE
		}, want: []place{inManifest("INV-00026", "check[counter.stuck].mode")}, message: "OQ-005"},
		{name: "an outcome its tool and mode cannot report", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.parse").Expect = &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Holding{Holding: modelv0.HoldingClass_HOLDING_CLASS_HOLDS}}
		}, want: []place{inManifest("INV-00026", "check[counter.parse].expect.holding")}},
		{name: "an Apalache assumption violation", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.mutex.no-lock").Expect.GetViolation().Class = modelv0.ViolationClass_VIOLATION_CLASS_ASSUMPTION_VIOLATED
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.mutex.no-lock].expect.violation.class")}},
		{name: "a configuration on Apalache", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.typecheck").Config = "Counter.cfg"
		}, want: []place{inManifest("INV-00026", "check[counter.typecheck].config")}},
		{name: "TLC without a configuration", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.assert.overflow").Config = ""
		}, remove: []string{"Counter_overflow.cfg"}, want: []place{inManifest("INV-00026", "check[counter.assert.overflow].config")}},
		{name: "a TLC simulation without settings", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.done.reachable").Simulate = nil
		}, want: []place{inManifest("INV-00026", "check[counter.done.reachable].simulate")}},
		{name: "a TLC simulation without traces or seed", change: func(m *modelv0.Manifest) {
			s := checkOf(t, m, "counter.done.reachable").Simulate
			s.Traces, s.Seed = nil, nil
		}, want: []place{inManifest("INV-00026", "check[counter.done.reachable].simulate.traces"), inManifest("INV-00026", "check[counter.done.reachable].simulate.seed")}},
		{name: "a state graph from a simulation", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.done.reachable").DumpDot = true
		}, want: []place{inManifest("INV-00026", "check[counter.done.reachable].dump_dot")}},
		{name: "a simulation's run count on an Apalache check", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.mutex").Apalache.MaxRun = u32(3)
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.mutex].apalache.max_run")}},
		{name: "invariants on an Apalache test", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.increment").Apalache.Inv = []string{"TypeOK"}
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.increment].apalache.inv")}},
		{name: "an Apalache test without its action", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.increment").Apalache.Action = ""
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.increment].apalache.action")}},
		{name: "several workers for a contrast", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex.no-lock").Workers = u32(4)
		}, want: []place{inManifest("INV-00026", "check[counter.mutex.no-lock].workers")}},
		{name: "several workers for a simulation", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.done.reachable").Workers = u32(2)
		}, want: []place{inManifest("INV-00026", "check[counter.done.reachable].workers")}},
		{name: "workers on Apalache", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.mutex").Workers = u32(1)
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.mutex].workers")}},
		{name: "a heap for TLAPS", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.proof").Heap = "4g"
		}, want: []place{inManifest("INV-00026", "check[counter.proof].heap")}},
		{name: "a heap that is not a size", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex").Heap = "-Xmx4g"
		}, want: []place{inManifest("INV-00026", "check[counter.mutex].heap")}},
		{name: "a timeout of zero", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.proof").Timeout = u32(0)
		}, want: []place{inManifest("INV-00026", "check[counter.proof].timeout")}},
		{name: "a projection on a contrast", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.mutex.no-lock").Project = checkOf(t, m, "counter.done.reachable").Project
		}, want: []place{inManifest("INV-00026", "check[counter.mutex.no-lock].project")}},
		{name: "a projection on an Apalache test", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.apalache.increment.twice").Project = &modelv0.Projection{EventVar: "e", ObservationVar: "o"}
		}, want: []place{inManifest("INV-00026", "check[counter.apalache.increment.twice].project")}},
		{name: "a projection reading one variable twice and hiding it", change: func(m *modelv0.Manifest) {
			p := checkOf(t, m, "counter.done.reachable").Project
			p.ObservationVar = p.EventVar
			p.Hide = append(p.Hide, p.EventVar)
		}, want: []place{inManifest("INV-00026", "check[counter.done.reachable].project.observation_var"), inManifest("INV-00026", "check[counter.done.reachable].project.hide")}},
		{name: "a module the manifest does not declare", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.proof").Module = "Other.tla"
		}, want: []place{inManifest("INV-00026", "check[counter.proof].module")}},
	})
}

// ariadne-kadmou[validation-refuses-symmetry-with-liveness|tests|kadmos://oikos/invariants/2026/10/INV-00027-symmetry-is-not-combined-with-a-liveness-property.md#Statement]
func TestSymmetryIsNotCombinedWithALivenessProperty(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "symmetry and a property", files: map[string]string{
			"Counter_unfair.cfg": "SPECIFICATION UnfairSpec\nSYMMETRY Perms\nPROPERTY Termination\n"},
			want:    []place{{Rule: "R12", File: "Counter_unfair.cfg", Field: "SYMMETRY"}},
			message: "the configuration declares the symmetry set Perms and the properties Termination"},
		{name: "symmetry with invariants only", files: map[string]string{
			"Counter.cfg": "SPECIFICATION Spec\nSYMMETRY Perms\nINVARIANT MutualExclusion\n"}},
	})
}

// ariadne-kadmou[validation-matches-the-pluscal-flag|tests|kadmos://oikos/invariants/2026/10/INV-00028-the-pluscal-flag-matches-the-module-and-is-checked.md#Statement]
func TestThePlusCalFlagMatchesTheModuleAndEveryPlusCalModuleIsChecked(t *testing.T) {
	runRuleCases(t, []ruleCase{
		{name: "an algorithm in a module no translation check names", files: map[string]string{
			"MC_Counter.tla": "---- MODULE MC_Counter ----\n(* --fair algorithm MC { skip } *)\n====\n"},
			want: []place{{Rule: "R15", File: "MC_Counter.tla"}}},
		{name: "a translation check of a module with no algorithm", files: map[string]string{
			"Counter.tla": "---- MODULE Counter ----\nEXTENDS Naturals\nCONSTANT Increments\nASSUME BoundPositive == Increments > 0\n====\n"},
			want: []place{inManifest("R15", "check[counter.translation].module")}},
		{name: "a PlusCal module with no translation check", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.translation").Tool = modelv0.Tool_TOOL_SANY
			checkOf(t, m, "counter.translation").Mode = modelv0.Mode_MODE_PARSE
			checkOf(t, m, "counter.translation").Expect = &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Holding{Holding: modelv0.HoldingClass_HOLDING_CLASS_PARSES}}
		}, want: []place{{Rule: "R15", File: "Counter.tla"}}},
		{name: "a translation check of a module that holds no algorithm", change: func(m *modelv0.Manifest) {
			m.Checks = append(m.Checks, &modelv0.Check{Id: "counter.mc.translation", Tool: modelv0.Tool_TOOL_PLUSCAL,
				Mode: modelv0.Mode_MODE_TRANSLATION_CURRENT, Module: "MC_Counter.tla", Claim: "Current.",
				Expect: &modelv0.ExpectedOutcome{Outcome: &modelv0.ExpectedOutcome_Holding{Holding: modelv0.HoldingClass_HOLDING_CLASS_CURRENT}}})
		}, want: []place{inManifest("R15", "check[counter.mc.translation].module")}},
	})
}
