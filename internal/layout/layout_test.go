package layout

import (
	"testing"

	"github.com/stretchr/testify/require"

	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

func TestResolveLocationResolvesADirectoryOrAJarRelativeToThePinsDirectory(t *testing.T) {
	tests := []struct {
		pin      string
		location string
		want     Location
	}{
		{"tlapm", "tlapm/lib/tlapm/stdlib", Location{Dir: "/opt/daidalos/tlapm/tlapm/lib/tlapm/stdlib"}},
		{"community-modules", "CommunityModules-deps.jar!/", Location{Jar: "/opt/daidalos/community-modules/CommunityModules-deps.jar", Dir: ""}},
		{"apalache", "apalache-0.62.4/lib/apalache.jar!/tla2sany/StandardModules", Location{Jar: "/opt/daidalos/apalache/apalache-0.62.4/lib/apalache.jar", Dir: "tla2sany/StandardModules"}},
	}
	for _, tt := range tests {
		t.Run(tt.location, func(t *testing.T) {
			got, err := ResolveLocation(Root, tt.pin, tt.location)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestResolveLocationRefusesALocationOutsideThePinsDirectory(t *testing.T) {
	for _, location := range []string{"", "../jdk", "/etc", "../other.jar!/", "a/../../b"} {
		_, err := ResolveLocation(Root, "tlapm", location)

		require.Error(t, err, location)
	}
}

func TestArtefactFileNameIsTheLastElementOfTheURLPath(t *testing.T) {
	name, err := ArtefactFileName("https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5%2B8/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz")
	require.NoError(t, err)
	require.Equal(t, "OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz", name)
	require.True(t, IsArchive(name))
	require.False(t, IsArchive("tla2tools.jar"))

	_, err = ArtefactFileName("https://example.org/")
	require.Error(t, err)
}

func TestLibraryPathDirIsNamedAfterTheTool(t *testing.T) {
	require.Equal(t, "/opt/daidalos/library-path/sany", LibraryPathDir(Root, registryv0.Tool_TOOL_SANY))
	require.Equal(t, "/opt/daidalos/library-path/tlc", LibraryPathDir(Root, registryv0.Tool_TOOL_TLC))
}
