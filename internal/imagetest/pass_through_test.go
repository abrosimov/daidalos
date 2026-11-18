//go:build image

package imagetest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const tla2tools = "/opt/daidalos/tla2tools/tla2tools.jar"

// ariadne-kadmou[registry-libraries-parse-with-no-flags|tests|kadmos://oikos/scenarios/2026/11/SC-00004-a-module-using-registry-libraries-parses-with-no-flags.md]
func TestAModuleUsingRegistryLibrariesParsesWithNoFlags(t *testing.T) {
	_, out, code := runInImage(t, filepath.Join("testdata", "registry-libraries"), "sany", "Libraries.tla")

	require.Equal(t, 0, code, out)
	require.Contains(t, out, "Semantic processing of module Libraries")
	require.Contains(t, out, "/opt/daidalos/library-path/sany/SequencesExt.tla")
	require.Contains(t, out, "/opt/daidalos/library-path/sany/Apalache.tla")
	require.NotContains(t, out, "Cannot find source file")
}

// ariadne-kadmou[sany-parse-error-exits-non-zero|tests|kadmos://oikos/scenarios/2026/11/SC-00050-a-sany-parse-error-exits-with-sanys-own-non-zero-status-in-pass-through.md]
func TestASANYParseErrorExitsNonZeroWithSANYsOwnStatus(t *testing.T) {
	fixtures := filepath.Join("testdata", "parse-error")

	_, out, code := runInImage(t, fixtures, "sany", "Broken.tla")
	_, direct, directCode := runContainer(t, fixtures, []string{"--entrypoint", "java"},
		[]string{"-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Broken.tla"})

	require.NotEqual(t, 0, code, out)
	require.Equal(t, directCode, code, "the container exits with SANY's own status; SANY run directly printed:\n%s", direct)
	require.Contains(t, out, "***Parse Error***")
	require.Contains(t, out, "at line 12, column")
	t.Logf("SANY's status for the parse error: %d", code)
}

// ariadne-kadmou[pluscal-leaves-the-configuration|tests|kadmos://oikos/scenarios/2026/11/SC-00006-the-pluscal-translator-leaves-the-configuration-and-no-old-file.md]
func TestThePlusCalTranslatorLeavesTheConfigurationAndNoOldFile(t *testing.T) {
	fixtures := filepath.Join("testdata", "stale-pluscal")
	stale, err := os.ReadFile(filepath.Join(fixtures, "Counter.tla"))
	require.NoError(t, err)
	cfg, err := os.ReadFile(filepath.Join(fixtures, "Counter.cfg"))
	require.NoError(t, err)

	model, out, code := runInImage(t, fixtures, "pcal", "Counter.tla")

	require.Equal(t, 0, code, out)
	translated, err := os.ReadFile(filepath.Join(model, "Counter.tla"))
	require.NoError(t, err)
	require.NotEqual(t, string(stale), string(translated))
	require.Contains(t, string(translated), "Again == ")
	after, err := os.ReadFile(filepath.Join(model, "Counter.cfg"))
	require.NoError(t, err)
	require.Equal(t, string(cfg), string(after))
	require.NoFileExists(t, filepath.Join(model, "Counter.old"))
}
