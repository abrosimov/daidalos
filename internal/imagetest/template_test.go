//go:build image

package imagetest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func templateDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repositoryRoot(t), "template")
}

// ariadne-kadmou[tlc-finds-the-template-contrast-violation|tests|kadmos://oikos/scenarios/2026/11/SC-00012-tlc-finds-the-template-contrast-violation-in-pass-through.md]
func TestTLCFindsTheTemplateContrastViolationInPassThrough(t *testing.T) {
	model, out, code := runInImage(t, templateDir(t), "tlc", "-config", "Counter_nolock.cfg", "Counter.tla")

	require.Equal(t, 12, code, out)
	require.Contains(t, out, "Invariant MutualExclusion is violated.")
	require.NoDirExists(t, filepath.Join(model, "states"))
	require.Empty(t, scratchOutsideBuild(t, model))
}

// ariadne-kadmou[template-specification-holds-under-tlc|tests|kadmos://oikos/scenarios/2026/11/SC-00013-the-template-specification-holds-under-tlc-in-pass-through.md]
func TestTheTemplateSpecificationHoldsUnderTLCInPassThrough(t *testing.T) {
	_, out, code := runInImage(t, templateDir(t), "tlc", "-config", "Counter.cfg", "Counter.tla")

	require.Equal(t, 0, code, out)
	require.Contains(t, out, "Model checking completed. No error has been found.")
	require.Contains(t, out, "136 distinct states found")
	require.NotContains(t, out, "Error:")
}

func TestEveryTemplateModuleParsesAndPlusCalLeavesCounterByteIdentical(t *testing.T) {
	template := templateDir(t)
	counter, err := os.ReadFile(filepath.Join(template, "Counter.tla"))
	require.NoError(t, err)

	for _, module := range []string{"Counter.tla", "Counter_proof.tla"} {
		t.Run(module, func(t *testing.T) {
			_, out, code := runInImage(t, template, "sany", module)

			require.Equal(t, 0, code, out)
		})
	}

	model, out, code := runInImage(t, template, "pcal", "Counter.tla")

	require.Equal(t, 0, code, out)
	translated, err := os.ReadFile(filepath.Join(model, "Counter.tla"))
	require.NoError(t, err)
	require.Equal(t, string(counter), string(translated))
}

func scratchOutsideBuild(t *testing.T, model string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(model, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".build" {
			return filepath.SkipDir
		}
		if d.Name() == "states" || strings.Contains(d.Name(), "_TTrace_") {
			found = append(found, path)
		}
		return nil
	})
	require.NoError(t, err)
	return found
}
