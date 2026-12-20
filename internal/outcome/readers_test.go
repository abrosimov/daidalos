package outcome

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

func exited(code uint32) Run {
	return Run{WorkingDirectory: "/work", Exit: &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Code{Code: code}}}
}

func capturedFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", filepath.FromSlash(path)))
	require.NoError(t, err)
	return data
}

const tlapmOmittedUnderNoStrict = `Omitted proof at File "./Omitted.tla", line 6, characters 3-9
File "./Omitted.tla", line 1, character 1 to line 8, character 4:
[ERROR]: Proof incomplete in module "Omitted": 0 missing, 1 omitted proof step(s).
File "./Omitted.tla", line 1, character 1 to line 8, character 4:
[INFO]: All 0 obligation proved.
`

// ariadne-kadmou[tlapm-reader-proves-only-a-complete-proof|tests|kadmos://oikos/invariants/2026/10/INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation.md#Statement]
func TestAProofIsProvedOnlyWithEveryObligationOfAtLeastOneProvedAndNoError(t *testing.T) {
	cases := []struct {
		name   string
		stderr string
		code   uint32
		want   evidencev0.OutcomeClass
	}{
		{"every obligation proved", "[INFO]: All 35 obligations proved.\n", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_PROVED},
		{"an omitted step with exit 0", tlapmOmittedUnderNoStrict, 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD},
		{"no obligation with exit 0", "[INFO]: All 0 obligation proved.\n", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD},
		{"a failed obligation beside the summary with exit 0", "[ERROR]: 1/2 obligations failed.\n[INFO]: All 2 obligations proved.\n", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD},
		{"an omitted step under --strict", tlapmOmittedUnderNoStrict, 11, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR},
		{"no summary at all with exit 0", "", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o, err := ReadTLAPM(nil, []byte(c.stderr), exited(c.code))

			require.NoError(t, err)
			require.Equal(t, c.want, o.GetOutcomeClass())
		})
	}
}

func TestAnUnprovedObligationNamesItsLocation(t *testing.T) {
	o, err := ReadTLAPM(nil, capturedFile(t, "tlapm-obligation-failed/captured/plain/stderr.txt"), exited(10))

	require.NoError(t, err)
	require.Equal(t, "File \"./Fails.tla\", line 9, characters 3-9:\nCould not prove or check:\n1 + 1 = 3", o.GetMessage())
}

func TestADeadlineMakesATimeoutWhateverTheToolExitedWith(t *testing.T) {
	run := exited(0)
	run.DeadlineReached = true
	proved := []byte("[INFO]: All 35 obligations proved.\n")

	o, err := ReadTLAPM(nil, proved, run)

	require.NoError(t, err)
	require.True(t, o.GetTimedOut())
	require.Nil(t, o.GetExit())
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNSPECIFIED, o.GetOutcomeClass())
}

func TestARunWithNeitherAnExitNorADeadlineIsRefused(t *testing.T) {
	_, err := ReadTLAPM(nil, nil, Run{})

	require.ErrorIs(t, err, errNoExit)
}

const pcalCompletedReport = "pcal.trans Version 1.12 of 01 July 2024\nParsing completed.\nTranslation completed.\nNew file Counter.tla written.\n"

// ariadne-kadmou[pluscal-reader-compares-byte-for-byte|tests|kadmos://oikos/invariants/2026/10/INV-00019-a-committed-pluscal-translation-regenerates-unchanged.md#Statement]
func TestATranslationIsCurrentOnlyWhenTheRetranslatedModuleIsByteForByteTheCommittedOne(t *testing.T) {
	committed := capturedFile(t, "pcal-stale/Counter.tla")
	cases := []struct {
		name         string
		retranslated []byte
		want         evidencev0.OutcomeClass
	}{
		{"unchanged", committed, evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT},
		{"retranslated by the pinned translator", capturedFile(t, "pcal-stale/captured/plain/files/Counter.tla"), evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR},
		{"one trailing space added", append(append([]byte(nil), committed...), ' '), evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o, err := ReadPlusCal([]byte(pcalCompletedReport), nil, committed, c.retranslated, exited(0))

			require.NoError(t, err)
			require.Equal(t, c.want, o.GetOutcomeClass())
		})
	}
}

func TestAStaleTranslationSaysSo(t *testing.T) {
	o, err := ReadPlusCal([]byte(pcalCompletedReport), nil, []byte("a"), []byte("b"), exited(0))

	require.NoError(t, err)
	require.Equal(t, pcalStale, o.GetMessage())
}

func TestATranslatorErrorKeepsTheTranslatorsMessage(t *testing.T) {
	stdout := capturedFile(t, "pcal-translation-error/captured/plain/stdout.txt")

	o, err := ReadPlusCal(stdout, nil, []byte("m"), []byte("m"), exited(255))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Equal(t, "Unrecoverable error:\n-- Empty right-hand side of assignment at\nline 8, column 7.", o.GetMessage())
}

func TestATranslationWithoutTheCompletionLineIsUnread(t *testing.T) {
	o, err := ReadPlusCal([]byte("pcal.trans Version 1.12 of 01 July 2024\n"), nil, []byte("m"), []byte("m"), exited(0))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, o.GetOutcomeClass())
}

func TestASemanticErrorIsAnErrorEvenWhenSANYExitsZero(t *testing.T) {
	stdout := capturedFile(t, "sany-semantic-error/captured/raw-no-error-codes/stdout.txt")

	o, err := ReadSANY(stdout, nil, exited(0))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Equal(t, "Semantic errors:\n*** Errors: 1\nline 8, col 14 to line 8, col 14 of module Undefined\nUnknown operator: `y'.", o.GetMessage())
}

func TestASyntaxErrorKeepsSANYsReportFromTheMarker(t *testing.T) {
	stdout := capturedFile(t, "sany-syntax-error/captured/plain/stdout.txt")

	o, err := ReadSANY(stdout, nil, exited(255))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Contains(t, o.GetMessage(), "***Parse Error***\nEncountered \")\" at line 10, column 12")
}

func TestAParsedModuleParsesOnlyWithExitZeroAndSANYsBanner(t *testing.T) {
	stdout := capturedFile(t, "sany-parses/captured/plain/stdout.txt")

	parses, err := ReadSANY(stdout, nil, exited(0))
	require.NoError(t, err)
	silent, err := ReadSANY(nil, nil, exited(0))
	require.NoError(t, err)

	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_PARSES, parses.GetOutcomeClass())
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, silent.GetOutcomeClass())
}

func TestAnInvariantMessageWithThePropertyExitCodeIsUnread(t *testing.T) {
	stdout := capturedFile(t, "tlc-invariant-violated/captured/tool/stdout.txt")

	o, trace, err := ReadTLC(stdout, nil, exited(13))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, o.GetOutcomeClass())
	require.Equal(t, []string{"MutualExclusion"}, o.GetNamed())
	require.Equal(t, "Invariant MutualExclusion is violated.", o.GetMessage())
	require.NotNil(t, trace)
}

func TestAnErrorMessageWithExitZeroIsUnread(t *testing.T) {
	stdout := capturedFile(t, "tlc-config-error/captured/undefined-invariant-tool/stdout.txt")

	o, _, err := ReadTLC(stdout, nil, exited(0))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, o.GetOutcomeClass())
}

func TestAReportWithNoErrorAndNoEndIsUnread(t *testing.T) {
	o, trace, err := ReadTLC([]byte("@!@!@STARTMSG 2262:0 @!@!@\nTLC2 Version\n@!@!@ENDMSG 2262 @!@!@\n"), nil, exited(0))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, o.GetOutcomeClass())
	require.Nil(t, trace)
}

func TestAMessageClosedUnderAnotherCodeIsRefused(t *testing.T) {
	_, _, err := ReadTLC([]byte("@!@!@STARTMSG 2110:1 @!@!@\nInvariant X is violated.\n@!@!@ENDMSG 2111 @!@!@\n"), nil, exited(12))

	require.Error(t, err)
}

func TestAProcessEndedBySignalIsAnError(t *testing.T) {
	run := Run{Exit: &evidencev0.ExitStatus{Status: &evidencev0.ExitStatus_Signal{Signal: 9}}}

	o, trace, err := ReadTLC(nil, nil, run)

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Equal(t, uint32(9), o.GetExit().GetSignal())
	require.Nil(t, trace)
}

func TestAnApalacheViolationWithExitZeroIsUnread(t *testing.T) {
	stdout := capturedFile(t, "apalache-invariant-violated/captured/plain/stdout.txt")
	run := exited(0)
	run.Arguments = []string{"apalache", "check", "--inv=MutualExclusion", "ApaCounterMin.tla"}

	o, err := ReadApalache(stdout, run)

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, o.GetOutcomeClass())
}

func TestTwoTemporalPropertiesLeaveTheTemporalViolationUnnamed(t *testing.T) {
	stdout := capturedFile(t, "apalache-property-violated/captured/temporal/stdout.txt")
	run := exited(12)
	run.Arguments = []string{"apalache", "check", "--temporal", "NeverThree,Eventually", "ApaSteps.tla"}

	o, err := ReadApalache(stdout, run)

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, o.GetOutcomeClass())
	require.Empty(t, o.GetNamed())
}

func TestAnApalacheAssertionIsNamedFromARawRunsArguments(t *testing.T) {
	stdout := capturedFile(t, "apalache-test-assertion-violated/captured/plain/stdout.txt")
	run := exited(12)
	run.Entrypoint = "/opt/daidalos/apalache/home/bin/apalache-mc"
	run.Arguments = []string{"test", "--cinit=CInit", "ApaCounterTest.tla", "TestBefore", "TestAction", "TestAssertionByTwo"}

	o, err := ReadApalache(stdout, run)

	require.NoError(t, err)
	require.Equal(t, []string{"TestAssertionByTwo"}, o.GetNamed())
}

func quintRun(code uint32, args ...string) Run {
	r := exited(code)
	r.Arguments = append([]string{"quint"}, args...)
	return r
}

// Quint exits 1 on a violation and on an error alike, so the class is read
// from what it prints and the exit status only confirms it (D-078).
func TestQuintsOutcomeIsReadFromWhatItPrintsAndConfirmedByItsExitStatus(t *testing.T) {
	cases := []struct {
		name           string
		stdout, stderr string
		code           uint32
		want           evidencev0.OutcomeClass
		named          []string
	}{
		{"holds", "[ok] No violation found (10ms).\n", "", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS, nil},
		{"holds with exit 1", "[ok] No violation found (10ms).\n", "", 1, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, nil},
		{"a violation naming two invariants", "[violation] Found an issue (1ms).\n  ❌ B\n  ❌ A\n", "error: Invariant violated\n", 1,
			evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, []string{"A", "B"}},
		{"a violation with exit 0", "[violation] Found an issue (1ms).\n  ❌ A\n", "", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, nil},
		{"a deadlock", "[violation] Found an issue (1ms).\n", "error: reached a deadlock\n", 1, evidencev0.OutcomeClass_OUTCOME_CLASS_DEADLOCK, nil},
		{"an error with no verdict", "", "error: [QNT404] Name 'Inv' not found\n", 1, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, nil},
		{"nothing printed with exit 0", "", "", 0, evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o, err := ReadQuint([]byte(c.stdout), []byte(c.stderr), nil, quintRun(c.code, "verify", "m.qnt"))

			require.NoError(t, err)
			require.Equal(t, c.want, o.GetOutcomeClass())
			require.Equal(t, c.named, o.GetNamed())
		})
	}
}

func TestAQuintTestThatMatchesNoTestIsAnError(t *testing.T) {
	o, err := ReadQuint(nil, []byte("error: no tests matched --match 'nope'\n"), nil, quintRun(1, "test", "m.qnt", "--match=nope"))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Contains(t, o.GetMessage(), "no tests matched")
}

func TestAStaleGeneratedModuleIsAnErrorThatSaysSo(t *testing.T) {
	stdout := capturedFile(t, "quint-translation-current/captured/plain/stdout.txt")
	committed := bytes.Replace(stdout, []byte("counterLock_counter_Increments == 2\n"), []byte("counterLock_counter_Increments == 3\n"), 1)
	require.NotEqual(t, stdout, committed)

	o, err := ReadQuint(stdout, nil, committed, quintRun(0, "compile", "counter.qnt"))

	require.NoError(t, err)
	require.Equal(t, evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR, o.GetOutcomeClass())
	require.Equal(t, quintStale, o.GetMessage())
}
