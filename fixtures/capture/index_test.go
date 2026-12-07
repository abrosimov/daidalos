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
	require.NoError(t, writeJSON(filepath.Join(root, imageFile), img))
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
	writeFile(t, filepath.Join(root, toolsFile), `{"tool": [
		{"name": "tla2tools", "version": "0", "sha256": "ab"},
		{"name": "quint", "version": "`+quint.Version+`", "sha256": "`+quintArtefact.SHA256+`"}]}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Empty(t, ix.problems)
	text := ix.render()
	require.Contains(t, text, "- The image was not built from `pins.env` as committed. Its tools report differs from it in:\n")
	require.Contains(t, text, "  - `tla2tools` version `0`, pinned ")
	require.Contains(t, text, "  - `tla2tools` sha256 `ab`, pinned ")
	require.NotContains(t, text, "`quint`")
}

func TestTheIndexStatesThatTheImageMatchesThePinsWhenItDoes(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "fixtures")
	require.NoError(t, os.CopyFS(root, os.DirFS(fixtureTree(t, comparisonJSON(t)))))
	writeFile(t, filepath.Join(parent, pins.FileName), "PINS=\n")
	writeFile(t, filepath.Join(root, toolsFile), `{"tool": []}`)

	ix, err := buildIndex(root)

	require.NoError(t, err)
	require.Contains(t, ix.render(), "- Every tool and component of the tools report has the version and sha256 that `pins.env` pins for the platform.\n")
}
