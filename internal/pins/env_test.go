package pins

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const otherDigest = "fdffef247f563ef6edbfd44958d2a82db79e7564e07cb673262d896353fa6713"

// jdkAMD64 is the three keys that give the jdk pin a linux/amd64 artefact.
const jdkAMD64 = "JDK_URL_linux_amd64=https://a.example/jdk.tgz\n" +
	"JDK_SHA256_linux_amd64=" + digest + "\n" +
	"JDK_ORIGIN_linux_amd64=release\n"

const oneJDK = "PINS=jdk\n" + jdkAMD64

func parse(t *testing.T, text string) *Set {
	t.Helper()
	set, err := Parse([]byte(text))
	require.NoError(t, err)
	return set
}

func TestParseIgnoresBlankAndCommentLines(t *testing.T) {
	text := "# The pins.\n\nPINS=jdk\n\n# JDK_VERSION=1 is a comment, not a key\n#\n" + jdkAMD64 + "\n\n"

	require.Equal(t, parse(t, oneJDK), parse(t, text))
}

func TestParseAcceptsCRLFLineEnds(t *testing.T) {
	text := oneJDK + "JDK_BANNER=openjdk 25\n"

	got := parse(t, strings.ReplaceAll(text, "\n", "\r\n"))

	require.Equal(t, parse(t, text), got)
	require.Equal(t, "openjdk 25", got.Pins[0].Banner)
}

func TestParseAcceptsAFileWithoutAFinalNewline(t *testing.T) {
	require.Equal(t, parse(t, oneJDK), parse(t, strings.TrimSuffix(oneJDK, "\n")))
}

func TestParseRefusesALineThatIsNotKeyEqualsValueNamingItsNumber(t *testing.T) {
	for _, line := range []string{
		"JDK_VERSION",
		"export JDK_VERSION=1",
		" JDK_VERSION=1",
		"JDK_VERSION =1",
		"1JDK_VERSION=1",
		"JDK-VERSION=1",
		"  # an indented comment",
		"JDK_VERSION= 1",
		"JDK_VERSION=1 ",
		"JDK_VERSION=1\t",
		"JDK_VERSION=\t",
		"=1",
	} {
		t.Run(line, func(t *testing.T) {
			_, err := Parse([]byte("PINS=jdk\n" + line + "\n" + jdkAMD64))

			require.ErrorIs(t, err, ErrMalformedLine)
			require.ErrorContains(t, err, "line 2: ")
		})
	}
}

func TestParseRefusesAByteOrderMark(t *testing.T) {
	_, err := Parse([]byte("\ufeff" + oneJDK))

	require.ErrorIs(t, err, ErrMalformedLine)
	require.ErrorContains(t, err, "line 1: ")
}

func TestParseRefusesAKeyDeclaredTwiceNamingBothLines(t *testing.T) {
	_, err := Parse([]byte(oneJDK + "JDK_VERSION=25\n\nJDK_VERSION=25\n"))

	require.ErrorIs(t, err, ErrDuplicateKey)
	require.EqualError(t, err, "line 7: JDK_VERSION is declared twice, first on line 5")
}

func TestParseRefusesAKeyNoPinReadsNamingTheFirst(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{"a misspelt key", "JDK_VERSOIN"},
		{"a key of a pin PINS does not name", "TLAPM_VERSION"},
		{"a platform the pins file does not name", "JDK_URL_darwin_arm64"},
		{"a platform in upper case", "JDK_SHA256_LINUX_ARM64"},
		{"a key of a component the pin does not list", "JDK_COMPONENT_Z3_PATH"},
		{"a key in lower case", "jdk_version"},
		{"a base image key the base image does not read", "BASE_IMAGE_TAG"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(oneJDK + tt.key + "=1\nJDK_COLOUR=red\n"))

			require.ErrorIs(t, err, ErrUnknownKey)
			require.EqualError(t, err, "line 5: "+tt.key+" is read by no pin")
		})
	}
}

func TestParseKeepsAValueVerbatim(t *testing.T) {
	set := parse(t, oneJDK+
		`JDK_BANNER=openjdk version "25.0.5" 2026-10-20 LTS`+"\n"+
		`JDK_VERSION="25"`+"\n"+
		"JDK_LICENCE=GPL-2.0-only # not a comment\n"+
		"JDK_BUILD_REPOSITORY=https://a.example/x?a=b&c=d\n"+
		"JDK_BUILD_ID=$HOME\n"+
		"JDK_BUILD_COMMIT='abc'\n")

	jdk := set.Pins[0]
	require.Equal(t, `openjdk version "25.0.5" 2026-10-20 LTS`, jdk.Banner)
	require.Equal(t, `"25"`, jdk.Version)
	require.Equal(t, "GPL-2.0-only # not a comment", jdk.Licence)
	require.Equal(t, "https://a.example/x?a=b&c=d", jdk.Build.Repository)
	require.Equal(t, "$HOME", jdk.Build.BuildID)
	require.Equal(t, "'abc'", jdk.Build.Commit)
}

func TestParseReadsAnAbsentOrEmptyKeyAsEmpty(t *testing.T) {
	set := parse(t, oneJDK+"JDK_BUILD_COMMIT=\n")

	require.Equal(t, &Set{Pins: []*Pin{{Name: "jdk", Artefacts: []Artefact{
		{Platform: LinuxAMD64, URL: "https://a.example/jdk.tgz", SHA256: digest, Origin: OriginRelease},
	}}}}, set)
}

func TestParseKeepsTheOrderOfPINS(t *testing.T) {
	set := parse(t, "PINS=jdk  apalache\ttlapm community-modules\n")

	var names []string
	for _, p := range set.Pins {
		names = append(names, p.Name)
	}
	require.Equal(t, []string{"jdk", "apalache", "tlapm", "community-modules"}, names)
}

func TestParseRefusesABadOrRepeatedPinName(t *testing.T) {
	tests := []struct {
		pins string
		want string
	}{
		{"Jdk", `pin name "Jdk" is not lowercase and hyphenated`},
		{"../jdk", `pin name "../jdk" is not lowercase and hyphenated`},
		{"community_modules", `pin name "community_modules" is not lowercase and hyphenated`},
		{"-jdk", `pin name "-jdk" is not lowercase and hyphenated`},
		{"jdk-", `pin name "jdk-" is not lowercase and hyphenated`},
		{"jdk apalache jdk", `pin "jdk" appears twice`},
	}
	for _, tt := range tests {
		t.Run(tt.pins, func(t *testing.T) {
			_, err := Parse([]byte("PINS=" + tt.pins + "\n"))

			require.EqualError(t, err, "PINS: "+tt.want)
		})
	}
}

func TestParseRefusesABadOrRepeatedComponentName(t *testing.T) {
	tests := []struct {
		components string
		want       string
	}{
		{"Z3", `pin "tlapm": component name "Z3" is not lowercase letters and digits joined by hyphens or underscores`},
		{"backends/z3", `pin "tlapm": component name "backends/z3" is not`},
		{"-z3", `pin "tlapm": component name "-z3" is not`},
		{"z3 zenon z3", `pin "tlapm": component "z3" appears twice`},
	}
	for _, tt := range tests {
		t.Run(tt.components, func(t *testing.T) {
			_, err := Parse([]byte("PINS=tlapm\nTLAPM_COMPONENTS=" + tt.components + "\n"))

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestParseRefusesTwoNamesThatShareTheirKeys(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"a pin named like another pin's component", "PINS=a a-component-b\nA_COMPONENTS=b\n"},
		{"a pin named like another pin's component, listed first", "PINS=a-component-b a\nA_COMPONENTS=b\n"},
		{"two components that differ in a hyphen and an underscore", "PINS=a\nA_COMPONENTS=x-y x_y\n"},
		{"a pin whose url is another pin's mirror url", "PINS=a a-mirror\nA_MIRROR_URL_linux_amd64=https://m.example/a.jar\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.text))

			require.ErrorContains(t, err, "is the key of two pins or components; rename one")
		})
	}
}

func TestParseReadsTheComponentsOfAPinInTheOrderItListsThem(t *testing.T) {
	set := parse(t, "PINS=tlapm\nTLAPM_COMPONENTS=z3 ptl_to_trp community-modules\n"+
		"TLAPM_COMPONENT_COMMUNITY_MODULES_PATH=lib/CommunityModules.jar\n"+
		"TLAPM_COMPONENT_PTL_TO_TRP_PATH=bin/ptl_to_trp\n"+
		"TLAPM_COMPONENT_Z3_VERSION=4.8.9\n"+
		"TLAPM_COMPONENT_Z3_PATH=bin/z3\n"+
		"TLAPM_COMPONENT_Z3_SHA256="+digest+"\n"+
		"TLAPM_COMPONENT_Z3_COMMIT=79734f26aee55309077de1f26e9b6f50ecd99ceb\n"+
		"TLAPM_COMPONENT_Z3_LICENCE=MIT\n")

	require.Equal(t, []Component{
		{Name: "z3", Version: "4.8.9", Path: "bin/z3", SHA256: digest, Commit: "79734f26aee55309077de1f26e9b6f50ecd99ceb", Licence: "MIT"},
		{Name: "ptl_to_trp", Path: "bin/ptl_to_trp"},
		{Name: "community-modules", Path: "lib/CommunityModules.jar"},
	}, set.Pins[0].Components)
}

func TestParseGivesAPlatformWithNoKeysNoArtefact(t *testing.T) {
	set := parse(t, oneJDK)

	require.Len(t, set.Pins[0].Artefacts, 1)
	_, err := ArtefactFor(set.Pins[0], LinuxARM64)
	require.EqualError(t, err, `pin "jdk" has no artefact for linux/arm64`)
}

func TestParseTakesAnyKeyOfAPlatformAsItsArtefactAndRefusesItIncomplete(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{"JDK_MIRROR_URL_linux_arm64=https://m.example/jdk.tgz", `artefact for linux/arm64: sha256 "" is not 64 lowercase hex digits`},
		{"JDK_ORIGIN_linux_arm64=release", `artefact for linux/arm64: sha256 "" is not 64 lowercase hex digits`},
		{"JDK_SHA256_linux_arm64=" + digest, `artefact for linux/arm64: url "" is not an https URL`},
		{"JDK_URL_linux_arm64=", `artefact for linux/arm64: sha256 "" is not 64 lowercase hex digits`},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			_, err := Parse([]byte(oneJDK + tt.line + "\n"))

			require.EqualError(t, err, `pin "jdk": `+tt.want)
		})
	}
}

func TestParseRefusesAnOriginOtherThanReleaseOrBuiltFromSource(t *testing.T) {
	for _, origin := range []string{"Release", "RELEASE", "ORIGIN_RELEASE", "built_from_source", "source", ""} {
		t.Run(origin, func(t *testing.T) {
			text := strings.Replace(oneJDK, "JDK_ORIGIN_linux_amd64=release", "JDK_ORIGIN_linux_amd64="+origin, 1)

			_, err := Parse([]byte(text))

			require.EqualError(t, err, `pin "jdk": artefact for linux/amd64: origin "`+origin+`" is neither release nor built-from-source`)
		})
	}
}

func TestParseAcceptsAnArtefactBuiltFromSource(t *testing.T) {
	text := strings.Replace(oneJDK, "=release", "=built-from-source", 1)

	require.Equal(t, OriginBuiltFromSource, parse(t, text).Pins[0].Artefacts[0].Origin)
}

func TestParseListsLicencePathsBeforeRepositoryFilesWhateverTheirLineOrder(t *testing.T) {
	set := parse(t, "PINS=tlapm\n"+
		"TLAPM_LICENCE_REPOSITORY_FILES=tlapm/NOTICE\n"+
		"TLAPM_LICENCE_PATHS=home/LICENSE a.jar!/META-INF/LICENSE\n"+
		"TLAPM_COMPONENTS=gmp\n"+
		"TLAPM_COMPONENT_GMP_LICENCE_REPOSITORY_FILES=tlapm/gmp/COPYINGv2 tlapm/gmp/COPYINGv3\n"+
		"TLAPM_COMPONENT_GMP_LICENCE_PATHS=home/doc/gmp\n")

	tlapm := set.Pins[0]
	require.Equal(t, []LicenceText{{Path: "home/LICENSE"}, {Path: "a.jar!/META-INF/LICENSE"}, {RepositoryFile: "tlapm/NOTICE"}}, tlapm.LicenceTexts)
	require.Equal(t, []LicenceText{{Path: "home/doc/gmp"}, {RepositoryFile: "tlapm/gmp/COPYINGv2"}, {RepositoryFile: "tlapm/gmp/COPYINGv3"}},
		tlapm.Components[0].LicenceTexts)
}

func TestParseRefusesALicenceTextOutsideItsDirectory(t *testing.T) {
	_, err := Parse([]byte("PINS=jdk\nJDK_LICENCE_PATHS=home/LICENSE ../tlapm/LICENSE\n"))

	require.EqualError(t, err, `pin "jdk": licence_text path "../tlapm/LICENSE" is not a relative path inside the pin's directory`)
}

func TestParseReadsTheBaseImageWithItsManifestsInPlatformOrder(t *testing.T) {
	arm64Digest := "sha256:" + otherDigest
	set := parse(t, "PINS=\n"+
		"BASE_IMAGE_NAME=ubuntu:24.04\n"+
		"BASE_IMAGE_INDEX_DIGEST=sha256:"+digest+"\n"+
		"BASE_IMAGE_DIGEST_linux_arm64="+arm64Digest+"\n"+
		"BASE_IMAGE_DIGEST_linux_amd64=sha256:"+digest+"\n"+
		"BASE_IMAGE_PINNED_ON=2026-11-17\n")

	require.Equal(t, &BaseImage{
		Name:        "ubuntu:24.04",
		IndexDigest: "sha256:" + digest,
		Manifests:   []ImageManifest{{Platform: LinuxAMD64, Digest: "sha256:" + digest}, {Platform: LinuxARM64, Digest: arm64Digest}},
		PinnedOn:    "2026-11-17",
	}, set.BaseImage)
}

func TestParseNamesNoBaseImageWhenTheFileHasNoneOfItsKeys(t *testing.T) {
	require.Nil(t, parse(t, oneJDK).BaseImage)
}

func TestParseRefusesABaseImageWithoutANameOrWithAMalformedDigest(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"BASE_IMAGE_PINNED_ON=2026-11-17\n", "base_image: name is empty"},
		{"BASE_IMAGE_NAME=ubuntu:24.04\nBASE_IMAGE_DIGEST_linux_amd64=" + digest + "\n",
			`base_image: manifest for linux/amd64: digest "` + digest + `" is not sha256:<64 lowercase hex digits>`},
		{"BASE_IMAGE_NAME=ubuntu:24.04\nBASE_IMAGE_DIGEST_linux_amd64=\n",
			`base_image: manifest for linux/amd64: digest "" is not sha256:<64 lowercase hex digits>`},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			_, err := Parse([]byte(oneJDK + tt.text))

			require.EqualError(t, err, tt.want)
		})
	}
}

func TestKeysAreTheNameInUpperCaseWithHyphensAsUnderscores(t *testing.T) {
	require.Equal(t, "COMMUNITY_MODULES_SHA256_linux_arm64", SHA256Key("community-modules", LinuxARM64))
	require.Equal(t, "TLA2TOOLS_BUILD_COMMIT", BuildCommitKey("tla2tools"))
	require.Equal(t, "JDK_BUILD_PINNED_ON", BuildPinnedOnKey("jdk"))
	require.Equal(t, "BASE_IMAGE_DIGEST_linux_amd64", BaseImageDigestKey(LinuxAMD64))
}

// rewritable has a comment that carries the same text as the line Rewrite
// changes, so that a rewrite of the comment shows.
const rewritable = "# The JDK.\n" +
	"PINS=jdk\n" +
	"# JDK_SHA256_linux_amd64=" + digest + "\n" +
	"JDK_VERSION=25\n" +
	jdkAMD64 +
	`JDK_BANNER=openjdk version "25"` + "\n" +
	"JDK_BUILD_PINNED_ON=2026-01-01\n"

func TestRewriteChangesOnlyTheValuesItIsGiven(t *testing.T) {
	out, changed, err := Rewrite([]byte(rewritable), map[string]string{"JDK_SHA256_linux_amd64": otherDigest})

	require.NoError(t, err)
	require.Equal(t, strings.Replace(rewritable, "\nJDK_SHA256_linux_amd64="+digest, "\nJDK_SHA256_linux_amd64="+otherDigest, 1), string(out))
	require.Equal(t, []string{"JDK_SHA256_linux_amd64"}, changed)
	require.Equal(t, otherDigest, parse(t, string(out)).Pins[0].Artefacts[0].SHA256)
}

func TestRewriteKeepsCRLFLineEnds(t *testing.T) {
	crlf := strings.ReplaceAll(rewritable, "\n", "\r\n")

	out, _, err := Rewrite([]byte(crlf), map[string]string{"JDK_BUILD_PINNED_ON": "2026-11-20", "JDK_VERSION": "26"})

	require.NoError(t, err)
	want := strings.NewReplacer("JDK_BUILD_PINNED_ON=2026-01-01", "JDK_BUILD_PINNED_ON=2026-11-20", "JDK_VERSION=25", "JDK_VERSION=26").Replace(crlf)
	require.Equal(t, want, string(out))
}

func TestRewriteKeepsAFileWithoutAFinalNewlineSo(t *testing.T) {
	text := strings.TrimSuffix(rewritable, "\n")

	out, _, err := Rewrite([]byte(text), map[string]string{"JDK_BUILD_PINNED_ON": "2026-11-20"})

	require.NoError(t, err)
	require.Equal(t, strings.TrimSuffix(text, "2026-01-01")+"2026-11-20", string(out))
}

func TestRewriteReturnsTheChangedKeysInFileOrderAndLeavesOutUnchangedOnes(t *testing.T) {
	_, changed, err := Rewrite([]byte(rewritable), map[string]string{
		"JDK_BUILD_PINNED_ON":    "2026-11-20",
		"JDK_VERSION":            "25",
		"JDK_SHA256_linux_amd64": otherDigest,
		"JDK_BANNER":             `openjdk version "26" 2027-03-16`,
	})

	require.NoError(t, err)
	require.Equal(t, []string{"JDK_SHA256_linux_amd64", "JDK_BANNER", "JDK_BUILD_PINNED_ON"}, changed)
}

func TestRewriteToTheCurrentValuesLeavesTheBytesAsTheyWere(t *testing.T) {
	out, changed, err := Rewrite([]byte(rewritable), map[string]string{"JDK_VERSION": "25", "JDK_SHA256_linux_amd64": digest})

	require.NoError(t, err)
	require.Equal(t, rewritable, string(out))
	require.Empty(t, changed)
}

func TestRewriteKeepsAValueWithBlanksAndQuotesVerbatim(t *testing.T) {
	banner := `openjdk version "26" 2027-03-16 LTS # as printed`

	out, _, err := Rewrite([]byte(rewritable), map[string]string{"JDK_BANNER": banner})

	require.NoError(t, err)
	require.Equal(t, banner, parse(t, string(out)).Pins[0].Banner)
}

func TestRewriteRefusesAKeyTheFileDoesNotDeclare(t *testing.T) {
	text := oneJDK + "# JDK_BANNER=only in a comment\n"
	for _, key := range []string{"JDK_BANNER", "JDK_SHA256_linux_arm64", "JDK_COLOUR"} {
		t.Run(key, func(t *testing.T) {
			out, changed, err := Rewrite([]byte(text), map[string]string{key: "x", "JDK_ORIGIN_linux_amd64": "release"})

			require.EqualError(t, err, key+" is not declared, so there is no line to write it to")
			require.Nil(t, out)
			require.Nil(t, changed)
		})
	}
}

func TestRewriteRefusesAValueThatDoesNotFitOnOneLineWithoutSurroundingBlanks(t *testing.T) {
	for _, value := range []string{"25\nJDK_BANNER=x", "25\r", "\r\n", " 25", "25 ", "25\t", " "} {
		t.Run(value, func(t *testing.T) {
			out, _, err := Rewrite([]byte(rewritable), map[string]string{"JDK_VERSION": value})

			require.ErrorContains(t, err, "does not fit on one line without surrounding blanks")
			require.Nil(t, out)
		})
	}
}

func TestRewriteRefusesAResultThatDoesNotParse(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		want   string
	}{
		{"an origin the file does not allow", map[string]string{"JDK_ORIGIN_linux_amd64": "bogus"}, `origin "bogus" is neither`},
		{"a digest in upper case", map[string]string{"JDK_SHA256_linux_amd64": strings.ToUpper(otherDigest)}, "is not 64 lowercase hex digits"},
		{"a second pin with no key", map[string]string{"PINS": "jdk jdk"}, `pin "jdk" appears twice`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, changed, err := Rewrite([]byte(rewritable), tt.values)

			require.ErrorContains(t, err, "the rewritten pins file: ")
			require.ErrorContains(t, err, tt.want)
			require.Nil(t, out)
			require.Nil(t, changed)
		})
	}
}

func TestRewriteRefusesAFileThatAlreadyDoesNotParse(t *testing.T) {
	_, _, err := Rewrite([]byte(rewritable+"JDK_VERSION=25\n"), map[string]string{"JDK_BUILD_PINNED_ON": "2026-11-20"})

	require.ErrorIs(t, err, ErrDuplicateKey)
}

func TestParseReadsTheArtefactsOfAComponentCarriedBesideItsPin(t *testing.T) {
	set := parse(t, "PINS=quint\nQUINT_COMPONENTS=evaluator\n"+
		"QUINT_COMPONENT_EVALUATOR_VERSION=0.8.0\n"+
		"QUINT_COMPONENT_EVALUATOR_PATH=quint-home/rust-evaluator-v0.8.0\n"+
		"QUINT_COMPONENT_EVALUATOR_URL_linux_arm64=https://example.org/e-arm64.tar.gz\n"+
		"QUINT_COMPONENT_EVALUATOR_SHA256_linux_arm64="+otherDigest+"\n"+
		"QUINT_COMPONENT_EVALUATOR_ORIGIN_linux_arm64=release\n"+
		"QUINT_COMPONENT_EVALUATOR_URL_linux_amd64=https://example.org/e-amd64.tar.gz\n"+
		"QUINT_COMPONENT_EVALUATOR_MIRROR_URL_linux_amd64=https://github.com/o/r/releases/download/m/e-amd64.tar.gz\n"+
		"QUINT_COMPONENT_EVALUATOR_SHA256_linux_amd64="+digest+"\n"+
		"QUINT_COMPONENT_EVALUATOR_ORIGIN_linux_amd64=release\n")

	c := set.Pins[0].Components[0]
	require.Equal(t, []Artefact{
		{Platform: LinuxAMD64, URL: "https://example.org/e-amd64.tar.gz", MirrorURL: "https://github.com/o/r/releases/download/m/e-amd64.tar.gz", SHA256: digest, Origin: OriginRelease},
		{Platform: LinuxARM64, URL: "https://example.org/e-arm64.tar.gz", SHA256: otherDigest, Origin: OriginRelease},
	}, c.Artefacts)
	a, err := ComponentArtefactFor(set.Pins[0], c, LinuxARM64)
	require.NoError(t, err)
	require.Equal(t, otherDigest, a.SHA256)
}

func TestParseRefusesAComponentArtefactWithoutAPlaceInThePinsDirectory(t *testing.T) {
	_, err := Parse([]byte("PINS=quint\nQUINT_COMPONENTS=evaluator\n" +
		"QUINT_COMPONENT_EVALUATOR_URL_linux_amd64=https://example.org/e.tar.gz\n" +
		"QUINT_COMPONENT_EVALUATOR_SHA256_linux_amd64=" + digest + "\n" +
		"QUINT_COMPONENT_EVALUATOR_ORIGIN_linux_amd64=release\n"))

	require.EqualError(t, err, `pin "quint" component "evaluator": path "" is not a relative path inside the pin's directory, where its artefact is placed`)
}

const (
	tlapmAMD64 = "TLAPM_URL_linux_amd64=https://a.example/tlapm-x86_64.tar.gz\n" +
		"TLAPM_SHA256_linux_amd64=" + digest + "\n" +
		"TLAPM_ORIGIN_linux_amd64=release\n"
	tlapmARM64 = "TLAPM_URL_linux_arm64=https://a.example/tlapm-aarch64.tar.gz\n" +
		"TLAPM_SHA256_linux_arm64=" + otherDigest + "\n" +
		"TLAPM_ORIGIN_linux_arm64=release\n"
	z3Header   = "PINS=tlapm\nTLAPM_COMPONENTS=z3\nTLAPM_COMPONENT_Z3_PATH=tlapm/lib/z3\n"
	z3AMD64    = "TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64=" + digest + "\n"
	z3ARM64    = "TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64=" + otherDigest + "\n"
	z3Download = "TLAPM_COMPONENT_Z3_URL_linux_amd64=https://a.example/z3.tgz\n" +
		"TLAPM_COMPONENT_Z3_SHA256_linux_amd64=" + digest + "\n" +
		"TLAPM_COMPONENT_Z3_ORIGIN_linux_amd64=release\n" +
		"TLAPM_COMPONENT_Z3_URL_linux_arm64=https://a.example/z3-arm64.tgz\n" +
		"TLAPM_COMPONENT_Z3_SHA256_linux_arm64=" + otherDigest + "\n" +
		"TLAPM_COMPONENT_Z3_ORIGIN_linux_arm64=release\n"
)

func TestParseReadsAFileDigestPerPlatformInPlatformOrderWhateverTheirLineOrder(t *testing.T) {
	set := parse(t, z3Header+tlapmARM64+z3ARM64+tlapmAMD64+z3AMD64)

	z3 := set.Pins[0].Components[0]
	require.Equal(t, []PlatformDigest{{LinuxAMD64, digest}, {LinuxARM64, otherDigest}}, z3.PlatformSHA256)
	require.Empty(t, z3.SHA256)
	got, err := ComponentFileSHA256For(set.Pins[0], z3, LinuxARM64)
	require.NoError(t, err)
	require.Equal(t, otherDigest, got)
}

func TestParseKeepsASingleFileDigestForEveryPlatformAsOne(t *testing.T) {
	set := parse(t, z3Header+"TLAPM_COMPONENT_Z3_SHA256="+digest+"\n"+tlapmAMD64+tlapmARM64)

	z3 := set.Pins[0].Components[0]
	require.Equal(t, digest, z3.SHA256)
	require.Empty(t, z3.PlatformSHA256)
}

func TestParseRefusesAFileDigestPerPlatformThatNoComponentOrPlatformReads(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{"a platform the pins file does not name", "TLAPM_COMPONENT_Z3_FILE_SHA256_darwin_arm64"},
		{"a platform in upper case", "TLAPM_COMPONENT_Z3_FILE_SHA256_LINUX_ARM64"},
		{"a component the pin does not list", "TLAPM_COMPONENT_ZENON_FILE_SHA256_linux_amd64"},
		{"a pin that is not named", "JDK_COMPONENT_Z3_FILE_SHA256_linux_amd64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := z3Header + tlapmAMD64 + z3AMD64 + tt.key + "=" + digest + "\n"

			_, err := Parse([]byte(text))

			require.ErrorIs(t, err, ErrUnknownKey)
			require.EqualError(t, err, "line 8: "+tt.key+" is read by no pin")
		})
	}
}

func TestParseRefusesAFileDigestDeclaredTwiceNamingBothLines(t *testing.T) {
	_, err := Parse([]byte(z3Header + tlapmAMD64 + z3AMD64 + z3AMD64))

	require.ErrorIs(t, err, ErrDuplicateKey)
	require.EqualError(t, err, "line 8: TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64 is declared twice, first on line 7")
}

func TestParseRefusesAFileDigestKeyThatIsAlsoAnotherComponentsArtefactKey(t *testing.T) {
	text := "PINS=tlapm\nTLAPM_COMPONENTS=z3 z3-file\n" + tlapmAMD64 + z3AMD64

	_, err := Parse([]byte(text))

	require.ErrorContains(t, err, "TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64 is the key of two pins or components; rename one")
}

func TestParseRefusesAComponentThatGivesItsFileDigestBothWays(t *testing.T) {
	_, err := Parse([]byte(z3Header + tlapmAMD64 + tlapmARM64 + "TLAPM_COMPONENT_Z3_SHA256=" + digest + "\n" + z3AMD64 + z3ARM64))

	require.EqualError(t, err, `pin "tlapm" component "z3": names both one sha256 for every platform and a sha256 per platform`)
}

func TestParseRefusesAPlatformWithAnArtefactAndNoFileDigestNamingTheKeyItLacks(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"arm64 without a digest", z3Header + tlapmAMD64 + tlapmARM64 + z3AMD64,
			`pin "tlapm" component "z3": no sha256 for linux/arm64, where the pin has an artefact; TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64 names it`},
		{"amd64 without a digest", z3Header + tlapmAMD64 + tlapmARM64 + z3ARM64,
			`pin "tlapm" component "z3": no sha256 for linux/amd64, where the pin has an artefact; TLAPM_COMPONENT_Z3_FILE_SHA256_linux_amd64 names it`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.text))

			require.EqualError(t, err, tt.want)
		})
	}
}

func TestParseRefusesAFileDigestForAPlatformTheArchiveHasNoArtefactFor(t *testing.T) {
	_, err := Parse([]byte(z3Header + tlapmAMD64 + z3AMD64 + z3ARM64))

	require.EqualError(t, err, `pin "tlapm" component "z3": sha256 for linux/arm64, where the pin has no artefact`)
}

func TestParseRefusesAMalformedFileDigestPerPlatform(t *testing.T) {
	for _, bad := range []string{strings.ToUpper(otherDigest), otherDigest[:63], otherDigest + "0", "sha256:" + otherDigest, ""} {
		t.Run(bad, func(t *testing.T) {
			text := z3Header + tlapmAMD64 + tlapmARM64 + z3AMD64 + "TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64=" + bad + "\n"

			_, err := Parse([]byte(text))

			require.EqualError(t, err, `pin "tlapm" component "z3": sha256 for linux/arm64 "`+bad+`" is not 64 lowercase hex digits`)
		})
	}
}

func TestParseRefusesAMalformedSingleFileDigest(t *testing.T) {
	for _, bad := range []string{strings.ToUpper(otherDigest), otherDigest[:63], otherDigest + "0", "sha256:" + otherDigest} {
		t.Run(bad, func(t *testing.T) {
			text := z3Header + tlapmAMD64 + tlapmARM64 + "TLAPM_COMPONENT_Z3_SHA256=" + bad + "\n"

			_, err := Parse([]byte(text))

			require.EqualError(t, err, `pin "tlapm" component "z3": sha256 "`+bad+`" is not 64 lowercase hex digits`)
		})
	}
}

func TestParseRefusesAFileDigestPerPlatformOnAComponentWithADownloadOfItsOwn(t *testing.T) {
	_, err := Parse([]byte(z3Header + tlapmAMD64 + tlapmARM64 + z3Download + z3AMD64 + z3ARM64))

	require.EqualError(t, err, `pin "tlapm" component "z3": names a sha256 per platform of a file inside the pin's artefact, but is carried beside it, verified by its own artefacts`)
}

func TestParseKeepsTheDigestOfAComponentDownloadApartFromItsFileDigest(t *testing.T) {
	set := parse(t, z3Header+tlapmAMD64+tlapmARM64+z3Download)

	z3 := set.Pins[0].Components[0]
	require.Empty(t, z3.PlatformSHA256)
	got, err := ComponentFileSHA256For(set.Pins[0], z3, LinuxARM64)
	require.NoError(t, err)
	require.Empty(t, got)
	a, err := ComponentArtefactFor(set.Pins[0], z3, LinuxARM64)
	require.NoError(t, err)
	require.Equal(t, otherDigest, a.SHA256)
}

func TestComponentFileSHA256KeyIsTheComponentKeyWithFileSHA256AndThePlatform(t *testing.T) {
	require.Equal(t, "TLAPM_COMPONENT_Z3_FILE_SHA256_linux_arm64", ComponentFileSHA256Key("tlapm", "z3", LinuxARM64))
	require.Equal(t, "TLAPM_COMPONENT_PTL_TO_TRP_FILE_SHA256_linux_amd64", ComponentFileSHA256Key("tlapm", "ptl_to_trp", LinuxAMD64))
	require.Equal(t, "COMMUNITY_MODULES_COMPONENT_A_B_FILE_SHA256_linux_amd64", ComponentFileSHA256Key("community-modules", "a-b", LinuxAMD64))
}

func TestRewriteChangesAFileDigestPerPlatformAndRefusesAMalformedOne(t *testing.T) {
	text := z3Header + tlapmAMD64 + tlapmARM64 + z3AMD64 + z3ARM64
	key := ComponentFileSHA256Key("tlapm", "z3", LinuxARM64)

	out, changed, err := Rewrite([]byte(text), map[string]string{key: digest})

	require.NoError(t, err)
	require.Equal(t, []string{key}, changed)
	rewritten := parse(t, string(out)).Pins[0]
	got, err := ComponentFileSHA256For(rewritten, rewritten.Components[0], LinuxARM64)
	require.NoError(t, err)
	require.Equal(t, digest, got)

	_, _, err = Rewrite([]byte(text), map[string]string{key: strings.ToUpper(digest)})

	require.ErrorContains(t, err, `sha256 for linux/arm64 "`+strings.ToUpper(digest)+`" is not 64 lowercase hex digits`)
}
