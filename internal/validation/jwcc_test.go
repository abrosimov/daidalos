package validation

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// manifestObject is a manifest object of the revision, one member to a line.
func manifestObject(revision int, members ...string) string {
	lines := []string{"\t\"schema\": \"daidalos.model.v0\",", fmt.Sprintf("\t\"revision\": %d,", revision)}
	for _, m := range members {
		lines = append(lines, "\t"+m+",")
	}
	return "{\n" + strings.Join(lines, "\n") + "\n}\n"
}

// inCheck is a member of the first check of a manifest of the revision.
func inCheck(revision int, member string) string {
	return manifestObject(revision, "\"checks\": [\n\t\t{\n\t\t\t\"id\": \"counter.parse\",\n\t\t\t"+member+"\n\t\t}\n\t]")
}

// readFindings is the findings validating a unit that holds the text as its
// manifest and nothing else reports; the reader stops at its own findings
// before it reads anything else.
func readFindings(t *testing.T, text string) []Finding {
	t.Helper()
	return validateFS(t, manifestOnly(text))
}

func tools() []string {
	var names []string
	for n := int32(1); modelv0.Tool_name[n] != ""; n++ {
		names = append(names, modelv0.Tool_name[n])
	}
	return names
}

func TestCommentsTrailingCommasAndTheFormattersLayoutAreNoFinding(t *testing.T) {
	sample := string(readFile(t, schemaSample(t, "conformance.jsonc")))
	text := laidOut(t, replaceOnce(t, sample, "\"checks\": [\n", "\"checks\": [\n\t\t// Every module parses.\n"))
	require.True(t, strings.HasPrefix(text, "// Conformance example"), "a comment at the top")
	require.Regexp(t, `// Every module parses\.\n\t+\{`, text, "a comment directly above a check")
	require.Contains(t, text, ",\n\t],", "a trailing comma")
	fsys := conformanceModel(t, nil)
	fsys[ManifestFile] = &fstest.MapFile{Data: []byte(text)}

	v := validateUnitFS(t, fsys)

	require.Empty(t, v.Findings)
	require.Equal(t, Reading{File: ManifestFile, ManifestRevision: 1, ReaderRevision: 1}, v.Reading)
	require.Equal(t, text, string(v.Text))
	require.True(t, proto.Equal(conformanceManifest(t), v.Manifest))
}

func TestAnyManifestTheReaderAcceptsLaidOutByTheFormatterHasNoLayoutFinding(t *testing.T) {
	sample := string(readFile(t, schemaSample(t, "conformance.jsonc")))
	header := `"schema": "daidalos.model.v0", "revision": 1, "status": "MODEL_STATUS_ACTIVE"`
	inputs := map[string]string{
		"the conformance sample as committed":  sample,
		"one compact line":                     "{" + header + "}",
		"no final newline":                     "{\n" + header + "\n}",
		"comments in every place":              "// a\n/* b */ {\n\t/* c */ \"schema\" /* d */ : /* e */ \"daidalos.model.v0\" /* f */ , // g\n\t\"revision\": 1, \"status\": \"MODEL_STATUS_ACTIVE\" // h\n} // i\n",
		"carriage returns":                     "{\r\n\"schema\": \"daidalos.model.v0\",\r\n\"revision\": 1,\r\n\"status\": \"MODEL_STATUS_ACTIVE\"\r\n}\r\n",
		"trailing commas":                      "{\n\"schema\": \"daidalos.model.v0\",\n\"revision\": 1,\n\"status\": \"MODEL_STATUS_ACTIVE\",\n\"notes\": [\n\"a\",\n],\n}\n",
		"a newer revision with an unknown key": `{"schema": "daidalos.model.v0", "revision": 2, "future": {"a": [1, 2]}}`,
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			m, _, findings := readJWCC([]byte(input))
			require.NotNil(t, m, "%v", findings)

			formatted := laidOut(t, input)

			read, err := readManifest(manifestOnly(formatted))
			require.NoError(t, err)
			require.Empty(t, read.Findings)
			require.NotNil(t, read.Manifest)
		})
	}
}

func TestAManifestReIndentedByHandIsOneFindingAtTheFirstDifferingLine(t *testing.T) {
	base := conformanceText(t)
	require.True(t, strings.HasPrefix(base, "{\n\t\"schema\":"))
	reindent := func(text, member string) string {
		return replaceOnce(t, text, "\t"+member, "    "+member)
	}
	status, dependsOn := `"status":`, `"dependsOn":`
	tests := []struct {
		name string
		text string
		line int
	}{
		{name: "one line indented with spaces", text: reindent(base, status), line: lineOf(t, base, "\t"+status)},
		{name: "two lines, of which the first counts", text: reindent(reindent(base, dependsOn), status), line: lineOf(t, base, "\t"+status)},
		{name: "every line indented with spaces", text: strings.ReplaceAll(base, "\t", "    "), line: 2},
		{name: "a space at the end of the first line", text: strings.Replace(base, "{\n", "{ \n", 1), line: 1},
		{name: "the manifest on one line", text: "{" + strings.ReplaceAll(strings.TrimPrefix(base, "{"), "\n", " "), line: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := conformanceModel(t, nil)
			fsys[ManifestFile] = &fstest.MapFile{Data: []byte(tt.text)}

			findings := validateFS(t, fsys)

			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: tt.line, Message: findings[0].Message}, findings[0])
			require.Contains(t, findings[0].Message, "not laid out by hujson's formatter from this line on")
		})
	}

	t.Run("no final newline", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte(strings.TrimSuffix(base, "\n"))}

		findings := validateFS(t, fsys)

		require.Len(t, findings, 1, "%v", findings)
		require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: strings.Count(base, "\n"), Message: findings[0].Message}, findings[0])
		require.Contains(t, findings[0].Message, "the file does not end with a newline")
	})
}

func lineOf(t *testing.T, text, needle string) int {
	t.Helper()
	line, _ := where(t, text, needle)
	return line
}

func TestAJWCCSyntaxErrorIsOneFindingWithHujsonsLineAndColumn(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		line    int
		column  int
		message string
	}{
		{name: "a missing comma", text: "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 1\n\t\"status\": 3\n}\n", line: 4, column: 2,
			message: `not JWCC: invalid character '"' after object value (expecting ',' or '}')`},
		{name: "a value missing", text: "{\"schema\": }", line: 1, column: 12, message: `not JWCC: invalid character '}' at start of value`},
		{name: "an unterminated string", text: "{\n\t\"schema\": \"daidalos.model.v0\n}\n", line: 4, column: 1, message: "not JWCC: parsing string: unexpected EOF"},
		{name: "an object left open", text: "{\"schema\": \"daidalos.model.v0\",", line: 1, column: 32, message: "not JWCC: parsing value: unexpected EOF"},
		{name: "an empty file", text: "", line: 1, column: 1, message: "not JWCC: parsing value: unexpected EOF"},
		{name: "a comment and nothing else", text: "// c\n", line: 2, column: 1, message: "not JWCC: parsing value: unexpected EOF"},
		{name: "a byte order mark", text: "\ufeff{}", line: 1, column: 1, message: `not JWCC: invalid character '\ufeff' at start of value`},
		{name: "after a character of several bytes on the same line", text: "{\"a\": \"é\" x}", line: 1, column: 11,
			message: `not JWCC: invalid character 'x' after object value (expecting ',' or '}')`},
		{name: "after several characters of several bytes on a later line", text: "{\n\t\"é\": \"üñ\"\n\t\"ß\": 1}", line: 3, column: 2,
			message: `not JWCC: invalid character '"' after object value (expecting ',' or '}')`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := readFindings(t, tt.text)

			require.Equal(t, []Finding{{Rule: "R1", File: ManifestFile, Line: tt.line, Column: tt.column, Message: tt.message}}, findings)
		})
	}
}

func TestAManifestThatIsNotOneObjectIsOneFindingAtTheValue(t *testing.T) {
	tests := map[string]string{
		"an array":  "[]",
		"a string":  `"daidalos.model.v0"`,
		"a number":  "1",
		"null":      "null",
		"a boolean": "true",
	}
	for name, value := range tests {
		for _, lead := range []string{"", "// the manifest\n\t"} {
			t.Run(name+fmt.Sprintf(" after %q", lead), func(t *testing.T) {
				text := lead + value + "\n"

				findings := readFindings(t, text)

				line, column := where(t, text, value)
				require.Equal(t, []Finding{{Rule: "R1", File: ManifestFile, Line: line, Column: column, Message: "the manifest is one JSON object, {…}"}}, findings)
			})
		}
	}
}

func TestAManifestOfAnotherSchemaIsOneFindingAboutTheSchemaAndNothingElseIsRead(t *testing.T) {
	const rest = "\t\"revision\": 1,\n\t\"status\": 7777,\n\t\"unknown\": 1,\n\t\"checks\": [{\"tool\": 3}]\n"
	tests := []struct {
		name    string
		schema  string
		message string
	}{
		{name: "another major version", schema: `"schema": "daidalos.model.v1"`, message: "another major version of daidalos.model; this reader reads daidalos.model.v0 only"},
		{name: "a later major version", schema: `"schema": "daidalos.model.v10"`, message: "another major version of daidalos.model"},
		{name: "another package", schema: `"schema": "other.pkg"`, message: "is not a package this reader knows; it reads daidalos.model.v0"},
		{name: "the package with a space after it", schema: `"schema": "daidalos.model.v0 "`, message: "is not a package this reader knows"},
		{name: "the name of the manifest message", schema: `"schema": "daidalos.model.v0.Manifest"`, message: "is not a package this reader knows"},
		{name: "a major version with a suffix", schema: `"schema": "daidalos.model.v1beta"`, message: "is not a package this reader knows"},
		{name: "the package in capitals", schema: `"schema": "DAIDALOS.MODEL.V0"`, message: "is not a package this reader knows"},
		{name: "an empty string", schema: `"schema": ""`, message: "is not a package this reader knows"},
		{name: "a number", schema: `"schema": 3`, message: "the package is a string"},
		{name: "null", schema: `"schema": null`, message: "the package is a string"},
		{name: "a boolean", schema: `"schema": true`, message: "the package is a string"},
		{name: "an array holding the package", schema: `"schema": ["daidalos.model.v0"]`, message: "the package is a string"},
		{name: "an object", schema: `"schema": {}`, message: "the package is a string"},
		{name: "absent", message: "required: the package the manifest is written in"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := "{\n" + rest + "}\n"
			if tt.schema != "" {
				text = "{\n\t" + tt.schema + ",\n" + rest + "}\n"
			}

			findings := readFindings(t, text)

			require.Len(t, findings, 1, "%v", findings)
			want := Finding{Rule: "R1", File: ManifestFile, Field: "schema", Message: findings[0].Message}
			if tt.schema != "" {
				want.Line, want.Column = whereGroup(t, text, `"schema": (.*),\n`)
			}
			require.Equal(t, want, findings[0])
			require.Contains(t, findings[0].Message, tt.message)
		})
	}
}

func TestARevisionThatIsNotAPositiveWholeNumberIsOneFindingAndNothingElseIsRead(t *testing.T) {
	const rest = "\t\"status\": 7777,\n\t\"unknown\": 1,\n\t\"checks\": [{\"tool\": 3}]\n"
	tests := []struct {
		name     string
		revision string
		shown    string
	}{
		{name: "zero", revision: "0", shown: "0"},
		{name: "a fraction", revision: "1.5", shown: "1.5"},
		{name: "a whole number written with a fraction", revision: "1.0", shown: "1.0"},
		{name: "a whole number written with an exponent", revision: "1e2", shown: "1e2"},
		{name: "a negative number", revision: "-1", shown: "-1"},
		{name: "a string holding a number", revision: `"1"`, shown: `"1"`},
		{name: "one more than a 32-bit revision", revision: "4294967296", shown: "4294967296"},
		{name: "far more than a 32-bit revision", revision: "99999999999999999999", shown: "99999999999999999999"},
		{name: "null", revision: "null", shown: "null"},
		{name: "a boolean", revision: "true", shown: "true"},
		{name: "one written with an exponent of zero", revision: "1e0", shown: "1e0"},
		{name: "an array", revision: "[1]", shown: "an array"},
		{name: "an object", revision: "{}", shown: "an object"},
		{name: "an object holding a revision", revision: `{"revision": 1}`, shown: "an object"},
		{name: "absent"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := "{\n\t\"schema\": \"daidalos.model.v0\",\n" + rest + "}\n"
			if tt.revision != "" {
				text = "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": " + tt.revision + ",\n" + rest + "}\n"
			}

			findings := readFindings(t, text)

			require.Len(t, findings, 1, "%v", findings)
			want := Finding{Rule: "R1", File: ManifestFile, Field: "revision", Message: findings[0].Message}
			if tt.revision == "" {
				require.Contains(t, findings[0].Message, "required: the revision of daidalos.model.v0 the manifest was written for, a positive whole number")
			} else {
				want.Line, want.Column = whereGroup(t, text, `"revision": (.*),\n`)
				require.Contains(t, findings[0].Message, tt.shown+" is not a revision of daidalos.model.v0; a revision is a positive whole number, such as 1")
			}
			require.Equal(t, want, findings[0])
		})
	}
}

func TestAnUnacceptableSchemaIsReportedBeforeAnUnacceptableRevision(t *testing.T) {
	findings := readFindings(t, "{\n\t\"schema\": \"other.pkg\",\n\t\"revision\": 0\n}\n")

	require.Len(t, findings, 1, "%v", findings)
	require.Equal(t, "schema", findings[0].Field)
}

func TestARevisionAtTheEdgesOfAWholeNumberOf32BitsIsRead(t *testing.T) {
	for _, tt := range []struct {
		revision string
		want     uint32
	}{{"1", 1}, {"2", 2}, {"4294967295", 4294967295}} {
		t.Run(tt.revision, func(t *testing.T) {
			m, reading, findings := readJWCC([]byte("{\"schema\": \"daidalos.model.v0\", \"revision\": " + tt.revision + "}"))

			require.Empty(t, findings)
			require.Equal(t, tt.want, m.GetRevision())
			require.Equal(t, Reading{File: ManifestFile, ManifestRevision: tt.want, ReaderRevision: 1}, reading)
		})
	}
}

func TestAKeyNoSchemaOfTheReadersRevisionDeclaresIsRefusedAtItsPositionWithTheKeyMeant(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		key   string
		field string
		of    string
		hint  string
	}{
		{name: "a misspelt key of a check", text: inCheck(1, `"expected": {"holding": "HOLDING_CLASS_PARSES"}`), key: `"expected"`,
			field: "checks[0].expected", of: "daidalos.model.v0.Check", hint: "expect"},
		{name: "a plural of a key of the manifest", text: manifestObject(1, `"check": []`), key: `"check"`,
			field: "check", of: "daidalos.model.v0.Manifest", hint: "checks"},
		{name: "a truncated key of the manifest", text: manifestObject(1, `"statu": "MODEL_STATUS_ACTIVE"`), key: `"statu"`,
			field: "statu", of: "daidalos.model.v0.Manifest", hint: "status"},
		{name: "a key of the message it is inside", text: inCheck(1, `"expect": {"holdings": "HOLDING_CLASS_HOLDS"}`), key: `"holdings"`,
			field: "checks[0].expect.holdings", of: "daidalos.model.v0.ExpectedOutcome", hint: "holding"},
		{name: "a key of a message two levels down", text: inCheck(1, `"expect": {"violation": {"klass": "VIOLATION_CLASS_DEADLOCK"}}`), key: `"klass"`,
			field: "checks[0].expect.violation.klass", of: "daidalos.model.v0.Violation", hint: "class"},
		{name: "the first of two elements", text: manifestObject(1, `"checks": [{"id": "a"}, {"id": "b", "claim": "c", "clam": "d"}]`), key: `"clam"`,
			field: "checks[1].clam", of: "daidalos.model.v0.Check", hint: "claim"},
		{name: "a key close to none", text: inCheck(1, `"qqqqqqqq": 1`), key: `"qqqqqqqq"`,
			field: "checks[0].qqqqqqqq", of: "daidalos.model.v0.Check"},
		{name: "a key too short to be close to another", text: inCheck(1, `"zz": 1`), key: `"zz"`,
			field: "checks[0].zz", of: "daidalos.model.v0.Check"},
		{name: "a short key one edit from another", text: inCheck(1, `"ix": 1`), key: `"ix"`,
			field: "checks[0].ix", of: "daidalos.model.v0.Check", hint: "id"},
		{name: "a key in another case", text: inCheck(1, `"Claim": "c"`), key: `"Claim"`,
			field: "checks[0].Claim", of: "daidalos.model.v0.Check", hint: "claim"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := readFindings(t, tt.text)

			line, column := where(t, tt.text, tt.key)
			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: tt.field, Message: findings[0].Message}, findings[0])
			name := strings.Trim(tt.key, `"`)
			require.Contains(t, findings[0].Message, name+" is not a key of "+tt.of)
			if tt.hint == "" {
				require.NotContains(t, findings[0].Message, "did you mean")
			} else {
				require.Contains(t, findings[0].Message, "did you mean "+tt.hint+"?")
			}
		})
	}
}

func TestEveryUnknownKeyOfTheReadersRevisionIsOneFindingInTheOrderOfTheFile(t *testing.T) {
	text := manifestObject(1, `"fa": 1`, `"checks": [{"id": "a", "fb": 2}, {"fc": 3}]`, `"fd": 4`)

	findings := readFindings(t, text)

	var fields []string
	for _, f := range findings {
		fields = append(fields, f.Field)
	}
	require.Equal(t, []string{"fa", "checks[0].fb", "checks[1].fc", "fd"}, fields)
}

func TestAnUnknownKeyOfANewerRevisionIsOneWarningAndTheRestOfTheUnitIsRead(t *testing.T) {
	text := laidOut(t, replaceOnce(t, replaceOnce(t, conformanceText(t), `"revision": 1,`, `"revision": 2,`),
		"\"checks\": [{\n", "\"checks\": [{\n\"expected\": {\"holding\": \"HOLDING_CLASS_PARSES\"},\n"))
	fsys := conformanceModel(t, nil)
	fsys[ManifestFile] = &fstest.MapFile{Data: []byte(text)}

	v := validateUnitFS(t, fsys)

	require.Empty(t, v.Findings)
	line, column := where(t, text, `"expected"`)
	require.Len(t, v.Reading.Warnings, 1)
	warning := v.Reading.Warnings[0]
	require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: "checks[0].expected", Message: warning.Message}, warning)
	require.Contains(t, warning.Message, "expected is not a key of daidalos.model.v0.Check; did you mean expect?")
	require.Contains(t, warning.Message, "the manifest's revision 2 is newer than the reader's 1")
	require.Equal(t, []string{"checks[0].expected"}, v.Reading.IgnoredKeys)
	require.Equal(t, uint32(2), v.Reading.ManifestRevision)
	require.Equal(t, uint32(1), v.Reading.ReaderRevision)
	require.Equal(t, ManifestFile, v.Reading.File)
	want := proto.CloneOf(conformanceManifest(t))
	want.Revision = 2
	require.True(t, proto.Equal(want, v.Manifest), "the key is dropped and every other value is read")
}

func TestTheWarningsOfANewerManifestAreInTheOrderOfTheFileWithTheirPathsAndSurviveAFinding(t *testing.T) {
	text := "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 3,\n\t\"fa\": 1,\n\t\"checks\": [\n\t\t{\"id\": \"a\"},\n" +
		"\t\t{\"id\": \"b\", \"fb\": 2, \"expect\": {\"holding\": \"HOLDING_CLASS_HOLDS\", \"fc\": 3}}\n\t],\n\t\"fd\": 4\n}\n"

	m, reading, findings := readJWCC([]byte(text))

	require.Empty(t, findings)
	require.Len(t, m.GetChecks(), 2)
	require.Equal(t, []string{"fa", "checks[1].fb", "checks[1].expect.fc", "fd"}, reading.IgnoredKeys)
	require.Len(t, reading.Warnings, 4)
	for i, key := range []string{`"fa"`, `"fb"`, `"fc"`, `"fd"`} {
		line, column := where(t, text, key)
		require.Equal(t, line, reading.Warnings[i].Line, key)
		require.Equal(t, column, reading.Warnings[i].Column, key)
		require.Equal(t, reading.IgnoredKeys[i], reading.Warnings[i].Field)
		require.Contains(t, reading.Warnings[i].Message, "the manifest's revision 3 is newer than the reader's 1")
	}

	t.Run("a unit that has a finding of its own", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte(laidOut(t, replaceOnce(t, replaceOnce(t, conformanceText(t), `"revision": 1,`, `"revision": 2,`),
			"\"schema\":", "\"future\": 1,\n\"schema\":")))}
		delete(fsys, "Counter_stuck.cfg")

		v := validateUnitFS(t, fsys)

		require.Equal(t, []place{inManifest("R3", "check[counter.stuck].config")}, placesOf(v.Findings))
		require.Nil(t, v.Manifest)
		require.Equal(t, []string{"future"}, v.Reading.IgnoredKeys)
		require.Len(t, v.Reading.Warnings, 1)
	})
}

func TestTheWarningsOfANewerManifestAreKeptWithAFindingOfTheWalk(t *testing.T) {
	text := manifestObject(2, `"fa": 1`, `"status": 7`, `"fb": 2`)

	m, reading, findings := readJWCC([]byte(text))

	require.Nil(t, m)
	require.Len(t, findings, 1, "%v", findings)
	require.Equal(t, "status", findings[0].Field)
	require.Equal(t, []string{"fa", "fb"}, reading.IgnoredKeys)
	require.Len(t, reading.Warnings, 2)
	require.Equal(t, uint32(2), reading.ManifestRevision)
}

func TestAnIgnoredKeyIsRemovedFromTheTextWhereverItStandsAndNoPositionMoves(t *testing.T) {
	// tail is the member each text ends its object with, whose value is told
	// apart from the ignored keys by being read: T is replaced by ok or bad.
	tail := regexp.MustCompile(`\bT\b`)
	const ok = `"constructs": [{"claim": "ok"}]`
	const bad = `"constructs": [{"claim": 51515}]`
	const header = `"schema": "daidalos.model.v0", "revision": 2, "status": "MODEL_STATUS_ACTIVE"`
	tests := []struct {
		name    string
		text    string
		ignored []string
	}{
		{name: "first", text: `{"fa": 1, ` + header + `, T}`, ignored: []string{"fa"}},
		{name: "middle", text: `{"schema": "daidalos.model.v0", "fa": 1, "revision": 2, "status": "MODEL_STATUS_ACTIVE", T}`, ignored: []string{"fa"}},
		{name: "last", text: `{` + header + `, T, "fa": 1}`, ignored: []string{"fa"}},
		{name: "last with a trailing comma", text: `{` + header + `, T, "fa": 1,}`, ignored: []string{"fa"}},
		{name: "two first", text: `{"fa": 1, "fb": 2, ` + header + `, T}`, ignored: []string{"fa", "fb"}},
		{name: "two last", text: `{` + header + `, T, "fa": 1, "fb": 2}`, ignored: []string{"fa", "fb"}},
		{name: "two with a kept member between", text: `{"fa": 1, "revision": 2, "fb": 2, "schema": "daidalos.model.v0", "status": "MODEL_STATUS_ACTIVE", T}`, ignored: []string{"fa", "fb"}},
		{name: "first and last", text: `{"fa": 1, ` + header + `, T, "fb": 2}`, ignored: []string{"fa", "fb"}},
		{name: "a value with commas, braces and quotes", text: `{` + header + `, "fa": {"x": [1, 2, {"y": ", } \" ,"}], "z": null}, T}`, ignored: []string{"fa"}},
		{name: "a value with null and a duplicate key it never reads", text: `{` + header + `, "fa": {"x": null, "x": [null]}, T}`, ignored: []string{"fa"}},
		{name: "comments around the key, the colon, the value and the comma",
			text:    "{" + header + ", /* a */ \"fa\" /* b */ : /* c */ [1, 2] /* d */ , // e\n T}",
			ignored: []string{"fa"}},
		{name: "on several lines", text: "{\n\t\"fa\": [\n\t\t1,\n\t\t2\n\t],\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 2,\n\t\"fb\": {\n\t\t\"c\": 1\n\t},\n\t\"status\": \"MODEL_STATUS_ACTIVE\",\n\tT,\n\t\"fc\": 3\n}\n",
			ignored: []string{"fa", "fb", "fc"}},
		{name: "on several lines ended by carriage returns",
			text:    "{\r\n\t\"fa\": [\r\n\t\t1\r\n\t],\r\n\t\"schema\": \"daidalos.model.v0\",\r\n\t\"revision\": 2,\r\n\t\"status\": \"MODEL_STATUS_ACTIVE\",\r\n\tT\r\n}\r\n",
			ignored: []string{"fa"}},
		{name: "the only member of a check", text: `{` + header + `, "checks": [{"fa": 1}], T}`, ignored: []string{"checks[0].fa"}},
		{name: "the last member of a check, a comment after its comma",
			text:    `{` + header + `, "checks": [{"id": "c", "fa": 1, /* done */ }], T}`,
			ignored: []string{"checks[0].fa"}},
		{name: "after a non-ASCII value on the same line", text: `{` + header + `, "notes": ["é"], "fa": 1, T}`, ignored: []string{"fa"}},
		{name: "after an ignored member holding non-ASCII characters", text: `{` + header + `, "fa": "ü é ß", T}`, ignored: []string{"fa"}},
		{name: "after a comment holding non-ASCII characters", text: `{` + header + `, /* é ü ß */ T}`},
		{name: "after a line comment holding non-ASCII characters", text: "{" + header + ", // é ü ß\n T}"},
		{name: "after an ignored member holding a character outside the basic plane", text: `{` + header + `, "fa": "😀", T}`, ignored: []string{"fa"}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" is read", func(t *testing.T) {
			text := tail.ReplaceAllLiteralString(tt.text, ok)

			m, reading, findings := readJWCC([]byte(text))

			require.Empty(t, findings)
			require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, m.GetStatus())
			require.Equal(t, "ok", m.GetConstructs()[0].GetClaim())
			require.Equal(t, tt.ignored, reading.IgnoredKeys)
			require.Len(t, reading.Warnings, len(tt.ignored))
			for i, key := range tt.ignored {
				name := key[strings.LastIndex(key, ".")+1:]
				line, column := where(t, text, `"`+name+`"`)
				require.Equal(t, line, reading.Warnings[i].Line, key)
				require.Equal(t, column, reading.Warnings[i].Column, key)
			}
		})
		t.Run(tt.name+" and a later wrong type keeps the position the author wrote", func(t *testing.T) {
			text := tail.ReplaceAllLiteralString(tt.text, bad)

			m, reading, findings := readJWCC([]byte(text))

			require.Nil(t, m)
			line, column := where(t, text, "51515")
			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Message: findings[0].Message}, findings[0])
			require.Contains(t, findings[0].Message, "claim")
			require.Equal(t, tt.ignored, reading.IgnoredKeys, "the warnings are kept with the finding")
		})
	}
}

func TestAKeySpeltAsTheProtoFieldNameIsRefusedNamingTheJSONNameAtAnyRevision(t *testing.T) {
	tests := []struct {
		name  string
		build func(revision int) string
		key   string
		field string
		json  string
	}{
		{name: "deadlock_reason in a check", build: func(r int) string { return inCheck(r, `"deadlock_reason": "The counter stops."`) },
			key: `"deadlock_reason"`, field: "checks[0].deadlock_reason", json: "deadlockReason"},
		{name: "depends_on in the manifest", build: func(r int) string { return manifestObject(r, `"depends_on": ["../shared/Locks.tla"]`) },
			key: `"depends_on"`, field: "depends_on", json: "dependsOn"},
		{name: "dump_dot in a check", build: func(r int) string { return inCheck(r, `"dump_dot": true`) },
			key: `"dump_dot"`, field: "checks[0].dump_dot", json: "dumpDot"},
		{name: "event_var in a projection", build: func(r int) string { return inCheck(r, `"project": {"event_var": "e"}`) },
			key: `"event_var"`, field: "checks[0].project.event_var", json: "eventVar"},
	}
	for _, tt := range tests {
		for _, revision := range []int{1, 2, 7} {
			t.Run(fmt.Sprintf("%s at revision %d", tt.name, revision), func(t *testing.T) {
				text := tt.build(revision)

				m, reading, findings := readJWCC([]byte(text))

				require.Nil(t, m)
				line, column := where(t, text, tt.key)
				require.Len(t, findings, 1, "%v", findings)
				require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: tt.field, Message: findings[0].Message}, findings[0])
				require.Contains(t, findings[0].Message, "the key is its lowerCamelCase JSON name, "+tt.json)
				require.Empty(t, reading.Warnings, "a proto field name is never a warning")
				require.Empty(t, reading.IgnoredKeys)
			})
		}
	}
}

func TestAnEnumValueThatIsNotANameOfTheSchemaIsRefusedAtItsValueAtAnyRevision(t *testing.T) {
	tests := []struct {
		name   string
		member string
		field  string
		value  string
		// shown is how the finding names a value that is not a literal.
		shown string
		enum  string
		names []string
	}{
		{name: "a name no tool has", member: `"tool": "TOOL_TLAC"`, field: "checks[0].tool", value: `"TOOL_TLAC"`, enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "a name in lower case", member: `"tool": "tool_sany"`, field: "checks[0].tool", value: `"tool_sany"`, enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "a number", member: `"tool": 3`, field: "checks[0].tool", value: "3", enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "zero", member: `"tool": 0`, field: "checks[0].tool", value: "0", enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "a number written as a string", member: `"tool": "3"`, field: "checks[0].tool", value: `"3"`, enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "a boolean", member: `"tool": true`, field: "checks[0].tool", value: "true", enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "an array holding a name", member: `"tool": ["TOOL_TLC"]`, field: "checks[0].tool", value: `["TOOL_TLC"]`, shown: "an array", enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "an object", member: `"tool": {"name": "TOOL_TLC"}`, field: "checks[0].tool", value: `{"name": "TOOL_TLC"}`, shown: "an object", enum: "daidalos.model.v0.Tool", names: tools()},
		{name: "an enum two levels down", member: `"expect": {"violation": {"class": 99}}`, field: "checks[0].expect.violation.class", value: "99", enum: "daidalos.model.v0.ViolationClass"},
	}
	for _, tt := range tests {
		for _, revision := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s at revision %d", tt.name, revision), func(t *testing.T) {
				text := inCheck(revision, tt.member)

				findings := readFindings(t, text)

				valueLine, valueColumn := whereValueOf(t, text, tt.member, tt.value)
				require.Len(t, findings, 1, "%v", findings)
				require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: valueLine, Column: valueColumn, Field: tt.field, Message: findings[0].Message}, findings[0])
				shown := tt.value
				if tt.shown != "" {
					shown = tt.shown
				}
				require.Contains(t, findings[0].Message, shown+" is not a value of "+tt.enum)
				for _, name := range tt.names {
					require.Contains(t, findings[0].Message, name)
				}
				if tt.names != nil {
					require.NotContains(t, findings[0].Message, "TOOL_UNSPECIFIED")
				}
			})
		}
	}
}

// whereValueOf is where value stands in the one-line member in text.
func whereValueOf(t *testing.T, text, member, value string) (int, int) {
	t.Helper()
	line, column := where(t, text, member)
	return line, column + utf8.RuneCountInString(member[:strings.Index(member, value)])
}

func TestAnEnumValueOfTheManifestItselfIsRefusedAtItsValue(t *testing.T) {
	text := manifestObject(1, `"status": 7`)

	findings := readFindings(t, text)

	line, column := where(t, text, "7")
	require.Equal(t, []Finding{{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: "status", Message: findings[0].Message}}, findings)
	require.Contains(t, findings[0].Message, "7 is not a value of daidalos.model.v0.ModelStatus; a value is written as its name, a string: MODEL_STATUS_ACTIVE and MODEL_STATUS_HELD")
}

func TestANullIsRefusedAtItsValueWhereverItStands(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		field   string
		message string
	}{
		{name: "for a string", text: inCheck(1, `"claim": null`), field: "checks[0].claim", message: "null is admitted for no key; omit claim to leave it unset"},
		{name: "for a number", text: inCheck(1, `"timeout": null`), field: "checks[0].timeout", message: "null is admitted for no key; omit timeout to leave it unset"},
		{name: "for a message", text: inCheck(1, `"expect": null`), field: "checks[0].expect", message: "null is admitted for no key; omit expect to leave it unset"},
		{name: "for a list", text: inCheck(1, `"notes": null`), field: "checks[0].notes", message: "null is admitted for no key; omit notes to leave it unset"},
		{name: "for an enum", text: manifestObject(1, `"status": null`), field: "status", message: "null is admitted for no key; omit status to leave it unset"},
		{name: "for an element of a list of strings", text: inCheck(1, `"notes": ["a", null]`), field: "checks[0].notes[1]", message: "null is admitted for no value; leave the element out"},
		{name: "for an element of a list of messages", text: manifestObject(1, `"checks": [null]`), field: "checks[0]", message: "null is admitted for no value; leave the element out"},
		{name: "in a manifest of a newer revision", text: inCheck(2, `"claim": null`), field: "checks[0].claim", message: "null is admitted for no key; omit claim to leave it unset"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := readFindings(t, tt.text)

			line, column := where(t, tt.text, "null")
			require.Equal(t, []Finding{{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: tt.field, Message: tt.message}}, findings)
		})
	}
}

func TestADuplicateKeyIsRefusedAtItsSecondOccurrenceNamingTheLineOfTheFirst(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		first  string
		second string
		field  string
	}{
		{name: "in the manifest", text: manifestObject(1, `"status": "MODEL_STATUS_ACTIVE"`, `"status": "MODEL_STATUS_HELD"`),
			first: `"status": "MODEL_STATUS_ACTIVE"`, second: `"status": "MODEL_STATUS_HELD"`, field: "status"},
		{name: "in a check", text: inCheck(1, `"claim": "a",`+"\n\t\t\t"+`"claim": "b"`),
			first: `"claim": "a"`, second: `"claim": "b"`, field: "checks[0].claim"},
		{name: "of the schema", text: "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 1,\n\t\"schema\": \"other.pkg\"\n}\n",
			first: `"schema": "daidalos.model.v0"`, second: `"schema": "other.pkg"`, field: "schema"},
		{name: "spelt once with an escape", text: "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 1,\n\t\"sch\\u0065ma\": \"daidalos.model.v0\"\n}\n",
			first: `"schema"`, second: `"sch\u0065ma"`, field: "schema"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := readFindings(t, tt.text)

			line, column := where(t, tt.text, tt.second)
			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: tt.field, Message: findings[0].Message}, findings[0])
			require.Contains(t, findings[0].Message, fmt.Sprintf("is already a key of this object, at line %d; a key appears once", lineOf(t, tt.text, tt.first)))
		})
	}

	t.Run("a key three times", func(t *testing.T) {
		text := manifestObject(1, `"status": "MODEL_STATUS_ACTIVE"`, `"status": "MODEL_STATUS_HELD"`, `"status": "MODEL_STATUS_ACTIVE"`)

		findings := readFindings(t, text)

		require.Len(t, findings, 2, "%v", findings)
		require.Equal(t, 5, findings[0].Line)
		require.Equal(t, 6, findings[1].Line)
		for _, f := range findings {
			require.Contains(t, f.Message, "at line 4;")
		}
	})
}

func TestAValueOfTheWrongTypeIsRefusedWithTheStrictReadersMessageAtTheAuthorsPosition(t *testing.T) {
	tests := []struct {
		name   string
		member string
		key    string
		value  string
	}{
		{name: "a number for a string", key: "claim", value: "51515"},
		{name: "a string for a boolean", key: "dumpDot", value: `"yes"`},
		{name: "a negative number for an unsigned one", key: "workers", value: "-7"},
		{name: "a fraction for an integer", key: "workers", value: "1.5"},
		{name: "a string for a list", key: "notes", value: `"not-a-list"`},
		{name: "a number for a message", key: "expect", value: "51515"},
		{name: "an object for a list", key: "constructs", value: `{"a": 1}`},
		{name: "a boolean for a string", key: "heap", value: "true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := inCheck(1, `"`+tt.key+`": `+tt.value)

			findings := readFindings(t, text)

			line, column := whereGroup(t, text, `"`+tt.key+`": (`+regexp.QuoteMeta(tt.value)+`)`)
			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Message: findings[0].Message}, findings[0])
			require.True(t, strings.HasPrefix(findings[0].Message, "not a daidalos.model.v0.Manifest: "), findings[0].Message)
		})
	}

	t.Run("after a non-ASCII value on the same line", func(t *testing.T) {
		text := "{\"schema\": \"daidalos.model.v0\", \"revision\": 1, \"notes\": [\"é\"], \"checks\": [{\"claim\": 51515}]}"

		findings := readFindings(t, text)

		line, column := where(t, text, "51515")
		require.Len(t, findings, 1, "%v", findings)
		require.Equal(t, line, findings[0].Line)
		require.Equal(t, column, findings[0].Column, "the column is counted in characters, as the editor shows it")
	})
}

func TestTheStrictReaderIsNotRunOnceTheWalkHasAFinding(t *testing.T) {
	text := inCheck(1, `"claim": 51515, "expected": 1`)

	findings := readFindings(t, text)

	require.Len(t, findings, 1, "the walk's finding stops the reading before the strict reader runs: %v", findings)
	require.Equal(t, "checks[0].expected", findings[0].Field)
}

// quotedKey is a key whose JSON text holds the escape \n, as a finding
// quotes it.
const quotedKey = `"a\nINJECTED R1: fake"`

func TestAKeyHoldingANewlineIsQuotedSoThatAFindingIsOneLineOfTheReport(t *testing.T) {
	text := manifestObject(1, quotedKey+`: 1`)

	findings := readFindings(t, text)

	require.Len(t, findings, 1, "%v", findings)
	require.Equal(t, "["+quotedKey+"]", findings[0].Field)
	require.True(t, strings.HasPrefix(findings[0].Message, quotedKey+" is not a key of daidalos.model.v0.Manifest"), findings[0].Message)
	var report bytes.Buffer
	require.NoError(t, WriteReport(&report, findings))
	require.Equal(t, 1, strings.Count(report.String(), "\n"), "%q", report.String())
}

func TestAKeyHoldingANewlineIsQuotedSoThatAWarningIsOneLineOfStderr(t *testing.T) {
	text := manifestObject(2, quotedKey+`: 1`)

	m, reading, findings := readJWCC([]byte(text))

	require.Empty(t, findings)
	require.NotNil(t, m)
	require.Equal(t, []string{"[" + quotedKey + "]"}, reading.IgnoredKeys)
	var out bytes.Buffer
	require.NoError(t, WriteWarnings(&out, reading.Warnings))
	require.Equal(t, 1, strings.Count(out.String(), "\n"), "%q", out.String())
	require.Contains(t, out.String(), ": warning: R1 ["+quotedKey+"]: "+quotedKey+" is not a key of daidalos.model.v0.Manifest")
}

func TestNoTextOfTheManifestCanSplitALineOfTheReport(t *testing.T) {
	tests := map[string]string{
		"a duplicate key":               "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": 1,\n\t" + quotedKey + ": 1,\n\t" + quotedKey + ": 2\n}\n",
		"a schema":                      "{\"schema\": \"daidalos.model.v0\\nZ\", \"revision\": 1}",
		"an enum name":                  inCheck(1, `"tool": "x\ny"`),
		"an unknown key one level down": inCheck(1, `"expect": {`+quotedKey+`: 1}`),
		"a key of a message of a list":  manifestObject(1, `"constructs": [{`+quotedKey+`: 1}]`),
	}
	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			findings := readFindings(t, text)

			require.NotEmpty(t, findings)
			var report bytes.Buffer
			require.NoError(t, WriteReport(&report, findings))
			require.Equal(t, len(findings), strings.Count(report.String(), "\n"), "%q", report.String())
		})
	}
}

func TestAKeyThatIsNoPlainNameIsAQuotedSelectorOfThePathToIt(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		field string
	}{
		{name: "with a dot", key: "a.b", field: `checks[0]["a.b"]`},
		{name: "with a space", key: "a b", field: `checks[0]["a b"]`},
		{name: "with a bracket", key: "a[0]", field: `checks[0]["a[0]"]`},
		{name: "with a quote", key: `a"b`, field: `checks[0]["a\"b"]`},
		{name: "of a digit first", key: "1a", field: `checks[0]["1a"]`},
		{name: "of non-ASCII characters", key: "é", field: `checks[0]["é"]`},
	}
	for _, tt := range tests {
		jsonKey := `"` + strings.ReplaceAll(tt.key, `"`, `\"`) + `"`
		t.Run(tt.name+" at the reader's revision", func(t *testing.T) {
			text := inCheck(1, jsonKey+": 1")

			findings := readFindings(t, text)

			line, column := where(t, text, jsonKey)
			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: tt.field, Message: findings[0].Message}, findings[0])
			require.True(t, strings.HasPrefix(findings[0].Message, strconv.Quote(tt.key)+" is not a key of daidalos.model.v0.Check"), findings[0].Message)
		})
		t.Run(tt.name+" at a newer revision", func(t *testing.T) {
			_, reading, findings := readJWCC([]byte(inCheck(2, jsonKey+": 1")))

			require.Empty(t, findings)
			require.Equal(t, []string{tt.field}, reading.IgnoredKeys)
			require.Equal(t, tt.field, reading.Warnings[0].Field)
		})
	}

	t.Run("a plain name is as written", func(t *testing.T) {
		findings := readFindings(t, inCheck(1, `"a_b1": 1`))

		require.Equal(t, "checks[0].a_b1", findings[0].Field)
		require.True(t, strings.HasPrefix(findings[0].Message, "a_b1 is not a key"), findings[0].Message)
	})
}

func TestARevisionWrittenWithASignIsASyntaxErrorOfOneFinding(t *testing.T) {
	findings := readFindings(t, "{\n\t\"schema\": \"daidalos.model.v0\",\n\t\"revision\": +1\n}\n")

	require.Len(t, findings, 1, "%v", findings)
	require.Equal(t, 3, findings[0].Line)
	require.True(t, strings.HasPrefix(findings[0].Message, "not JWCC: "), findings[0].Message)
}
