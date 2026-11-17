package pins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

const digest = "7e53aa636dac8a3cb0533f343115c0548e03fc0ce5edc7739becf58d3d0fb84f"

func artefact(platform pinsv0.Platform, url, sha string) *pinsv0.Artefact {
	return &pinsv0.Artefact{Platform: platform, Url: url, Sha256: sha}
}

func pin(name string, artefacts ...*pinsv0.Artefact) *pinsv0.Pin {
	return &pinsv0.Pin{Name: name, Artefact: artefacts}
}

func amd64(url string) *pinsv0.Artefact {
	return artefact(pinsv0.Platform_PLATFORM_LINUX_AMD64, url, digest)
}

func TestTheRepositoryPinsFileNamesAnArtefactOfEveryPinForLinuxAmd64(t *testing.T) {
	set, err := Load(filepath.Join("..", "..", "toolchain", "pins.txtpb"))
	require.NoError(t, err)

	names := map[string]bool{}
	for _, p := range set.GetPin() {
		names[p.GetName()] = true
		_, err := ArtefactFor(p, pinsv0.Platform_PLATFORM_LINUX_AMD64)
		require.NoError(t, err, p.GetName())
	}
	require.Equal(t, map[string]bool{"tla2tools": true, "apalache": true, "tlapm": true, "community-modules": true, "jdk": true}, names)
}

func TestAPinsFileWithAnUndeclaredFieldIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pins.txtpb")
	require.NoError(t, os.WriteFile(path, []byte(`pin { name: "jdk" colour: "red" }`), 0o600))

	_, err := Load(path)

	require.ErrorContains(t, err, "does not conform to daidalos.pins.v0.PinSet")
}

func TestValidateRefusesAMalformedPinSet(t *testing.T) {
	tests := []struct {
		name string
		set  *pinsv0.PinSet
		want string
	}{
		{
			name: "a name used twice",
			set:  &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk", amd64("https://a.example/x")), pin("jdk", amd64("https://a.example/y"))}},
			want: `pin "jdk" appears twice`,
		},
		{
			name: "a name that could leave the destination",
			set:  &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("../jdk", amd64("https://a.example/x"))}},
			want: "is not lowercase and hyphenated",
		},
		{
			name: "two artefacts for one platform",
			set:  &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk", amd64("https://a.example/x"), amd64("https://a.example/y"))}},
			want: "two artefacts for linux/amd64",
		},
		{
			name: "an artefact without a platform",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk",
				artefact(pinsv0.Platform_PLATFORM_UNSPECIFIED, "https://a.example/x", digest))}},
			want: "artefact with platform PLATFORM_UNSPECIFIED",
		},
		{
			name: "a digest in upper case",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk",
				artefact(pinsv0.Platform_PLATFORM_LINUX_AMD64, "https://a.example/x", strings.ToUpper(digest)))}},
			want: "is not 64 lowercase hex digits",
		},
		{
			name: "a plain http URL",
			set:  &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk", amd64("http://a.example/x"))}},
			want: "is not an https URL",
		},
		{
			name: "a plain http mirror URL",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin("jdk",
				&pinsv0.Artefact{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Url: "https://a.example/x", MirrorUrl: "http://m.example/x", Sha256: digest})}},
			want: `mirror_url "http://m.example/x" is not an https URL`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, Validate(tt.set), tt.want)
		})
	}
}

func TestArtefactForNamesThePinAndThePlatformItLacks(t *testing.T) {
	_, err := ArtefactFor(pin("jdk", amd64("https://a.example/x")), pinsv0.Platform_PLATFORM_LINUX_ARM64)

	require.EqualError(t, err, `pin "jdk" has no artefact for linux/arm64`)
}

func TestParsePlatformAcceptsOnlyTheNamedPlatforms(t *testing.T) {
	got, err := ParsePlatform("linux/amd64")
	require.NoError(t, err)
	require.Equal(t, pinsv0.Platform_PLATFORM_LINUX_AMD64, got)

	_, err = ParsePlatform("darwin/arm64")
	require.Error(t, err)
}
