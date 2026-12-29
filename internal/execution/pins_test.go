package execution

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/layout"
	"github.com/abrosimov/daidalos/internal/pins"
)

var (
	z3AMD64Bytes = []byte("z3 built for amd64")
	z3ARM64Bytes = []byte("z3 built for arm64")
	jarBytes     = []byte("the jar both archives carry")
)

// archiveOfTlapm lays out the installed tlapm pin whose z3 is built per
// platform, whose jar is one file for every platform and whose Isabelle
// install has no digest, and returns the root and the pins file's set.
func archiveOfTlapm(t *testing.T, z3 []byte) (string, *pins.Set) {
	t.Helper()
	root := t.TempDir()
	dir := layout.PinDir(root, "tlapm")
	writeFile(t, filepath.Join(dir, "tlapm", "lib", "z3"), z3)
	writeFile(t, filepath.Join(dir, "tlapm", "lib", "tla2tools.jar"), jarBytes)
	set, err := pins.Parse([]byte("PINS=tlapm\n" +
		"TLAPM_URL_linux_amd64=https://example.org/tlapm-x86_64.tar.gz\n" +
		"TLAPM_SHA256_linux_amd64=" + sha([]byte("amd64 archive")) + "\n" +
		"TLAPM_ORIGIN_linux_amd64=release\n" +
		"TLAPM_URL_linux_arm64=https://example.org/tlapm-aarch64.tar.gz\n" +
		"TLAPM_SHA256_linux_arm64=" + sha([]byte("arm64 archive")) + "\n" +
		"TLAPM_ORIGIN_linux_arm64=release\n" +
		"TLAPM_COMPONENTS=z3 tla2tools isabelle\n" +
		"TLAPM_COMPONENT_Z3_PATH=tlapm/lib/z3\n" +
		"TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64=" + sha(z3AMD64Bytes) + "\n" +
		"TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64=" + sha(z3ARM64Bytes) + "\n" +
		"TLAPM_COMPONENT_TLA2TOOLS_PATH=tlapm/lib/tla2tools.jar\n" +
		"TLAPM_COMPONENT_TLA2TOOLS_SHA256=" + sha(jarBytes) + "\n" +
		"TLAPM_COMPONENT_ISABELLE_PATH=tlapm/lib/Isabelle\n"))
	require.NoError(t, err)
	return root, set
}

func TestCheckPinsAcceptsTheFileOfThePlatformAFileDigestPerPlatformNames(t *testing.T) {
	tests := []struct {
		platform pins.Platform
		z3       []byte
	}{
		{pins.LinuxAMD64, z3AMD64Bytes},
		{pins.LinuxARM64, z3ARM64Bytes},
	}
	for _, tt := range tests {
		t.Run(pins.PlatformName(tt.platform), func(t *testing.T) {
			root, set := archiveOfTlapm(t, tt.z3)

			require.NoError(t, CheckPins(root, set, tt.platform, TLAPS))
		})
	}
}

func TestCheckPinsRefusesTheFileOfAnotherPlatformNamingTheDigestOfThisOne(t *testing.T) {
	tests := []struct {
		platform pins.Platform
		z3       []byte
		want     []byte
	}{
		{pins.LinuxARM64, z3AMD64Bytes, z3ARM64Bytes},
		{pins.LinuxAMD64, z3ARM64Bytes, z3AMD64Bytes},
	}
	for _, tt := range tests {
		t.Run(pins.PlatformName(tt.platform), func(t *testing.T) {
			root, set := archiveOfTlapm(t, tt.z3)

			err := CheckPins(root, set, tt.platform, TLAPS)

			var mismatch *PinMismatchError
			require.ErrorAs(t, err, &mismatch)
			require.Equal(t, "tlapm", mismatch.Pin)
			require.Equal(t, filepath.Join(layout.PinDir(root, "tlapm"), "tlapm", "lib", "z3"), mismatch.File)
			require.Equal(t, sha(tt.want), mismatch.Want)
			require.Equal(t, sha(tt.z3), mismatch.Got)
		})
	}
}

func TestCheckPinsChecksASingleFileDigestOnEveryPlatform(t *testing.T) {
	for _, platform := range []pins.Platform{pins.LinuxAMD64, pins.LinuxARM64} {
		t.Run(pins.PlatformName(platform), func(t *testing.T) {
			z3 := map[pins.Platform][]byte{pins.LinuxAMD64: z3AMD64Bytes, pins.LinuxARM64: z3ARM64Bytes}[platform]
			root, set := archiveOfTlapm(t, z3)
			jar := filepath.Join(layout.PinDir(root, "tlapm"), "tlapm", "lib", "tla2tools.jar")
			writeFile(t, jar, []byte("another jar"))

			err := CheckPins(root, set, platform, TLAPS)

			var mismatch *PinMismatchError
			require.ErrorAs(t, err, &mismatch)
			require.Equal(t, jar, mismatch.File)
			require.Equal(t, sha(jarBytes), mismatch.Want)
		})
	}
}

func TestCheckPinsDoesNotReadAFileTheComponentGivesNoDigestFor(t *testing.T) {
	root, set := archiveOfTlapm(t, z3ARM64Bytes)

	require.NoFileExists(t, filepath.Join(layout.PinDir(root, "tlapm"), "tlapm", "lib", "Isabelle"))
	require.NoError(t, CheckPins(root, set, pins.LinuxARM64, TLAPS))
}

func TestCheckPinsRefusesAMissingFileOfAComponentNamingIt(t *testing.T) {
	root, set := archiveOfTlapm(t, z3ARM64Bytes)
	z3 := filepath.Join(layout.PinDir(root, "tlapm"), "tlapm", "lib", "z3")
	require.NoError(t, os.Remove(z3))

	err := CheckPins(root, set, pins.LinuxARM64, TLAPS)

	require.ErrorIs(t, err, fs.ErrNotExist)
	require.ErrorContains(t, err, "InvocationRefused pin \"tlapm\"")
	require.ErrorContains(t, err, z3)
	var mismatch *PinMismatchError
	require.False(t, errors.As(err, &mismatch))
}

func TestCheckPinsRefusesAPlatformTheComponentGivesNoFileDigestFor(t *testing.T) {
	root, set := archiveOfTlapm(t, z3ARM64Bytes)
	z3 := &set.Pins[0].Components[0]
	z3.PlatformSHA256 = z3.PlatformSHA256[:1]

	err := CheckPins(root, set, pins.LinuxARM64, TLAPS)

	require.ErrorContains(t, err, `InvocationRefused: pin "tlapm" component "z3" has no sha256 for linux/arm64`)
	var mismatch *PinMismatchError
	require.False(t, errors.As(err, &mismatch))
}

func TestCheckPinsRefusesAPlatformThePinHasNoArtefactFor(t *testing.T) {
	root, set := archiveOfTlapm(t, z3ARM64Bytes)
	set.Pins[0].Artefacts = set.Pins[0].Artefacts[:1]

	err := CheckPins(root, set, pins.LinuxARM64, TLAPS)

	require.EqualError(t, err, `InvocationRefused: pin "tlapm" has no artefact for linux/arm64`)
}
