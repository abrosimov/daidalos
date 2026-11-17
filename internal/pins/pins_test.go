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

func TestTheRepositoryPinsFileNamesEveryArtefactForLinuxArm64ButTlapm(t *testing.T) {
	set, err := Load(filepath.Join("..", "..", "toolchain", "pins.txtpb"))
	require.NoError(t, err)

	var missing []string
	for _, p := range set.GetPin() {
		arm64, err := ArtefactFor(p, pinsv0.Platform_PLATFORM_LINUX_ARM64)
		if err != nil {
			missing = append(missing, p.GetName())
			continue
		}
		amd64, err := ArtefactFor(p, pinsv0.Platform_PLATFORM_LINUX_AMD64)
		require.NoError(t, err)
		if p.GetName() == "jdk" {
			require.NotEqual(t, amd64.GetSha256(), arm64.GetSha256(), "the JDK is built per platform")
			continue
		}
		require.Equal(t, amd64.GetUrl(), arm64.GetUrl(), "%s is platform-independent", p.GetName())
		require.Equal(t, amd64.GetMirrorUrl(), arm64.GetMirrorUrl(), "%s is platform-independent", p.GetName())
		require.Equal(t, amd64.GetSha256(), arm64.GetSha256(), "%s is platform-independent", p.GetName())
	}
	require.Equal(t, []string{"tlapm"}, missing, "only tlapm waits for the fork's release (WS-00023)")
}

func TestBaseImageForNamesTheManifestOfThePlatform(t *testing.T) {
	set := &pinsv0.PinSet{BaseImage: &pinsv0.BaseImage{Name: "ubuntu:24.04", Manifest: []*pinsv0.ImageManifest{
		{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Digest: "sha256:" + digest},
	}}}

	got, err := BaseImageFor(set, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	require.NoError(t, err)
	require.Equal(t, "ubuntu:24.04@sha256:"+digest, got)

	_, err = BaseImageFor(set, pinsv0.Platform_PLATFORM_LINUX_ARM64)
	require.EqualError(t, err, "the base image ubuntu:24.04 has no manifest for linux/arm64")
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
		{
			name: "a licence text outside the pin's directory",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "jdk", LicenceText: []*pinsv0.LicenceText{
				{Source: &pinsv0.LicenceText_Path{Path: "../tlapm/LICENSE"}}}}}},
			want: `pin "jdk": licence_text path "../tlapm/LICENSE" is not a relative path inside the pin's directory`,
		},
		{
			name: "a jar member outside the jar",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "jdk", LicenceText: []*pinsv0.LicenceText{
				{Source: &pinsv0.LicenceText_Path{Path: "a.jar!//etc/passwd"}}}}}},
			want: `licence_text path "a.jar!//etc/passwd" is not a relative path inside the pin's directory`,
		},
		{
			name: "a component's licence text with an absolute repository file",
			set: &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "tlapm", Component: []*pinsv0.Component{{Name: "z3", LicenceText: []*pinsv0.LicenceText{
				{Source: &pinsv0.LicenceText_RepositoryFile{RepositoryFile: "/etc/passwd"}}}}}}}},
			want: `pin "tlapm" component "z3": licence_text repository_file "/etc/passwd" is not a relative path inside toolchain/licences`,
		},
		{
			name: "a licence text with no source",
			set:  &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "jdk", LicenceText: []*pinsv0.LicenceText{{}}}}},
			want: "licence_text names neither a path nor a repository_file",
		},
		{
			name: "a base image digest without its algorithm",
			set: &pinsv0.PinSet{BaseImage: &pinsv0.BaseImage{Name: "ubuntu:24.04", Manifest: []*pinsv0.ImageManifest{
				{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Digest: digest}}}},
			want: `base_image: manifest for linux/amd64: digest "` + digest + `" is not sha256:<64 lowercase hex digits>`,
		},
		{
			name: "two base manifests for one platform",
			set: &pinsv0.PinSet{BaseImage: &pinsv0.BaseImage{Name: "ubuntu:24.04", Manifest: []*pinsv0.ImageManifest{
				{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Digest: "sha256:" + digest},
				{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Digest: "sha256:" + digest}}}},
			want: "base_image: two manifests for linux/amd64",
		},
		{
			name: "a base image without a name",
			set:  &pinsv0.PinSet{BaseImage: &pinsv0.BaseImage{}},
			want: "base_image: name is empty",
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
