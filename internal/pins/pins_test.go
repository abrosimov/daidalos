package pins

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const digest = "7e53aa636dac8a3cb0533f343115c0548e03fc0ce5edc7739becf58d3d0fb84f"

func artefact(platform Platform, url, sha string) Artefact {
	return Artefact{Platform: platform, URL: url, SHA256: sha, Origin: OriginRelease}
}

func pin(name string, artefacts ...Artefact) *Pin {
	return &Pin{Name: name, Artefacts: artefacts}
}

func amd64(url string) Artefact {
	return artefact(LinuxAMD64, url, digest)
}

func repositoryPins(t *testing.T) *Set {
	t.Helper()
	set, err := Load(filepath.Join("..", "..", FileName))
	require.NoError(t, err)
	return set
}

func TestTheRepositoryPinsFileNamesItsPinsInTheOrderOfTheReports(t *testing.T) {
	var names []string
	for _, p := range repositoryPins(t).Pins {
		names = append(names, p.Name)
	}

	require.Equal(t, []string{"tla2tools", "apalache", "tlapm", "community-modules", "jdk", "quint"}, names)
}

func TestTheRepositoryPinsFileNamesAnArtefactOfEveryPinForLinuxAmd64(t *testing.T) {
	for _, p := range repositoryPins(t).Pins {
		_, err := ArtefactFor(p, LinuxAMD64)
		require.NoError(t, err, p.Name)
	}
}

func TestTheRepositoryPinsFileNamesAnArtefactOfEveryPinForLinuxArm64(t *testing.T) {
	builtPerPlatform := map[string]bool{"jdk": true, "quint": true, "tlapm": true}
	for _, p := range repositoryPins(t).Pins {
		arm64, err := ArtefactFor(p, LinuxARM64)
		require.NoError(t, err, p.Name)
		amd64, err := ArtefactFor(p, LinuxAMD64)
		require.NoError(t, err, p.Name)
		if builtPerPlatform[p.Name] {
			require.NotEqual(t, amd64.URL, arm64.URL, "%s is built per platform", p.Name)
			require.NotEqual(t, amd64.MirrorURL, arm64.MirrorURL, "%s is built per platform", p.Name)
			require.NotEqual(t, amd64.SHA256, arm64.SHA256, "%s is built per platform", p.Name)
			continue
		}
		require.Equal(t, amd64.URL, arm64.URL, "%s is platform-independent", p.Name)
		require.Equal(t, amd64.MirrorURL, arm64.MirrorURL, "%s is platform-independent", p.Name)
		require.Equal(t, amd64.SHA256, arm64.SHA256, "%s is platform-independent", p.Name)
	}
}

func TestTheRepositoryPinsFileGivesTheNativeBackEndsOfTlapmADigestPerPlatformAndItsJarsOne(t *testing.T) {
	tlapm, err := Find(repositoryPins(t), "tlapm")
	require.NoError(t, err)
	perPlatform := map[string]bool{"z3": true, "polyml": true, "gmp": true, "zenon": true, "ls4": true, "ptl_to_trp": true}
	jars := map[string]bool{"tla2tools": true, "community-modules": true}
	checked := 0
	for _, c := range tlapm.Components {
		if !perPlatform[c.Name] && !jars[c.Name] {
			continue
		}
		checked++
		amd64, err := ComponentFileSHA256For(tlapm, c, LinuxAMD64)
		require.NoError(t, err, c.Name)
		arm64, err := ComponentFileSHA256For(tlapm, c, LinuxARM64)
		require.NoError(t, err, c.Name)
		require.Regexp(t, `^[0-9a-f]{64}$`, amd64, c.Name)
		require.Regexp(t, `^[0-9a-f]{64}$`, arm64, c.Name)
		if perPlatform[c.Name] {
			require.NotEqual(t, amd64, arm64, "%s is built per platform", c.Name)
		} else {
			require.Equal(t, amd64, arm64, "%s is the same jar in both archives", c.Name)
		}
	}
	require.Equal(t, len(perPlatform)+len(jars), checked, "every component the test names is in the pin")
}

func TestTheRepositoryPinsFileNamesEveryComponentArtefactForBothPlatforms(t *testing.T) {
	quint, err := Find(repositoryPins(t), "quint")
	require.NoError(t, err)
	var carried []string
	for _, c := range quint.Components {
		if len(c.Artefacts) == 0 {
			continue
		}
		carried = append(carried, c.Name)
		for _, platform := range []Platform{LinuxAMD64, LinuxARM64} {
			_, err := ComponentArtefactFor(quint, c, platform)
			require.NoError(t, err)
		}
	}
	require.Equal(t, []string{"evaluator", "apalache"}, carried, "D-078: Quint carries its evaluator and its Apalache beside the binary")
}

func TestTheRepositoryPinsFileNamesTheBaseImageForBothPlatforms(t *testing.T) {
	set := repositoryPins(t)
	require.NotNil(t, set.BaseImage)
	require.Regexp(t, `^sha256:[0-9a-f]{64}$`, set.BaseImage.IndexDigest)

	for _, platform := range []Platform{LinuxAMD64, LinuxARM64} {
		ref, err := BaseImageFor(set, platform)
		require.NoError(t, err)
		name, digest, found := strings.Cut(ref, "@")
		require.True(t, found, ref)
		require.Equal(t, set.BaseImage.Name, name)
		require.Regexp(t, `^sha256:[0-9a-f]{64}$`, digest)
	}
}

// The pins file at the change that replaced toolchain/pins.txtpb holds every
// value master's code read from the txtpb, but for the tla2tools and tlapm
// pins that change refreshed. master-set.json is master's PinSet written in
// the shape of Set.
func TestThePinsFileHoldsEveryValueOfTheTxtpbItReplaced(t *testing.T) {
	dir := filepath.Join("testdata", "txtpb-equivalence")
	data, err := os.ReadFile(filepath.Join(dir, "master-set.json"))
	require.NoError(t, err)
	var want Set
	require.NoError(t, json.Unmarshal(data, &want))
	tla2tools, tlapm := want.Pins[0], want.Pins[2]
	require.Equal(t, []string{"tla2tools", "tlapm"}, []string{tla2tools.Name, tlapm.Name})
	tla2tools.Version = "2026.11.19.180144"
	tla2tools.Build.BuildID = "2026.11.19.180144"
	tla2tools.Build.PinnedOn = "2026-11-20"
	tla2tools.Banner = "TLC2 Version 2026.11.19.180144 (rev: bc1b506)"
	for i := range tla2tools.Artefacts {
		tla2tools.Artefacts[i].SHA256 = "fdffef247f563ef6edbfd44958d2a82db79e7564e07cb673262d896353fa6713"
	}
	tlapm.Build.BuildID = "44365053958"
	tlapm.Build.Commit = "9a52fafb00245ace0877ec8d91c4a09a7caa8061"
	tlapm.Build.PinnedOn = "2026-11-20"
	tlapm.Banner = "9a52faf"
	tlapm.Artefacts[0].SHA256 = "d9c06a04eb6b1b4192d3e22d5378143d09c9801414b9ad7ff6e918d34093c1f0"
	rebuilt := map[string]string{
		"zenon":      "3673300ace809a4d5b57a4027ffa7dbe29a67d86d121bd738e86ff4739605791",
		"ls4":        "7f9d2f543a419eec6dcc4fe34d36eac9174c214e91d9415285f571e8a6fa1f47",
		"ptl_to_trp": "f1b3ee27e5330a999c3d9122083df875839b4d31972e977862422ead4b23063c",
	}
	for i, c := range tlapm.Components {
		if sha, ok := rebuilt[c.Name]; ok {
			tlapm.Components[i].SHA256 = sha
		}
	}

	got, err := Load(filepath.Join(dir, FileName))

	require.NoError(t, err)
	require.Equal(t, &want, got)
}

func TestBaseImageForNamesTheManifestOfThePlatform(t *testing.T) {
	set := &Set{BaseImage: &BaseImage{Name: "ubuntu:24.04", Manifests: []ImageManifest{
		{Platform: LinuxAMD64, Digest: "sha256:" + digest},
	}}}

	got, err := BaseImageFor(set, LinuxAMD64)
	require.NoError(t, err)
	require.Equal(t, "ubuntu:24.04@sha256:"+digest, got)

	_, err = BaseImageFor(set, LinuxARM64)
	require.EqualError(t, err, "the base image ubuntu:24.04 has no manifest for linux/arm64")

	_, err = BaseImageFor(&Set{}, LinuxAMD64)
	require.EqualError(t, err, "the pins file names no base image")
}

func TestLoadNamesTheFileItCouldNotReadOrParse(t *testing.T) {
	dir := t.TempDir()

	_, err := Load(filepath.Join(dir, FileName))
	require.ErrorIs(t, err, fs.ErrNotExist)

	path := filepath.Join(dir, FileName)
	require.NoError(t, os.WriteFile(path, []byte("PINS=jdk\nPINS=jdk\n"), 0o600))
	_, err = Load(path)
	require.ErrorIs(t, err, ErrDuplicateKey)
	require.ErrorContains(t, err, "pins file "+path+": line 2")
}

func TestFindNamesThePinItLacks(t *testing.T) {
	set := &Set{Pins: []*Pin{pin("jdk")}}

	got, err := Find(set, "jdk")
	require.NoError(t, err)
	require.Same(t, set.Pins[0], got)

	_, err = Find(set, "tlapm")
	require.EqualError(t, err, `the pins file has no pin "tlapm"`)
}

func TestValidateRefusesAMalformedPinSet(t *testing.T) {
	tests := []struct {
		name string
		set  *Set
		want string
	}{
		{
			name: "a name used twice",
			set:  &Set{Pins: []*Pin{pin("jdk", amd64("https://a.example/x")), pin("jdk", amd64("https://a.example/y"))}},
			want: `pin "jdk" appears twice`,
		},
		{
			name: "a name that could leave the destination",
			set:  &Set{Pins: []*Pin{pin("../jdk", amd64("https://a.example/x"))}},
			want: "is not lowercase and hyphenated",
		},
		{
			name: "two artefacts for one platform",
			set:  &Set{Pins: []*Pin{pin("jdk", amd64("https://a.example/x"), amd64("https://a.example/y"))}},
			want: "two artefacts for linux/amd64",
		},
		{
			name: "an artefact without a platform",
			set:  &Set{Pins: []*Pin{pin("jdk", artefact(PlatformUnspecified, "https://a.example/x", digest))}},
			want: "artefact with platform",
		},
		{
			name: "a digest in upper case",
			set:  &Set{Pins: []*Pin{pin("jdk", artefact(LinuxAMD64, "https://a.example/x", strings.ToUpper(digest)))}},
			want: "is not 64 lowercase hex digits",
		},
		{
			name: "a plain http URL",
			set:  &Set{Pins: []*Pin{pin("jdk", amd64("http://a.example/x"))}},
			want: "is not an https URL",
		},
		{
			name: "a plain http mirror URL",
			set: &Set{Pins: []*Pin{pin("jdk",
				Artefact{Platform: LinuxAMD64, URL: "https://a.example/x", MirrorURL: "http://m.example/x", SHA256: digest, Origin: OriginRelease})}},
			want: `mirror_url "http://m.example/x" is not an https URL`,
		},
		{
			name: "an artefact without an origin",
			set:  &Set{Pins: []*Pin{pin("jdk", Artefact{Platform: LinuxAMD64, URL: "https://a.example/x", SHA256: digest})}},
			want: `pin "jdk": artefact for linux/amd64: origin "" is neither release nor built-from-source`,
		},
		{
			name: "a licence text outside the pin's directory",
			set:  &Set{Pins: []*Pin{{Name: "jdk", LicenceTexts: []LicenceText{{Path: "../tlapm/LICENSE"}}}}},
			want: `pin "jdk": licence_text path "../tlapm/LICENSE" is not a relative path inside the pin's directory`,
		},
		{
			name: "a jar member outside the jar",
			set:  &Set{Pins: []*Pin{{Name: "jdk", LicenceTexts: []LicenceText{{Path: "a.jar!//etc/passwd"}}}}},
			want: `licence_text path "a.jar!//etc/passwd" is not a relative path inside the pin's directory`,
		},
		{
			name: "a component's licence text with an absolute repository file",
			set: &Set{Pins: []*Pin{{Name: "tlapm", Components: []Component{{Name: "z3",
				LicenceTexts: []LicenceText{{RepositoryFile: "/etc/passwd"}}}}}}},
			want: `pin "tlapm" component "z3": licence_text repository_file "/etc/passwd" is not a relative path inside toolchain/licences`,
		},
		{
			name: "a licence text with no source",
			set:  &Set{Pins: []*Pin{{Name: "jdk", LicenceTexts: []LicenceText{{}}}}},
			want: "licence_text names neither a path nor a repository_file",
		},
		{
			name: "a licence text with both sources",
			set:  &Set{Pins: []*Pin{{Name: "jdk", LicenceTexts: []LicenceText{{Path: "home/NOTICE", RepositoryFile: "jdk/NOTICE"}}}}},
			want: `licence_text names both the path "home/NOTICE" and the repository_file "jdk/NOTICE"`,
		},
		{
			name: "a base image digest without its algorithm",
			set: &Set{BaseImage: &BaseImage{Name: "ubuntu:24.04", Manifests: []ImageManifest{
				{Platform: LinuxAMD64, Digest: digest}}}},
			want: `base_image: manifest for linux/amd64: digest "` + digest + `" is not sha256:<64 lowercase hex digits>`,
		},
		{
			name: "a base index digest without its algorithm",
			set:  &Set{BaseImage: &BaseImage{Name: "ubuntu:24.04", IndexDigest: digest}},
			want: `base_image: index_digest "` + digest + `" is not sha256:<64 lowercase hex digits>`,
		},
		{
			name: "two base manifests for one platform",
			set: &Set{BaseImage: &BaseImage{Name: "ubuntu:24.04", Manifests: []ImageManifest{
				{Platform: LinuxAMD64, Digest: "sha256:" + digest},
				{Platform: LinuxAMD64, Digest: "sha256:" + digest}}}},
			want: "base_image: two manifests for linux/amd64",
		},
		{
			name: "a base image without a name",
			set:  &Set{BaseImage: &BaseImage{}},
			want: "base_image: name is empty",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, Validate(tt.set), tt.want)
		})
	}
}

func TestValidateAcceptsBothOrigins(t *testing.T) {
	built := amd64("https://a.example/x")
	built.Origin = OriginBuiltFromSource

	require.NoError(t, Validate(&Set{Pins: []*Pin{pin("jdk", amd64("https://a.example/x")), pin("tlapm", built)}}))
}

func archivePin(artefacts []Artefact, c Component) *Set {
	return &Set{Pins: []*Pin{{Name: "tlapm", Artefacts: artefacts, Components: []Component{c}}}}
}

func bothPlatforms() []Artefact {
	return []Artefact{amd64("https://a.example/x86_64.tgz"), artefact(LinuxARM64, "https://a.example/aarch64.tgz", otherDigest)}
}

func TestValidateAcceptsAFileDigestForEveryPlatformTheArchiveHasAnArtefactFor(t *testing.T) {
	both := Component{Name: "z3", Path: "bin/z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}, {LinuxARM64, otherDigest}}}
	require.NoError(t, Validate(archivePin(bothPlatforms(), both)))

	one := Component{Name: "z3", Path: "bin/z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}}}
	require.NoError(t, Validate(archivePin([]Artefact{amd64("https://a.example/x86_64.tgz")}, one)))

	single := Component{Name: "tla2tools", Path: "bin/tla2tools.jar", SHA256: digest}
	require.NoError(t, Validate(archivePin(bothPlatforms(), single)))
}

func TestValidateRefusesAMalformedFileDigestOfAComponent(t *testing.T) {
	good := []PlatformDigest{{LinuxAMD64, digest}, {LinuxARM64, otherDigest}}
	beside := []Artefact{amd64("https://a.example/z3.tgz"), artefact(LinuxARM64, "https://a.example/z3-arm64.tgz", otherDigest)}
	tests := []struct {
		name      string
		artefacts []Artefact
		component Component
		want      string
	}{
		{
			name:      "both one digest for every platform and a digest per platform",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", SHA256: digest, PlatformSHA256: good},
			want:      `pin "tlapm" component "z3": names both one sha256 for every platform and a sha256 per platform`,
		},
		{
			name:      "a digest per platform on a component with a download of its own",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", Path: "bin/z3", Artefacts: beside, PlatformSHA256: good},
			want:      `pin "tlapm" component "z3": names a sha256 per platform of a file inside the pin's artefact, but is carried beside it, verified by its own artefacts`,
		},
		{
			name:      "a digest for a platform that is not named",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}, {PlatformUnspecified, digest}}},
			want:      `pin "tlapm" component "z3": sha256 with platform 0`,
		},
		{
			name:      "two digests for one platform",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}, {LinuxAMD64, digest}, {LinuxARM64, otherDigest}}},
			want:      `pin "tlapm" component "z3": two sha256 for linux/amd64`,
		},
		{
			name:      "a digest in upper case for one platform",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}, {LinuxARM64, strings.ToUpper(otherDigest)}}},
			want:      `pin "tlapm" component "z3": sha256 for linux/arm64 "` + strings.ToUpper(otherDigest) + `" is not 64 lowercase hex digits`,
		},
		{
			name:      "an empty digest for one platform",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, ""}, {LinuxARM64, otherDigest}}},
			want:      `pin "tlapm" component "z3": sha256 for linux/amd64 "" is not 64 lowercase hex digits`,
		},
		{
			name:      "a digest for a platform the pin has no artefact for",
			artefacts: []Artefact{amd64("https://a.example/x86_64.tgz")},
			component: Component{Name: "z3", PlatformSHA256: good},
			want:      `pin "tlapm" component "z3": sha256 for linux/arm64, where the pin has no artefact`,
		},
		{
			name:      "no digest for a platform the pin has an artefact for",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", PlatformSHA256: good[:1]},
			want:      `pin "tlapm" component "z3": no sha256 for linux/arm64, where the pin has an artefact; TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64 names it`,
		},
		{
			name:      "a single digest too short",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", SHA256: digest[:63]},
			want:      `pin "tlapm" component "z3": sha256 "` + digest[:63] + `" is not 64 lowercase hex digits`,
		},
		{
			name:      "a single digest in upper case",
			artefacts: bothPlatforms(),
			component: Component{Name: "z3", SHA256: strings.ToUpper(digest)},
			want:      `pin "tlapm" component "z3": sha256 "` + strings.ToUpper(digest) + `" is not 64 lowercase hex digits`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.EqualError(t, Validate(archivePin(tt.artefacts, tt.component)), tt.want)
		})
	}
}

func TestComponentFileSHA256ForGivesTheDigestOfThePlatformTheSingleDigestOrNone(t *testing.T) {
	perPlatform := Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}, {LinuxARM64, otherDigest}}}
	single := Component{Name: "tla2tools", SHA256: digest}
	none := Component{Name: "isabelle"}
	tlapm := &Pin{Name: "tlapm"}

	tests := []struct {
		name      string
		component Component
		platform  Platform
		want      string
	}{
		{"a digest per platform, amd64", perPlatform, LinuxAMD64, digest},
		{"a digest per platform, arm64", perPlatform, LinuxARM64, otherDigest},
		{"a single digest, amd64", single, LinuxAMD64, digest},
		{"a single digest, arm64", single, LinuxARM64, digest},
		{"no digest, amd64", none, LinuxAMD64, ""},
		{"no digest, arm64", none, LinuxARM64, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComponentFileSHA256For(tlapm, tt.component, tt.platform)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestComponentFileSHA256ForNamesThePlatformAComponentWithADigestPerPlatformLacks(t *testing.T) {
	c := Component{Name: "z3", PlatformSHA256: []PlatformDigest{{LinuxAMD64, digest}}}

	got, err := ComponentFileSHA256For(&Pin{Name: "tlapm"}, c, LinuxARM64)

	require.EqualError(t, err, `pin "tlapm" component "z3" has no sha256 for linux/arm64`)
	require.Empty(t, got)
}

func TestArtefactForNamesThePinAndThePlatformItLacks(t *testing.T) {
	_, err := ArtefactFor(pin("jdk", amd64("https://a.example/x")), LinuxARM64)

	require.EqualError(t, err, `pin "jdk" has no artefact for linux/arm64`)
}

func TestParsePlatformAcceptsOnlyTheNamedPlatforms(t *testing.T) {
	for _, platform := range []Platform{LinuxAMD64, LinuxARM64} {
		got, err := ParsePlatform(PlatformName(platform))
		require.NoError(t, err)
		require.Equal(t, platform, got)
	}

	for _, name := range []string{"darwin/arm64", "linux/arm64/v8", "LINUX/AMD64", "linux_amd64", ""} {
		_, err := ParsePlatform(name)
		require.Error(t, err, name)
	}
}
