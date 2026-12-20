package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const validFixture = `{
  "suite": "vocabulary",
  "tool": "TLC",
  "mode": "EXHAUSTIVE",
  "class": "INVARIANT_VIOLATED",
  "violates": ["Inv"],
  "outcome": "state invariant violated",
  "purpose": "test",
  "runs": [{"name": "plain", "args": ["tlc", "M.tla"], "exit": 12, "key_lines": ["Error: Invariant Inv is violated."]}]
}`

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestLoadFixtureReadsAValidFixture(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tlc-inv")
	writeFile(t, filepath.Join(dir, fixtureFile), validFixture)

	f, err := loadFixture(dir)

	require.NoError(t, err)
	require.Equal(t, "tlc-inv", f.ID)
	require.Equal(t, []string{"Inv"}, f.Violates)
	require.Len(t, f.Runs, 1)
	require.True(t, f.Runs[0].PassThrough())
}

func TestLoadFixtureRefuses(t *testing.T) {
	cases := map[string]string{
		"unknown field":        `{"suite": "vocabulary", "colour": "red"}`,
		"mode of another tool": `{"suite":"vocabulary","tool":"SANY","mode":"EXHAUSTIVE","class":"PARSES","outcome":"o","purpose":"p","runs":[{"name":"plain","args":["sany"],"exit":0,"key_lines":["x"]}]}`,
		"repeated run name":    `{"suite":"vocabulary","tool":"TLC","mode":"EXHAUSTIVE","class":"HOLDS","outcome":"o","purpose":"p","runs":[{"name":"a","args":["tlc"],"exit":0,"key_lines":["x"]},{"name":"a","args":["tlc"],"exit":0,"key_lines":["x"]}]}`,
		"relative entrypoint":  `{"suite":"vocabulary","tool":"TLC","mode":"EXHAUSTIVE","class":"HOLDS","outcome":"o","purpose":"p","runs":[{"name":"a","entrypoint":"java","args":["tlc"],"exit":0,"key_lines":["x"]}]}`,
		"no key line":          `{"suite":"vocabulary","tool":"TLC","mode":"EXHAUSTIVE","class":"HOLDS","outcome":"o","purpose":"p","runs":[{"name":"a","args":["tlc"],"exit":0,"key_lines":[]}]}`,
		"trailing value":       validFixture + `{}`,
		"model outside":        `{"suite":"vocabulary","tool":"TLC","mode":"EXHAUSTIVE","class":"HOLDS","outcome":"o","purpose":"p","models":["../M.tla"],"runs":[{"name":"a","args":["tlc"],"exit":0,"key_lines":["x"]}]}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "fixture")
			writeFile(t, filepath.Join(dir, fixtureFile), content)

			_, err := loadFixture(dir)

			require.Error(t, err)
		})
	}
}

func TestModelFilesAreTheTopLevelFilesExceptFixtureJSONAndTheSharedModels(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "fixtures", "tlc-inv")
	writeFile(t, filepath.Join(dir, fixtureFile), validFixture)
	writeFile(t, filepath.Join(dir, "M.tla"), "")
	writeFile(t, filepath.Join(dir, capturedDir, "plain", stdoutFile), "")
	writeFile(t, filepath.Join(root, "fixtures", "models", "M.cfg"), "")

	files, err := modelFiles(Fixture{Dir: dir, Models: []string{"fixtures/models/M.cfg"}})

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"M.tla": filepath.Join(dir, "M.tla"),
		"M.cfg": filepath.Join(root, "fixtures", "models", "M.cfg"),
	}, files)
}

func TestModelFilesRefuseASharedModelThatIsMissingOrTakesATakenName(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "fixtures", "tlc-inv")
	writeFile(t, filepath.Join(dir, "M.tla"), "")
	writeFile(t, filepath.Join(root, "template", "M.tla"), "")

	_, err := modelFiles(Fixture{Dir: dir, Models: []string{"template/M.tla"}})
	require.ErrorContains(t, err, "takes the name M.tla")
	_, err = modelFiles(Fixture{Dir: dir, Models: []string{"template/N.tla"}})
	require.ErrorContains(t, err, "is not a regular file")
}
