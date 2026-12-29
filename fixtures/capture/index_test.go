package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/pins"
)

// fixtureTree writes one fixture with one captured run, and the comparison
// given, under a fresh fixtures root.
func fixtureTree(t *testing.T, comparison string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "tlc-inv")
	writeFile(t, filepath.Join(dir, fixtureFile), validFixture)
	img := Image{Name: "daidalos:dev", ID: "sha256:1", Platform: "linux/amd64"}
	require.NoError(t, writeJSON(filepath.Join(root, imageFile), []ImageEntry{{Image: img, Tools: toolsFileOf(img.ID)}}))
	writeFile(t, filepath.Join(root, toolsFileOf(img.ID)), `{"tool": []}`)
	out := filepath.Join(dir, capturedDir, "plain")
	rec := Record{Fixture: "tlc-inv", Run: "plain", Image: img, Exit: 12,
		Copied:    []FileRecord{{Path: "trace.json", Copy: "trace.json"}},
		NotCopied: []FileRecord{{Path: "states/1/M.st"}}}
	writeFile(t, filepath.Join(out, stdoutFile), "Error: Invariant Inv is violated.\n")
	require.NoError(t, writeJSON(filepath.Join(out, recordFile), rec))
	writeFile(t, filepath.Join(out, stderrFile), "")
	writeFile(t, filepath.Join(out, filesDir, "trace.json"), `{"state": [1]}`)
	writeFile(t, filepath.Join(root, comparisonFile), comparison)
	return root
}

func comparisonJSON(t *testing.T, rows ...Comparison) string {
	t.Helper()
	data, err := json.Marshal(rows)
	require.NoError(t, err)
	return string(data)
}

func exitOf(code int) *int { return &code }

func TestBuildIndexFindsEveryKindOfEvidence(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t,
		Comparison{ID: "T1", Tool: "TLC", Quoted: "Invariant X is violated.", Status: "CONFIRMED", Evidence: []Evidence{
			{Fixture: "tlc-inv", Run: "plain", Text: "Invariant Inv is violated."},
			{Fixture: "tlc-inv", Run: "plain", Exit: exitOf(12)},
			{Fixture: "tlc-inv", Run: "plain", Listed: "states/"},
			{Fixture: "tlc-inv", Run: "plain", File: "trace.json", Text: `"state"`},
		}},
		Comparison{ID: "T2", Tool: "TLC", Quoted: "exit 153", Status: "NOT_CAPTURED"},
	))

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Empty(t, ix.problems)
	text := ix.render()
	require.Contains(t, text, "| T1 | TLC | Invariant X is violated. | CONFIRMED |")
	require.Contains(t, text, "tlc-inv/plain: exit 12")
	require.Contains(t, text, "| [tlc-inv](tlc-inv/) | vocabulary | TLC | EXHAUSTIVE | INVARIANT_VIOLATED Inv | plain | `tlc M.tla` | 12 |")
}

func TestBuildIndexReportsWhatTheCapturesDoNotShow(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t,
		Comparison{ID: "T1", Tool: "TLC", Quoted: "q", Status: "DIFFERS", Evidence: []Evidence{
			{Fixture: "tlc-inv", Run: "plain", Text: "Temporal property"},
			{Fixture: "tlc-inv", Run: "plain", Exit: exitOf(13)},
			{Fixture: "tlc-inv", Run: "missing", Exit: exitOf(13)},
		}},
	))
	writeFile(t, filepath.Join(root, "tlc-inv", capturedDir, "plain", stdoutFile), "Error: Invariant Other is violated.\n")

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Len(t, ix.problems, 4)
	require.Contains(t, ix.problems[0], "key line missing")
	require.Contains(t, ix.render(), "4 problems:")
}

func TestLoadComparisonsRefusesEvidenceThatSaysTwoThings(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t,
		Comparison{ID: "T1", Tool: "TLC", Quoted: "q", Status: "CONFIRMED", Evidence: []Evidence{
			{Fixture: "tlc-inv", Run: "plain", Text: "x", Exit: exitOf(12)},
		}},
	))

	_, err := buildIndex(root)

	require.ErrorContains(t, err, "exactly one of text, exit or listed")
}

func TestLoadComparisonsRefusesANotCapturedRowWithEvidence(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t,
		Comparison{ID: "T1", Tool: "TLC", Quoted: "q", Status: "NOT_CAPTURED", Evidence: []Evidence{
			{Fixture: "tlc-inv", Run: "plain", Exit: exitOf(12)},
		}},
	))

	_, err := buildIndex(root)

	require.ErrorContains(t, err, "only a row not captured has no evidence")
}

func TestCodeAndShellQuoteKeepTheTextReadable(t *testing.T) {
	require.Equal(t, "``Unknown operator: `y'.``", code("Unknown operator: `y'."))
	require.Equal(t, "`a \\| b`", code("a | b"))
	require.Equal(t, "tlc -config M.cfg 'two words' '' 'it'\\''s'", shellQuote([]string{"tlc", "-config", "M.cfg", "two words", "", "it's"}))
	require.True(t, strings.HasPrefix(code("`x"), "`` `x"))
}

func TestTheIndexStatesWhereTheImagesToolsDifferFromThePins(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "fixtures")
	require.NoError(t, os.CopyFS(root, os.DirFS(fixtureTree(t, comparisonJSON(t)))))
	data, err := os.ReadFile(filepath.Join("..", "..", pins.FileName))
	require.NoError(t, err)
	writeFile(t, filepath.Join(parent, pins.FileName), string(data))
	set, err := pins.Parse(data)
	require.NoError(t, err)
	quint, err := pins.Find(set, "quint")
	require.NoError(t, err)
	quintArtefact, err := pins.ArtefactFor(quint, pins.LinuxAMD64)
	require.NoError(t, err)
	writeFile(t, filepath.Join(root, toolsFileOf("sha256:1")), `{"tool": [
		{"name": "tla2tools", "version": "0", "sha256": "ab"},
		{"name": "quint", "version": "`+quint.Version+`", "sha256": "`+quintArtefact.SHA256+`"}]}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Empty(t, ix.problems)
	text := ix.render()
	require.Contains(t, text, "  - The image was not built from `pins.env` as committed. Its tools report differs from it in:\n")
	require.Contains(t, text, "    - `tla2tools` version `0`, pinned ")
	require.Contains(t, text, "    - `tla2tools` sha256 `ab`, pinned ")
	require.NotContains(t, text, "`quint`")
}

func TestTheIndexStatesThatTheImageMatchesThePinsWhenItDoes(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "fixtures")
	require.NoError(t, os.CopyFS(root, os.DirFS(fixtureTree(t, comparisonJSON(t)))))
	writeFile(t, filepath.Join(parent, pins.FileName), "PINS=\n")
	writeFile(t, filepath.Join(root, toolsFileOf("sha256:1")), `{"tool": []}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Contains(t, ix.render(), "  - Every tool and component of the tools report has the version and sha256 that `pins.env` pins for the platform.\n")
}

func TestTheIndexComparesAComponentWithTheFileDigestOfTheImagesPlatform(t *testing.T) {
	const (
		amd64Archive = "1111111111111111111111111111111111111111111111111111111111111111"
		arm64Archive = "2222222222222222222222222222222222222222222222222222222222222222"
		z3AMD64      = "3333333333333333333333333333333333333333333333333333333333333333"
		z3ARM64      = "4444444444444444444444444444444444444444444444444444444444444444"
		pinned       = "PINS=tlapm\nTLAPM_VERSION=1.6.0-pre\n" +
			"TLAPM_URL_linux_amd64=https://a.example/tlapm-x86_64.tar.gz\nTLAPM_SHA256_linux_amd64=" + amd64Archive + "\nTLAPM_ORIGIN_linux_amd64=release\n" +
			"TLAPM_URL_linux_arm64=https://a.example/tlapm-aarch64.tar.gz\nTLAPM_SHA256_linux_arm64=" + arm64Archive + "\nTLAPM_ORIGIN_linux_arm64=release\n" +
			"TLAPM_COMPONENTS=z3\nTLAPM_COMPONENT_Z3_PATH=tlapm/lib/z3\n" +
			"TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64=" + z3AMD64 + "\nTLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64=" + z3ARM64 + "\n"
	)
	tests := []struct {
		name     string
		platform string
		archive  string
		z3       string
		deviates string
	}{
		{"arm64 image with the arm64 digest", "linux/arm64", arm64Archive, z3ARM64, ""},
		{"amd64 image with the amd64 digest", "linux/amd64", amd64Archive, z3AMD64, ""},
		{"arm64 image with the amd64 digest", "linux/arm64", arm64Archive, z3AMD64, "`tlapm` component `z3` sha256 `" + z3AMD64 + "`, pinned `" + z3ARM64 + "`"},
		{"amd64 image with the arm64 digest", "linux/amd64", amd64Archive, z3ARM64, "`tlapm` component `z3` sha256 `" + z3ARM64 + "`, pinned `" + z3AMD64 + "`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "fixtures")
			require.NoError(t, os.CopyFS(root, os.DirFS(fixtureTree(t, comparisonJSON(t)))))
			writeFile(t, filepath.Join(parent, pins.FileName), pinned)
			img := Image{Name: "daidalos:dev", ID: "sha256:1", Platform: tt.platform}
			require.NoError(t, writeJSON(filepath.Join(root, imageFile), []ImageEntry{{Image: img, Tools: toolsFileOf(img.ID)}}))
			writeFile(t, filepath.Join(root, toolsFileOf(img.ID)), `{"tool": [{"name": "tlapm", "version": "1.6.0-pre", "sha256": "`+tt.archive+`",
				"component": [{"name": "z3", "sha256": "`+tt.z3+`"}]}]}`)

			ix, err := buildIndex(root)

			require.NoError(t, err)
			text := ix.render()
			if tt.deviates == "" {
				require.Contains(t, text, "  - Every tool and component of the tools report has the version and sha256 that `pins.env` pins for the platform.\n")
				return
			}
			require.Contains(t, text, "    - "+tt.deviates+"\n")
			require.NotContains(t, text, "    - `tlapm` sha256", "the archive's digest is the platform's own")
		})
	}
}

func TestTheIndexStatesWhatThePinsFileLacksForTheImagesPlatformInsteadOfSkippingIt(t *testing.T) {
	const (
		digestA = "1111111111111111111111111111111111111111111111111111111111111111"
		digestB = "2222222222222222222222222222222222222222222222222222222222222222"
		amd64   = "TLAPM_URL_linux_amd64=https://a.example/tlapm-x86_64.tar.gz\nTLAPM_SHA256_linux_amd64=" + digestA + "\nTLAPM_ORIGIN_linux_amd64=release\n"
		arm64   = "TLAPM_URL_linux_arm64=https://a.example/tlapm-aarch64.tar.gz\nTLAPM_SHA256_linux_arm64=" + digestB + "\nTLAPM_ORIGIN_linux_arm64=release\n"
		header  = "PINS=tlapm\nTLAPM_VERSION=1.6.0-pre\n"
		z3Own   = "TLAPM_COMPONENTS=z3\nTLAPM_COMPONENT_Z3_PATH=z3\n" +
			"TLAPM_COMPONENT_Z3_URL_linux_amd64=https://a.example/z3.tgz\nTLAPM_COMPONENT_Z3_SHA256_linux_amd64=" + digestA + "\nTLAPM_COMPONENT_Z3_ORIGIN_linux_amd64=release\n"
	)
	tests := []struct {
		name   string
		pinned string
		report string
		want   string
	}{
		{
			name:   "a tool whose pin has no artefact for the platform",
			pinned: header + amd64,
			report: `{"tool": [{"name": "tlapm", "version": "1.6.0-pre", "sha256": "` + digestA + `"}]}`,
			want:   "    - `tlapm` has no artefact for linux/arm64 in pins.env\n",
		},
		{
			name:   "a component whose pin has no sha256 for the platform",
			pinned: header + amd64 + arm64 + z3Own,
			report: `{"tool": [{"name": "tlapm", "version": "1.6.0-pre", "sha256": "` + digestB + `", "component": [{"name": "z3", "sha256": "` + digestA + `"}]}]}`,
			want:   "    - `tlapm` component `z3` has no sha256 for linux/arm64 in pins.env\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "fixtures")
			require.NoError(t, os.CopyFS(root, os.DirFS(fixtureTree(t, comparisonJSON(t)))))
			writeFile(t, filepath.Join(parent, pins.FileName), tt.pinned)
			img := Image{Name: "daidalos:dev", ID: "sha256:1", Platform: "linux/arm64"}
			require.NoError(t, writeJSON(filepath.Join(root, imageFile), []ImageEntry{{Image: img, Tools: toolsFileOf(img.ID)}}))
			writeFile(t, filepath.Join(root, toolsFileOf(img.ID)), tt.report)

			ix, err := buildIndex(root)

			require.NoError(t, err)
			text := ix.render()
			require.Contains(t, text, "  - The image was not built from `pins.env` as committed. Its tools report differs from it in:\n")
			require.Contains(t, text, tt.want)
			require.NotContains(t, text, "Every tool and component of the tools report has the version and sha256")
		})
	}
}

func TestTheIndexStatesTheImageOfEachCaptureGroup(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t))
	other := filepath.Join(root, "quint-holds")
	writeFile(t, filepath.Join(other, fixtureFile), strings.ReplaceAll(validFixture, `"tlc-inv"`, `"quint-holds"`))
	img := Image{Name: "daidalos:fx", ID: "sha256:2", Platform: "linux/amd64", Revision: "abc"}
	out := filepath.Join(other, capturedDir, "plain")
	require.NoError(t, os.CopyFS(out, os.DirFS(filepath.Join(root, "tlc-inv", capturedDir, "plain"))))
	rec, err := readRecord(out)
	require.NoError(t, err)
	rec.Fixture, rec.Image = "quint-holds", img
	require.NoError(t, writeJSON(filepath.Join(out, recordFile), rec))
	require.NoError(t, listImage(root, img))
	writeFile(t, filepath.Join(root, toolsFileOf(img.ID)), `{"tool": []}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Empty(t, ix.problems)
	text := ix.render()
	require.Contains(t, text, "- Image `daidalos:dev`, id `sha256:1`, platform `linux/amd64`; its tools report is [tools-1.json](tools-1.json).\n")
	require.Contains(t, text, "- Image `daidalos:fx`, id `sha256:2`, platform `linux/amd64`; its tools report is [tools-2.json](tools-2.json).\n  - Built from commit `abc`")
	require.Contains(t, text, "  - Captured from it: quint-holds.\n")
	require.Contains(t, text, "  - Captured from it: tlc-inv.\n")
}

func TestTheIndexNamesAnUnlistedImageAndAListedImageNothingCameFrom(t *testing.T) {
	root := fixtureTree(t, comparisonJSON(t))
	require.NoError(t, writeJSON(filepath.Join(root, imageFile), []ImageEntry{
		{Image: Image{Name: "daidalos:old", ID: "sha256:9", Platform: "linux/amd64"}, Tools: toolsFileOf("sha256:9")},
	}))
	writeFile(t, filepath.Join(root, toolsFileOf("sha256:9")), `{"tool": []}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Equal(t, []string{
		"tlc-inv/plain: captured from image sha256:1, which image.json does not list",
		"image.json lists image sha256:9, from which nothing is captured",
	}, ix.problems)
}
