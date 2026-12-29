package validation

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// legacyConformanceModel is the conformance sample's unit with its manifest
// in manifest.txtpb alone.
func legacyConformanceModel(t *testing.T) fstest.MapFS {
	t.Helper()
	fsys := conformanceModel(t, nil)
	delete(fsys, ManifestFile)
	fsys[LegacyManifestFile] = &fstest.MapFile{Data: legacyManifestText(t, conformanceManifest(t))}
	return fsys
}

func TestAUnitWithOnlyManifestTxtpbIsReadByTheTextFormatRules(t *testing.T) {
	fsys := legacyConformanceModel(t)

	v := validateUnitFS(t, fsys)

	require.Empty(t, v.Findings)
	require.Equal(t, Reading{File: LegacyManifestFile, ManifestRevision: 1, ReaderRevision: 1}, v.Reading)
	require.Equal(t, fsys[LegacyManifestFile].Data, v.Text)
	require.True(t, proto.Equal(conformanceManifest(t), v.Manifest))
}

func TestAUnitWithNeitherManifestFileIsOneR1FindingNamingDaidalosJSONC(t *testing.T) {
	fsys := fstest.MapFS{"Counter.tla": &fstest.MapFile{Data: []byte("---- MODULE Counter ----\n====\n")}}

	v := validateUnitFS(t, fsys)

	require.Equal(t, []Finding{{Rule: "R1", File: ManifestFile, Message: "the directory has no manifest; every unit has one named daidalos.jsonc"}}, v.Findings)
	require.Nil(t, v.Manifest)
	require.Equal(t, Reading{File: ManifestFile, ReaderRevision: 1}, v.Reading)
}

func TestWhenAUnitHoldsBothManifestFilesDaidalosJSONCIsTheOneRead(t *testing.T) {
	t.Run("an invalid manifest.txtpb is never read", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		fsys[LegacyManifestFile] = &fstest.MapFile{Data: []byte("this is not text format {\n")}

		v := validateUnitFS(t, fsys)

		require.Empty(t, v.Findings)
		require.Equal(t, ManifestFile, v.Reading.File)
		require.Equal(t, fsys[ManifestFile].Data, v.Text)
	})

	t.Run("an invalid daidalos.jsonc is not replaced by a valid manifest.txtpb", func(t *testing.T) {
		fsys := legacyConformanceModel(t)
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte("{\"schema\": \"other.pkg\"}\n")}

		v := validateUnitFS(t, fsys)

		require.Equal(t, []place{inManifest("R1", "schema")}, placesOf(v.Findings))
		require.Equal(t, ManifestFile, v.Reading.File)
		require.Nil(t, v.Manifest)
	})

	t.Run("a manifest.txtpb of other content does not change what is judged", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		other := proto.CloneOf(conformanceManifest(t))
		other.Status = modelv0.ModelStatus_MODEL_STATUS_HELD
		fsys[LegacyManifestFile] = &fstest.MapFile{Data: legacyManifestText(t, other)}

		v := validateUnitFS(t, fsys)

		require.Empty(t, v.Findings)
		require.Equal(t, modelv0.ModelStatus_MODEL_STATUS_ACTIVE, v.Manifest.GetStatus())
		require.Equal(t, fsys[ManifestFile].Data, v.Text)
	})
}

func TestManifestTxtpbKeepsItsHeaderAndLayoutRulesAndNamesItselfInItsFindings(t *testing.T) {
	sample := string(legacyManifestText(t, conformanceManifest(t)))
	header := "# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\n"
	tests := []struct {
		name string
		text string
		want []Finding
	}{
		{name: "no header", text: replaceOnce(t, sample, header, ""),
			want: []Finding{
				{Rule: "R1", File: LegacyManifestFile, Line: 1, Message: `the header names proto-file ""; it names the schema, ` + "`# proto-file: proto/daidalos/model/v0/manifest.proto`"},
				{Rule: "R1", File: LegacyManifestFile, Line: 1, Message: `the header names proto-message ""; it names ` + "`# proto-message: daidalos.model.v0.Manifest`"},
			}},
		{name: "another message", text: replaceOnce(t, sample, "daidalos.model.v0.Manifest", "daidalos.model.v1.Manifest"),
			want: []Finding{
				{Rule: "R1", File: LegacyManifestFile, Line: 1, Message: `the header names proto-message "daidalos.model.v1.Manifest"; it names ` + "`# proto-message: daidalos.model.v0.Manifest`"},
			}},
		{name: "not laid out", text: replaceOnce(t, sample, "status: MODEL_STATUS_ACTIVE\n", "status:   MODEL_STATUS_ACTIVE\n"),
			want: []Finding{{Rule: "R1", File: LegacyManifestFile, Line: 6,
				Message: "not laid out by txtpbfmt from this line on; format the manifest with txtpbfmt"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := legacyConformanceModel(t)
			fsys[LegacyManifestFile] = &fstest.MapFile{Data: []byte(tt.text)}

			require.Equal(t, tt.want, validateFS(t, fsys))
		})
	}
}

func TestManifestTxtpbIsReadStrictlyAndReportsItsOwnPositions(t *testing.T) {
	sample := string(legacyManifestText(t, conformanceManifest(t)))
	tests := []struct {
		name    string
		text    string
		line    int
		column  int
		message string
	}{
		{name: "a misspelt key", text: replaceOnce(t, sample, "  expect {\n", "  expected {\n"), line: 19, column: 3,
			message: "not a daidalos.model.v0.Manifest: unknown field: expected"},
		{name: "a key of a policy", text: replaceOnce(t, sample, "status: MODEL_STATUS_ACTIVE\n", "status: MODEL_STATUS_ACTIVE\ncounterexamples: DERIVED\n"), line: 7, column: 1,
			message: "not a daidalos.model.v0.Manifest: unknown field: counterexamples"},
		{name: "an enum name of no value", text: replaceOnce(t, sample, "status: MODEL_STATUS_ACTIVE\n", "status: \"ACTIVE\"\n"), line: 6, column: 9,
			message: `not a daidalos.model.v0.Manifest: invalid value for enum type: "ACTIVE"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := legacyConformanceModel(t)
			fsys[LegacyManifestFile] = &fstest.MapFile{Data: []byte(tt.text)}

			findings := validateFS(t, fsys)

			require.Len(t, findings, 1, "%v", findings)
			require.Equal(t, Finding{Rule: "R1", File: LegacyManifestFile, Line: tt.line, Column: tt.column, Message: tt.message}, findings[0])
		})
	}

	t.Run("an enum number", func(t *testing.T) {
		m := proto.CloneOf(conformanceManifest(t))
		checkOf(t, m, "counter.proof").Tool = modelv0.Tool(9)
		fsys := legacyConformanceModel(t)
		fsys[LegacyManifestFile] = &fstest.MapFile{Data: legacyManifestText(t, m)}

		findings := validateFS(t, fsys)

		require.Equal(t, []Finding{{Rule: "R1", File: LegacyManifestFile, Field: "checks[#26].tool", Message: "9 is not a value of daidalos.model.v0.Tool"}}, findings)
	})
}

func TestTheRevisionRulesAreThoseOfDaidalosJSONCAlone(t *testing.T) {
	m := proto.CloneOf(conformanceManifest(t))
	m.Revision = 2
	text := legacyManifestText(t, m)
	fsys := legacyConformanceModel(t)
	fsys[LegacyManifestFile] = &fstest.MapFile{Data: text}

	t.Run("a newer revision with no unknown key is read and its revision recorded", func(t *testing.T) {
		v := validateUnitFS(t, fsys)

		require.Empty(t, v.Findings)
		require.Equal(t, Reading{File: LegacyManifestFile, ManifestRevision: 2, ReaderRevision: 1}, v.Reading)
	})

	t.Run("a newer revision with an unknown key is refused, never a warning", func(t *testing.T) {
		fsys[LegacyManifestFile] = &fstest.MapFile{Data: []byte(replaceOnce(t, string(text), "status: MODEL_STATUS_ACTIVE\n", "status: MODEL_STATUS_ACTIVE\nfuture: 1\n"))}

		v := validateUnitFS(t, fsys)

		require.Equal(t, []place{{Rule: "R1", File: LegacyManifestFile}}, placesOf(v.Findings))
		require.Empty(t, v.Reading.Warnings)
		require.Empty(t, v.Reading.IgnoredKeys)
	})
}

func fixtureFS(t *testing.T, name, drop string) fstest.MapFS {
	t.Helper()
	root := filepath.Join("testdata", name)
	fsys := fstest.MapFS{}
	require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == drop {
			return err
		}
		rel, err := filepath.Rel(root, p)
		require.NoError(t, err)
		fsys[filepath.ToSlash(rel)] = &fstest.MapFile{Data: readFile(t, p)}
		return nil
	}))
	return fsys
}

func TestFindingsOnManifestTxtpbNameFieldsByTheirProtoNamesAndThoseOnDaidalosJSONCByTheirJSONNames(t *testing.T) {
	asText := validateWith(t, mounted(fixtureFS(t, "three-findings", ManifestFile)), mountedModelDir, &fakeParser{})
	asJSONC := validateWith(t, mounted(fixtureFS(t, "three-findings", LegacyManifestFile)), mountedModelDir, &fakeParser{})

	require.Equal(t, place{Rule: "R10", File: LegacyManifestFile, Field: "check[#3].deadlock_reason"}, placesOf(asText)[2])
	require.Equal(t, place{Rule: "R10", File: ManifestFile, Field: "check[#3].deadlockReason"}, placesOf(asJSONC)[2])
}

func TestAnOptionTheCheckMustNotCarryIsNamedByItsJSONNameInDaidalosJSONCAndByItsProtoNameInManifestTxtpb(t *testing.T) {
	u32 := func(n uint32) *uint32 { return &n }
	tests := []struct {
		name      string
		change    func(*modelv0.Manifest)
		id        string
		field     string // the field's tail after check[<id>]., in JSON names
		legacy    string // the same tail in proto names
		message   string
		legacyMsg string
	}{
		{name: "a state graph of a TLC simulation", id: "counter.done.reachable",
			change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.done.reachable").DumpDot = true },
			field:  "dumpDot", legacy: "dump_dot",
			message: "a check of TLC SIMULATE carries no dumpDot", legacyMsg: "a check of TLC SIMULATE carries no dump_dot"},
		{name: "a run count of an Apalache check", id: "counter.apalache.mutex",
			change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.apalache.mutex").Apalache.MaxRun = u32(3) },
			field:  "apalache.maxRun", legacy: "apalache.max_run",
			message: "carries no apalache.maxRun", legacyMsg: "carries no apalache.max_run"},
		{name: "a step bound of a Quint test", id: "counter.quint.tests",
			change: func(m *modelv0.Manifest) { checkOf(t, m, "counter.quint.tests").Quint.MaxSteps = u32(5) },
			field:  "quint.maxSteps", legacy: "quint.max_steps",
			message: "carries no quint.maxSteps", legacyMsg: "carries no quint.max_steps"},
		{name: "an observation variable that is the event variable", id: "counter.done.reachable",
			change: func(m *modelv0.Manifest) {
				p := checkOf(t, m, "counter.done.reachable").Project
				p.ObservationVar = p.EventVar
				p.Hide = nil
			},
			field: "project.observationVar", legacy: "project.observation_var",
			message: "differs from eventVar; both are lastEvent", legacyMsg: "differs from event_var; both are lastEvent"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := proto.CloneOf(conformanceManifest(t))
			tt.change(m)
			asJSONC := conformanceModel(t, m)
			asText := conformanceModel(t, m)
			delete(asText, ManifestFile)
			asText[LegacyManifestFile] = &fstest.MapFile{Data: legacyManifestText(t, m)}

			inJSONC, inText := validateFS(t, asJSONC), validateFS(t, asText)

			require.Len(t, inJSONC, 1, "%v", inJSONC)
			require.Equal(t, inManifest("INV-00026", "check["+tt.id+"]."+tt.field), placesOf(inJSONC)[0])
			require.Contains(t, inJSONC[0].Message, tt.message)
			require.Len(t, inText, 1, "%v", inText)
			require.Equal(t, place{Rule: "INV-00026", File: LegacyManifestFile, Field: "check[" + tt.id + "]." + tt.legacy}, placesOf(inText)[0])
			require.Contains(t, inText[0].Message, tt.legacyMsg)
		})
	}
}

func TestEveryFixtureIsJudgedAlikeWhicheverManifestFileHoldsIt(t *testing.T) {
	entries, err := os.ReadDir("testdata")
	require.NoError(t, err)
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "conformance" {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			asJSONC := validateWith(t, mounted(fixtureFS(t, e.Name(), LegacyManifestFile)), mountedModelDir, &fakeParser{})
			asText := validateWith(t, mounted(fixtureFS(t, e.Name(), ManifestFile)), mountedModelDir, &fakeParser{})

			require.Equal(t, normalised(placesOf(asText)), normalised(placesOf(asJSONC)), "%v\n%v", asText, asJSONC)
		})
	}
}

// normalised names the places of a manifest.txtpb unit as those of the same
// unit in daidalos.jsonc: the file by its name and the fields of the manifest,
// which manifest.txtpb spells in snake case, by their JSON names.
func normalised(places []place) []place {
	out := make([]place, 0, len(places))
	for _, p := range places {
		if p.File == LegacyManifestFile {
			p.File = ManifestFile
			p.Field = snakeToCamel.ReplaceAllStringFunc(p.Field, func(s string) string { return strings.ToUpper(s[1:]) })
		}
		out = append(out, p)
	}
	return out
}

var snakeToCamel = regexp.MustCompile(`_[a-z]`)

// unreadable is a mount whose file name cannot be opened.
type unreadable struct {
	fs.FS
	name string
	err  error
}

func (u unreadable) Open(name string) (fs.File, error) {
	if name == u.name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: u.err}
	}
	return u.FS.Open(name)
}

func TestAManifestFileThatCannotBeReadIsAnErrorNamingItAndKeepingTheCause(t *testing.T) {
	tests := []struct {
		name string
		fsys fstest.MapFS
		file string
	}{
		{name: "daidalos.jsonc", fsys: conformanceModel(t, nil), file: ManifestFile},
		{name: "manifest.txtpb when daidalos.jsonc is absent", fsys: legacyConformanceModel(t), file: LegacyManifestFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mount := unreadable{FS: tt.fsys, name: tt.file, err: fs.ErrPermission}

			v, err := ValidateUnit(Input{Mount: mount, Dir: ".", Registry: imageRegistry(t), Parser: &fakeParser{}})

			require.ErrorIs(t, err, fs.ErrPermission)
			require.True(t, strings.Contains(err.Error(), "reading "+tt.file), err.Error())
			require.Nil(t, v.Manifest)
			require.Empty(t, v.Findings)
		})
	}

	t.Run("a daidalos.jsonc that exists is never replaced by manifest.txtpb when it cannot be read", func(t *testing.T) {
		fsys := legacyConformanceModel(t)
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte("{}")}
		mount := unreadable{FS: fsys, name: ManifestFile, err: errors.New("input/output error")}

		_, err := ValidateUnit(Input{Mount: mount, Dir: ".", Registry: imageRegistry(t), Parser: &fakeParser{}})

		require.ErrorContains(t, err, "reading daidalos.jsonc")
	})
}
