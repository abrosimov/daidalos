package supply

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/layout"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

func writeJar(t *testing.T, path string, files map[string]string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	f, err := os.Create(path)
	require.NoError(t, err)
	w := zip.NewWriter(f)
	for name, body := range files {
		entry, err := w.Create(name)
		require.NoError(t, err)
		_, err = io.WriteString(entry, body)
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	require.NoError(t, f.Close())
}

func module(name string, tools ...registryv0.Tool) *registryv0.Module {
	return &registryv0.Module{Name: name, Tool: tools}
}

func moduleNames(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	files := map[string]string{}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		require.NoError(t, err)
		files[e.Name()] = string(data)
	}
	return files
}

const (
	sany     = registryv0.Tool_TOOL_SANY
	tlc      = registryv0.Tool_TOOL_TLC
	apalache = registryv0.Tool_TOOL_APALACHE
	tlapm    = registryv0.Tool_TOOL_TLAPM
)

func TestBuildLibraryPathsCopiesExactlyTheModulesTheRegistryGivesEachTool(t *testing.T) {
	root := t.TempDir()
	writeJar(t, filepath.Join(root, "community-modules", "cm.jar"), map[string]string{
		"SequencesExt.tla": "sequences ext",
		"CSV.tla":          "csv",
		"Json.tla":         "community json",
	})
	writeJar(t, filepath.Join(root, "apalache", "apalache-0.62.4", "lib", "apalache.jar"), map[string]string{
		"tla2sany/StandardModules/Apalache.tla":   "apalache",
		"tla2sany/StandardModules/FiniteSets.tla": "apalache finite sets",
	})
	stdlib := filepath.Join(root, "tlapm", "tlapm", "lib", "tlapm", "stdlib")
	require.NoError(t, os.MkdirAll(stdlib, 0o755))
	for name, body := range map[string]string{"TLAPS.tla": "tlaps", "FiniteSets.tla": "tlapm finite sets"} {
		require.NoError(t, os.WriteFile(filepath.Join(stdlib, name), []byte(body), 0o644))
	}
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "standard-modules", Implicit: true, Pin: "tla2tools", Location: "tla2tools.jar!/tla2sany/StandardModules",
			Module: []*registryv0.Module{module("FiniteSets", sany, tlc, apalache, tlapm), module("Json", sany, tlc)}},
		{Name: "community-modules", Pin: "community-modules", Location: "cm.jar!/",
			Module: []*registryv0.Module{module("SequencesExt", sany, tlc, apalache), module("CSV", sany)}},
		{Name: "apalache", Pin: "apalache", Location: "apalache-0.62.4/lib/apalache.jar!/tla2sany/StandardModules",
			Module: []*registryv0.Module{module("Apalache", sany, tlc, apalache)}},
		{Name: "tlaps", Pin: "tlapm", Location: "tlapm/lib/tlapm/stdlib",
			Module: []*registryv0.Module{module("TLAPS", sany, tlc, tlapm)}},
	}}
	var log strings.Builder

	err := BuildLibraryPaths(root, reg, &log)

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"SequencesExt.tla": "sequences ext",
		"CSV.tla":          "csv",
		"Apalache.tla":     "apalache",
		"TLAPS.tla":        "tlaps",
	}, moduleNames(t, layout.LibraryPathDir(root, sany)))
	require.Equal(t, map[string]string{
		"SequencesExt.tla": "sequences ext",
		"Apalache.tla":     "apalache",
		"TLAPS.tla":        "tlaps",
	}, moduleNames(t, layout.LibraryPathDir(root, tlc)))
	require.NoDirExists(t, layout.LibraryPathDir(root, apalache))
	require.Contains(t, log.String(), "LibraryPath TOOL_SANY "+layout.LibraryPathDir(root, sany)+": community-modules 2, apalache 1, tlaps 1")
}

func TestBuildLibraryPathsStopsAtAModuleTheLocationDoesNotHold(t *testing.T) {
	root := t.TempDir()
	writeJar(t, filepath.Join(root, "community-modules", "cm.jar"), map[string]string{"CSV.tla": "csv"})
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "community-modules", Pin: "community-modules", Location: "cm.jar!/",
			Module: []*registryv0.Module{module("SequencesExt", sany)}},
	}}

	err := BuildLibraryPaths(root, reg, io.Discard)

	require.ErrorContains(t, err, `library "community-modules" for TOOL_SANY: module SequencesExt`)
}

func TestBuildLibraryPathsRefusesAModuleServedByTwoLibraries(t *testing.T) {
	root := t.TempDir()
	for _, pin := range []string{"one", "two"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, pin), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, pin, "Same.tla"), []byte(pin), 0o644))
	}
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "one", Pin: "one", Location: ".", Module: []*registryv0.Module{module("Same", sany)}},
		{Name: "two", Pin: "two", Location: ".", Module: []*registryv0.Module{module("Same", sany)}},
	}}

	err := BuildLibraryPaths(root, reg, io.Discard)

	require.ErrorContains(t, err, "module Same is served by two libraries")
}

func TestBuildLibraryPathsRefusesAModuleNameThatIsAPath(t *testing.T) {
	root := t.TempDir()
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "one", Pin: "one", Location: ".", Module: []*registryv0.Module{module("../Escape", sany)}},
	}}

	err := BuildLibraryPaths(root, reg, io.Discard)

	require.ErrorContains(t, err, `module name "../Escape" is not a TLA+ module name`)
}
