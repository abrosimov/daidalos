package registry

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

func servedNames(served []Served) map[string][]string {
	names := map[string][]string{}
	for _, s := range served {
		names[s.Library.GetName()] = s.Modules
	}
	return names
}

func TestTheRepositoryRegistryServesSANYTheThreeLibrariesBeyondTheStandardModules(t *testing.T) {
	reg, err := Load(filepath.Join("..", "..", "toolchain", "registry.txtpb"))
	require.NoError(t, err)

	served := servedNames(ServedOutsideTheTool(reg, registryv0.Tool_TOOL_SANY))

	require.Len(t, served, 3)
	require.Contains(t, served["community-modules"], "SequencesExt")
	require.Contains(t, served["apalache"], "Apalache")
	require.Contains(t, served["tlaps"], "TLAPS")
	for _, modules := range served {
		for _, standard := range []string{"Bags", "FiniteSets", "RealTime", "Json", "Naturals"} {
			require.False(t, slices.Contains(modules, standard), standard)
		}
	}
}

func TestServedOutsideTheToolListsOnlyTheModulesTheRegistryGivesThatTool(t *testing.T) {
	sany, apalache := registryv0.Tool_TOOL_SANY, registryv0.Tool_TOOL_APALACHE
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "standard-modules", Implicit: true, Module: []*registryv0.Module{{Name: "Naturals", Tool: []registryv0.Tool{sany}}}},
		{Name: "community-modules", Module: []*registryv0.Module{
			{Name: "SequencesExt", Tool: []registryv0.Tool{sany, apalache}},
			{Name: "CSV", Tool: []registryv0.Tool{sany}},
		}},
		{Name: "tlaps", Module: []*registryv0.Module{{Name: "TLAPS", Tool: []registryv0.Tool{registryv0.Tool_TOOL_TLAPM}}}},
	}}

	require.Equal(t, map[string][]string{"community-modules": {"SequencesExt", "CSV"}}, servedNames(ServedOutsideTheTool(reg, sany)))
	require.Equal(t, map[string][]string{"community-modules": {"SequencesExt"}}, servedNames(ServedOutsideTheTool(reg, apalache)))
	require.Empty(t, ServedOutsideTheTool(reg, registryv0.Tool_TOOL_TLC))
}

func TestARegistryFileWithAnUndeclaredFieldIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.txtpb")
	require.NoError(t, os.WriteFile(path, []byte(`library { name: "x" served_by: "sany" }`), 0o644))

	_, err := Load(path)

	require.ErrorContains(t, err, "does not conform to daidalos.registry.v0.LibraryRegistry")
}
