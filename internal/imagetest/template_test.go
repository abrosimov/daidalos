//go:build image

package imagetest

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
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

	for _, module := range []string{"Counter.tla", "ApaCounterMin.tla", "Counter_proof.tla"} {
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

// templateFiles are the template's own files, as the image holds them: every
// file of template/ outside the tools' scratch, slash-separated and sorted,
// with the sha256 of each.
func templateFiles(t *testing.T) ([]string, map[string]string) {
	t.Helper()
	dir := templateDir(t)
	var names []string
	sums := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".build", ".tlacache", "states", "_apalache-out"}, d.Name()) {
			return filepath.SkipDir
		}
		if d.IsDir() || strings.Contains(d.Name(), "_TTrace_") {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		names = append(names, filepath.ToSlash(rel))
		sums[filepath.ToSlash(rel)] = fmt.Sprintf("%x", sha256.Sum256(data))
		return nil
	}))
	return names, sums
}

// ariadne-kadmou[image-copies-the-template-into-an-empty-directory|tests|kadmos://oikos/scenarios/2026/11/SC-00026-the-image-copies-the-template-into-an-empty-directory.md]
// ariadne-kadmou[template-files-belong-to-the-owner|tests|kadmos://oikos/invariants/2026/10/INV-00012-files-a-run-creates-belong-to-the-directorys-owner.md#Statement]
func TestTheImageCopiesTheTemplateIntoAnEmptyDirectory(t *testing.T) {
	ctx := context.Background()
	volume := ownedVolume(t, t.TempDir())
	names, sums := templateFiles(t)

	// volume-nocopy: Docker fills an empty volume from the image on mount and
	// resets its root to root's ownership, which a bind mount never does.
	out, err := docker(ctx, "run", "--rm", "--platform", platform, "--network", "none",
		"--mount", "type=volume,source="+volume+",target=/model,volume-nocopy=true", "--workdir", "/model", image(), "template")

	require.NoError(t, err, out)
	require.Equal(t, strings.Join(names, "\n")+"\n", out)
	owners, err := helper(ctx, volume, nil, "find", "/model", "-printf", "%U:%G %y %P\n")
	require.NoError(t, err, owners)
	var copied []string
	for _, line := range strings.Split(strings.TrimSpace(owners), "\n") {
		owner, entry, _ := strings.Cut(line, " ")
		require.Equal(t, callerUID+":"+callerGID, owner, "%s", entry)
		if kind, name, _ := strings.Cut(entry, " "); kind == "f" {
			copied = append(copied, name)
		}
	}
	slices.Sort(copied)
	require.Equal(t, names, copied, "the directory holds the template's files and nothing else")
	listing, err := helper(ctx, volume, []string{"--workdir", "/model"}, "sha256sum", names...)
	require.NoError(t, err, listing)
	for _, line := range strings.Split(strings.TrimSpace(listing), "\n") {
		sum, name, _ := strings.Cut(line, "  ")
		require.Equal(t, sums[name], sum, "%s is the template's", name)
	}
}

func TestTheImageCopiesTheTemplateIntoANewDirectoryGivenAsArgument(t *testing.T) {
	names, sums := templateFiles(t)
	model := t.TempDir()

	out, code := runMounted(t, model, "/model", "/model", nil, []string{"template", "models/counter"})

	require.Equal(t, 0, code, out)
	require.Equal(t, strings.Join(names, "\n")+"\n", out)
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(model, "models", "counter", filepath.FromSlash(name)))
		require.NoError(t, err)
		require.Equal(t, sums[name], fmt.Sprintf("%x", sha256.Sum256(data)), name)
	}
}

// ariadne-kadmou[template-refuses-an-occupied-target|tests|kadmos://oikos/requirements/2026/10/REQ-00023-ship-a-template-model-directory.md]
func TestTheImageRefusesToCopyTheTemplateOverAFileItWouldWriteAndLeavesTheTargetUnchanged(t *testing.T) {
	model := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(model, "Counter.tla"), []byte("---- MODULE Counter ----\n\\* mine\n====\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(model, "notes.md"), []byte("mine\n"), 0o644))
	before := snapshot(t, model)

	out, code := runMounted(t, model, "/model", "/model", nil, []string{"template"})

	require.Equal(t, int(execution.ExitCopyRefused), code, out)
	require.Equal(t, "daidalos: error: /model already holds Counter.tla, which the template would write; nothing was written, so that no file of yours is overwritten\n", out)
	require.Equal(t, before, snapshot(t, model))
	require.NoDirExists(t, filepath.Join(model, execution.ScratchDir))
}

func TestTheImageRefusesATargetOutsideTheMountWithTheUsageCode(t *testing.T) {
	out, code := runMounted(t, t.TempDir(), "/model", "/model", nil, []string{"template", "/srv/counter"})

	require.Equal(t, int(execution.ExitUsage), code, out)
	require.Equal(t, "daidalos: error: /srv/counter lies outside the mount /model, so the copy would be lost with the container; name a directory inside it\n", out)
}

// ariadne-kadmou[template-validates-with-no-finding|tests|kadmos://oikos/scenarios/2026/11/SC-00027-the-template-validates-with-no-finding.md]
func TestTheTemplateValidatesWithNoFinding(t *testing.T) {
	model := t.TempDir()
	copyDir(t, templateDir(t), model)

	out, code := validateModel(t, model)

	require.Equal(t, 0, code, out)
	require.Empty(t, out)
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
