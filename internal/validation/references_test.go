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

const (
	anchorPlaceholder = "// EVIDENCES ANCHOR\n"
	// legacyAnchorPlaceholder is the line manifest.txtpb leaves for the anchor.
	legacyAnchorPlaceholder = "# EVIDENCES ANCHOR\n"
)

func anchorLine(comment, fields string) string {
	return comment + " " + anchorMarker + "[" + fields + "]"
}

// heldModel is the fixture of SC-00023 with the line its manifest leaves for
// the anchor replaced by anchor.
func heldModel(t *testing.T, anchor string) fstest.MapFS {
	t.Helper()
	dir := filepath.Join("testdata", "held-model-with-evidences-anchor")
	fsys := fstest.MapFS{}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, e := range entries {
		if e.Name() == LegacyManifestFile {
			continue
		}
		fsys[e.Name()] = &fstest.MapFile{Data: readFile(t, filepath.Join(dir, e.Name()))}
	}
	manifest := string(fsys[ManifestFile].Data)
	fsys[ManifestFile] = &fstest.MapFile{Data: []byte(replaceOnce(t, manifest, anchorPlaceholder, anchor+"\n"))}
	return fsys
}

// legacyHeldModel is heldModel with its manifest in manifest.txtpb.
func legacyHeldModel(t *testing.T, anchor string) fstest.MapFS {
	t.Helper()
	dir := filepath.Join("testdata", "held-model-with-evidences-anchor")
	fsys := heldModel(t, "//")
	delete(fsys, ManifestFile)
	manifest := string(readFile(t, filepath.Join(dir, LegacyManifestFile)))
	fsys[LegacyManifestFile] = &fstest.MapFile{Data: []byte(replaceOnce(t, manifest, legacyAnchorPlaceholder, anchor+"\n"))}
	return fsys
}

const evidencesAnchor = "counter-mutex-evidence|evidences|kadmos://oikos/concepts/counter/counter-mutual-exclusion.md"

const evidencesInHeldModel = "the model is MODEL_STATUS_HELD and the anchor counter-mutex-evidence is an evidences link; a held model is a candidate, not a contract, so its results are no evidence: remove the anchor or make the model MODEL_STATUS_ACTIVE"

func TestAHeldModelWithAnEvidencesAnchorIsReportedAsR31(t *testing.T) {
	fsys := heldModel(t, anchorLine("//", evidencesAnchor))

	findings := validateFS(t, fsys)

	line, _ := where(t, string(fsys[ManifestFile].Data), "// "+anchorMarker)
	require.Equal(t, []Finding{{Rule: "R31", File: ManifestFile, Line: line, Message: evidencesInHeldModel}}, findings)
}

// ariadne-kadmou[validation-refuses-evidences-in-a-held-model|tests|kadmos://oikos/invariants/2026/10/INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held.md#Statement]
func TestAHeldModelCarriesNoEvidencesAnchor(t *testing.T) {
	tests := []struct {
		name   string
		anchor string
		active bool
		want   []place
	}{
		{name: "an evidences anchor in a held model", anchor: anchorLine("//", evidencesAnchor), want: []place{inManifest("R31", "")}},
		{name: "an evidences anchor in a block comment of a held model", anchor: anchorLine("/*", evidencesAnchor) + " */", want: []place{inManifest("R31", "")}},
		{name: "an evidences anchor in an active model", anchor: anchorLine("//", evidencesAnchor), active: true},
		{name: "a tests anchor in a held model", anchor: anchorLine("//", "counter-mutex-case|tests|kadmos://oikos/concepts/counter/counter-mutual-exclusion.md")},
		{name: "a held model without an anchor", anchor: "//"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := heldModel(t, tt.anchor)
			if tt.active {
				manifest := string(fsys[ManifestFile].Data)
				fsys[ManifestFile] = &fstest.MapFile{Data: []byte(replaceOnce(t, manifest, "MODEL_STATUS_HELD", "MODEL_STATUS_ACTIVE"))}
			}

			require.Equal(t, tt.want, placesOf(validateFS(t, fsys)))
		})
	}
}

func TestTheCommentSyntaxOfAnAnchorIsThatOfTheManifestFileTheUnitHolds(t *testing.T) {
	tests := []struct {
		name  string
		unit  fstest.MapFS
		file  string
		wants []place
	}{
		{name: "a // anchor in daidalos.jsonc", unit: heldModel(t, anchorLine("//", evidencesAnchor)), file: ManifestFile,
			wants: []place{inManifest("R31", "")}},
		{name: "a # anchor in manifest.txtpb", unit: legacyHeldModel(t, anchorLine("#", evidencesAnchor)), file: LegacyManifestFile,
			wants: []place{{Rule: "R31", File: LegacyManifestFile}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := validateFS(t, tt.unit)

			require.Equal(t, tt.wants, placesOf(findings))
			require.Equal(t, evidencesInHeldModel, findings[0].Message)
			require.Equal(t, tt.file, findings[0].File)
			line, _ := where(t, string(tt.unit[tt.file].Data), anchorMarker)
			require.Equal(t, line, findings[0].Line)
		})
	}

	t.Run("a held manifest.txtpb without an anchor", func(t *testing.T) {
		require.Empty(t, validateFS(t, legacyHeldModel(t, "#")))
	})
}

// ariadne-kadmou[validation-checks-anchor-form-and-uniqueness|tests|kadmos://oikos/invariants/2026/10/INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount.md#Statement]
func TestAnchorsAreWellFormedAndTheirSlugsUniqueWithinTheMount(t *testing.T) {
	const note = "kadmos://oikos/decisions/2026/10/D-00017-idempotent-put.md"
	malformed := map[string]string{
		"fields separated by spaces":     `\* ` + anchorMarker + ": store-put implements " + note,
		"whitespace inside the brackets": anchorLine(`\*`, "store put|implements|"+note),
		"two fields":                     anchorLine(`\*`, "store-put|"+note),
		"a relation of no vocabulary":    anchorLine(`\*`, "store-put|realises|"+note),
		"an anchor address":              anchorLine(`\*`, "store-put|implements|kadmos://oikos/#other-anchor"),
		"a slug not in kebab-case":       anchorLine(`\*`, "Store_Put|implements|"+note),
		"code before the marker":         "Put == 1 " + anchorLine(`\*`, "store-put|implements|"+note),
		"a reference without .md":        anchorLine(`\*`, "store-put|implements|kadmos://oikos/decisions/D-00017"),
	}
	for name, line := range malformed {
		t.Run(name, func(t *testing.T) {
			fsys := conformanceWith(t, nil, map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n" + line + "\n====\n"})

			findings := validateFS(t, fsys)

			require.Equal(t, []place{{Rule: "INV-00029", File: "Counter_proof.tla"}}, placesOf(findings))
			require.Equal(t, 3, findings[0].Line)
			require.True(t, strings.HasPrefix(findings[0].Message, "not a code anchor: "), findings[0].Message)
		})
	}

	wellFormed := []string{
		anchorLine(`\*`, "put-spec|evidences|kadmos://oikos/specifications/SPEC-00003-store.md#Invariants") + " the store's invariant",
		anchorLine("(*", "single-writer|tests|kadmos://nomos/invariants/INV-00007-single-writer.md#Statement") + " *)",
	}
	t.Run("well formed in a module", func(t *testing.T) {
		fsys := conformanceWith(t, nil, map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n" + strings.Join(wellFormed, "\n") + "\n====\n"})

		require.Empty(t, validateFS(t, fsys))
	})

	t.Run("one slug in the manifest and a module", func(t *testing.T) {
		fsys := conformanceModel(t, nil)
		fsys["Counter_proof.tla"] = &fstest.MapFile{Data: []byte("---- MODULE Counter_proof ----\nEXTENDS Counter\n" + wellFormed[0] + "\n====\n")}
		manifest := string(fsys[ManifestFile].Data)
		checks := "\"checks\": [{\n"
		fsys[ManifestFile] = &fstest.MapFile{Data: []byte(laidOut(t, replaceOnce(t, manifest, checks, anchorLine("//", "put-spec|tests|kadmos://oikos/a.md")+"\n"+checks)))}

		findings := validateFS(t, fsys)

		require.Equal(t, []place{inManifest("R26", "")}, placesOf(findings))
		require.Equal(t, "the anchor slug put-spec is also declared at Counter_proof.tla:3; a slug is unique within the mount, so that the note naming it in anchored_by names one place", findings[0].Message)
	})

	t.Run("one slug in this model and another model of the mount", func(t *testing.T) {
		mount := mounted(conformanceWith(t, nil, map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n" + wellFormed[0] + "\n====\n"}))
		mount["models/other/daidalos.jsonc"] = &fstest.MapFile{Data: []byte(anchorLine("//", "put-spec|implements|kadmos://oikos/a.md") + "\n")}
		mount["models/other/.build/Copy.tla"] = &fstest.MapFile{Data: []byte(wellFormed[0] + "\n")}
		mount["models/other/Broken.tla"] = &fstest.MapFile{Data: []byte(anchorLine(`\*`, "put-spec|realises|kadmos://oikos/a.md") + "\n")}

		findings := validateWith(t, mount, mountedModelDir, &fakeParser{})

		require.Equal(t, []place{{Rule: "INV-00029", File: "Counter_proof.tla"}}, placesOf(findings))
		require.Contains(t, findings[0].Message, "also declared at ../other/daidalos.jsonc:1;")
	})

	t.Run("one slug in this model and the manifest.txtpb of another model of the mount", func(t *testing.T) {
		mount := mounted(conformanceWith(t, nil, map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n" + wellFormed[0] + "\n====\n"}))
		mount["models/legacy/manifest.txtpb"] = &fstest.MapFile{Data: []byte("\n" + anchorLine("#", "put-spec|implements|kadmos://oikos/a.md") + "\n")}

		findings := validateWith(t, mount, mountedModelDir, &fakeParser{})

		require.Equal(t, []place{{Rule: "INV-00029", File: "Counter_proof.tla"}}, placesOf(findings))
		require.Contains(t, findings[0].Message, "also declared at ../legacy/manifest.txtpb:2;")
	})

	t.Run("an anchor of a manifest.txtpb that a daidalos.jsonc shadows takes no part", func(t *testing.T) {
		const slug = "put-spec|tests|kadmos://oikos/a.md"
		manifest := string(conformanceModel(t, nil)[ManifestFile].Data)
		checks := "\"checks\": [{\n"
		withAnchor := laidOut(t, replaceOnce(t, manifest, checks, anchorLine("//", slug)+"\n"+checks))
		unit := conformanceModel(t, nil)
		unit[ManifestFile] = &fstest.MapFile{Data: []byte(withAnchor)}

		t.Run("in the unit itself", func(t *testing.T) {
			shadowed := fstest.MapFS{}
			for name, f := range unit {
				shadowed[name] = f
			}
			shadowed[LegacyManifestFile] = &fstest.MapFile{Data: []byte(anchorLine("#", slug) + "\n")}

			require.Empty(t, validateFS(t, shadowed))
		})

		t.Run("in another model of the mount", func(t *testing.T) {
			mount := mounted(unit)
			mount["models/other/daidalos.jsonc"] = &fstest.MapFile{Data: []byte("{}\n")}
			mount["models/other/manifest.txtpb"] = &fstest.MapFile{Data: []byte(anchorLine("#", slug) + "\n")}

			require.Empty(t, validateWith(t, mount, mountedModelDir, &fakeParser{}))
		})

		t.Run("which counts once the daidalos.jsonc beside it is gone", func(t *testing.T) {
			mount := mounted(unit)
			mount["models/other/manifest.txtpb"] = &fstest.MapFile{Data: []byte(anchorLine("#", slug) + "\n")}

			findings := validateWith(t, mount, mountedModelDir, &fakeParser{})

			require.Len(t, findings, 1, "%v", findings)
			require.Contains(t, findings[0].Message, "also declared at ../other/manifest.txtpb:1;")
		})
	})

	t.Run("a # line in the daidalos.jsonc of another model is no anchor", func(t *testing.T) {
		mount := mounted(conformanceWith(t, nil, map[string]string{"Counter_proof.tla": "---- MODULE Counter_proof ----\nEXTENDS Counter\n" + wellFormed[0] + "\n====\n"}))
		mount["models/other/daidalos.jsonc"] = &fstest.MapFile{Data: []byte(anchorLine("#", "put-spec|implements|kadmos://oikos/a.md") + "\n")}

		require.Empty(t, validateWith(t, mount, mountedModelDir, &fakeParser{}))
	})
}

func TestEveryNoteIsInTheRepositorysDocumentationForm(t *testing.T) {
	notes := func(n ...string) func(*modelv0.Manifest) {
		return func(m *modelv0.Manifest) { m.Notes = n }
	}
	runRuleCases(t, []ruleCase{
		{name: "a kadmos address, a heading, a dependency, a URL and a path", change: notes(
			"kadmos://oikos/concepts/counter/counter.md",
			"kadmos://oikos/concepts/counter/counter.md#Why it holds",
			"kadmos://nomos/invariants/INV-00007-single-writer.md",
			"https://example.invalid/counter/design",
			"docs/counter.md",
		)},
		{name: "prose", change: notes("see the design document"), want: []place{inManifest("R27", "notes[#1]")}, message: "contains whitespace"},
		{name: "a vault handle alone", change: notes("D-00059"), want: []place{inManifest("R27", "notes[#1]")}, message: `"D-00059" is a vault handle alone`},
		{name: "an anchor address", change: notes("kadmos://oikos/#counter-mutex"), want: []place{inManifest("R27", "notes[#1]")}, message: "is the address of a code anchor"},
		{name: "a kadmos address without a note", change: notes("kadmos://oikos/concepts/counter"), want: []place{inManifest("R27", "notes[#1]")}},
		{name: "an absolute path", change: notes("/home/mira/counter.md"), want: []place{inManifest("R27", "notes[#1]")}},
		{name: "a path leaving the repository", change: notes("../counter.md"), want: []place{inManifest("R27", "notes[#1]")}},
		{name: "a URL of another scheme", change: notes("ftp://example.invalid/counter"), want: []place{inManifest("R27", "notes[#1]")}},
		{name: "empty", change: notes(""), want: []place{inManifest("R27", "notes[#1]")}},
		{name: "a check's note", change: func(m *modelv0.Manifest) {
			checkOf(t, m, "counter.termination.unfair").Notes = []string{"OQ-005"}
		}, want: []place{inManifest("R27", "check[counter.termination.unfair].notes[#1]")}},
	})
}
