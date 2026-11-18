package supply

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

var (
	amd64Image   = "sha256:" + strings.Repeat("3", 64)
	arm64Image   = "sha256:" + strings.Repeat("4", 64)
	amd64Record  = strings.Repeat("a", 64)
	arm64Record  = strings.Repeat("b", 64)
	jarSHA256    = strings.Repeat("c", 64)
	jdkAMD64     = strings.Repeat("d", 64)
	jdkARM64     = strings.Repeat("e", 64)
	baseIndex    = "sha256:" + strings.Repeat("5", 64)
	releasedFrom = "bf665f4d162c1ae5010ca878578cd50a810ec205"
)

func releasedSet() *pinsv0.PinSet {
	artefact := func(platform pinsv0.Platform, file, sha string) *pinsv0.Artefact {
		return &pinsv0.Artefact{Platform: platform, Url: "https://example.org/" + file,
			MirrorUrl: "https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/" + file, Sha256: sha}
	}
	set := labelledSet()
	set.BaseImage.IndexDigest = baseIndex
	set.Pin = []*pinsv0.Pin{
		{Name: "tla2tools", Version: "2026.11.15.002146",
			Build: &pinsv0.BuildIdentity{BuildId: "2026.11.15.002146", Commit: "bc1b506bdcad80bb518bf3776a9161c34ff0fc4c"},
			Artefact: []*pinsv0.Artefact{
				artefact(pinsv0.Platform_PLATFORM_LINUX_AMD64, "tla2tools.jar", jarSHA256),
				artefact(pinsv0.Platform_PLATFORM_LINUX_ARM64, "tla2tools.jar", jarSHA256),
			}},
		{Name: "jdk", Version: "25.0.5+8",
			Build: &pinsv0.BuildIdentity{BuildId: "jdk-25.0.5+8"},
			Artefact: []*pinsv0.Artefact{
				artefact(pinsv0.Platform_PLATFORM_LINUX_AMD64, "jdk-x64.tar.gz", jdkAMD64),
				artefact(pinsv0.Platform_PLATFORM_LINUX_ARM64, "jdk-aarch64.tar.gz", jdkARM64),
			}},
	}
	return set
}

func indexJSON(manifests ...string) []byte {
	return []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.index.v1+json","manifests":[` + strings.Join(manifests, ",") + `]}`)
}

func manifestJSON(arch, digest string) string {
	return `{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"` + digest + `","size":1234,"platform":{"architecture":"` + arch + `","os":"linux"}}`
}

func succeededSmoke(platform, record string) smokeresults.Results {
	verifiers := slices.Repeat([]smokeresults.VerifierCall{{Passed: true}}, 5)
	mutations := slices.Repeat([]smokeresults.Mutation{{Passed: true}}, 9)
	return smokeresults.Results{
		Image: "daidalos:test", Platform: platform, Succeeded: true, Problems: []string{},
		Verifiers: verifiers, Mutations: mutations,
		Template: smokeresults.TemplateRuns{CPUs: 2, BudgetSeconds: 120, ValidationSeconds: 3.6, JudgedRunSeconds: 70.1,
			TotalSeconds: 73.8, Checks: 11, RunSucceeded: true, RecordSHA256: record, SecondRecordSHA256: record, RecordsIdentical: true},
		OwnedDirectory: smokeresults.OwnedDirectory{Entries: 158, Owner: "1234:1234", NotOwnedByOwner: []string{}},
	}
}

func twoPlatformRelease() Release {
	return Release{
		Version:  "0.1.0",
		Revision: releasedFrom,
		Index:    indexJSON(manifestJSON("arm64", arm64Image), manifestJSON("amd64", amd64Image)),
		Smoke:    []smokeresults.Results{succeededSmoke("linux/arm64", arm64Record), succeededSmoke("linux/amd64", amd64Record)},
		Comparison: &smokeresults.PlatformComparison{AMD64RecordSHA256: amd64Record, ARM64RecordSHA256: arm64Record,
			IdenticalExceptPlatform: true, Differences: []string{}},
	}
}

// ariadne-kadmou[release-notes-record-the-index-digest|tests|kadmos://oikos/scenarios/2026/11/SC-00049-the-tag-0-1-0-names-the-digest-its-release-notes-record.md]
func TestTheReleaseNotesRecordTheDigestOfTheServedIndexThePinsOfEveryPlatformAndTheSmokeResults(t *testing.T) {
	release := twoPlatformRelease()

	notes, err := ReleaseNotes(releasedSet(), release)

	require.NoError(t, err)
	want := strings.NewReplacer("<index>", fmt.Sprintf("sha256:%x", sha256.Sum256(release.Index)), "~", "`").Replace(`## Pull

~~~sh
docker pull ghcr.io/abrosimov/daidalos:0.1.0
~~~

The tag ~0.1.0~ is never moved: it names the multi-platform digest below for as long as it exists, and a new pin or a rebuild is a new version. To pull these exact bytes:

~~~sh
docker pull ghcr.io/abrosimov/daidalos@<index>
~~~

## Image

| Image | Digest |
| --- | --- |
| multi-platform | ~<index>~ |
| linux/amd64 | ~` + amd64Image + `~ |
| linux/arm64 | ~` + arm64Image + `~ |

Built from commit [~` + releasedFrom + `~](https://github.com/abrosimov/daidalos/commit/` + releasedFrom + `) on the base image ~ubuntu:24.04~, index ~` + baseIndex + `~:

| Platform | Base image manifest |
| --- | --- |
| linux/amd64 | ~` + amd64Manifest + `~ |
| linux/arm64 | ~` + arm64Manifest + `~ |

## Pins

Every external artefact of the image, as ~toolchain/pins.txtpb~ pins it at that commit. The build verified each against its sha256; the mirror serves the same bytes when upstream no longer does.

| Pin | Version | Build | Commit | Platform | sha256 | Mirror |
| --- | --- | --- | --- | --- | --- | --- |
| tla2tools | 2026.11.15.002146 | 2026.11.15.002146 | ~bc1b506bdcad80bb518bf3776a9161c34ff0fc4c~ | linux/amd64 | ~` + jarSHA256 + `~ | https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/tla2tools.jar |
| tla2tools | 2026.11.15.002146 | 2026.11.15.002146 | ~bc1b506bdcad80bb518bf3776a9161c34ff0fc4c~ | linux/arm64 | ~` + jarSHA256 + `~ | https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/tla2tools.jar |
| jdk | 25.0.5+8 | jdk-25.0.5+8 | — | linux/amd64 | ~` + jdkAMD64 + `~ | https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/jdk-x64.tar.gz |
| jdk | 25.0.5+8 | jdk-25.0.5+8 | — | linux/arm64 | ~` + jdkARM64 + `~ | https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/jdk-aarch64.tar.gz |

## Smoke suite

Each platform's image ran the smoke suite on a runner of its own platform, with the network disabled, before the platforms were merged.

|  | linux/amd64 | linux/arm64 |
| --- | --- | --- |
| Template validated | 3.6 s | 3.6 s |
| Template judged run | 70.1 s, 11 checks | 70.1 s, 11 checks |
| Both together | 73.8 s on 2 CPUs, budget 120 s | 73.8 s on 2 CPUs, budget 120 s |
| Run record sha256 | ~` + amd64Record + `~ | ~` + arm64Record + `~ |
| Second judged run | identical record | identical record |
| Verifiers | 5 of 5 as expected | 5 of 5 as expected |
| Directory owned by a non-root user | 158 entries, all owned by 1234:1234 | 158 entries, all owned by 1234:1234 |
| Mutation fixtures | 9 of 9 judged as declared, none pass | 9 of 9 judged as declared, none pass |

The template's run records of the platforms are identical except for the platform field.
`)
	require.Equal(t, want, notes)
}

func TestTheReleaseNotesListEveryPinOfTheRepositoryPinsFileWithItsBuildDigestAndMirror(t *testing.T) {
	set := repositoryPins(t)

	notes, err := ReleaseNotes(set, Release{
		Version:  "0.1.0",
		Revision: releasedFrom,
		Index:    indexJSON(manifestJSON("amd64", amd64Image)),
		Smoke:    []smokeresults.Results{succeededSmoke("linux/amd64", amd64Record)},
	})

	require.NoError(t, err)
	_, table, found := strings.Cut(notes, "| Pin | Version | Build | Commit | Platform | sha256 | Mirror |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	require.True(t, found, notes)
	table, _, _ = strings.Cut(table, "\n\n")
	rows := strings.Split(table, "\n")
	require.Len(t, rows, len(set.GetPin()))
	for i, pin := range set.GetPin() {
		a, err := pins.ArtefactFor(pin, pinsv0.Platform_PLATFORM_LINUX_AMD64)
		require.NoError(t, err)
		require.NotEmpty(t, a.GetMirrorUrl(), pin.GetName())
		commit := "—"
		if c := pin.GetBuild().GetCommit(); c != "" {
			commit = "`" + c + "`"
		}
		cells := []string{pin.GetName(), pin.GetVersion(), pin.GetBuild().GetBuildId(), commit, "linux/amd64", "`" + a.GetSha256() + "`", a.GetMirrorUrl()}
		require.Equal(t, "| "+strings.Join(cells, " | ")+" |", rows[i])
	}
	base, err := pins.BaseImageFor(set, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	require.NoError(t, err)
	_, baseDigest, _ := strings.Cut(base, "@")
	require.Contains(t, notes, "| linux/amd64 | `"+baseDigest+"` |")
}

func TestTheReleaseNotesRefuseARelease(t *testing.T) {
	failed := twoPlatformRelease()
	failed.Smoke[0].Succeeded = false
	failed.Smoke[0].Problems = []string{"the judged run took 130 s"}
	tests := []struct {
		name   string
		set    *pinsv0.PinSet
		modify func(*Release)
		want   string
	}{
		{name: "whose smoke suite failed on a platform", modify: func(r *Release) { *r = failed },
			want: "the smoke suite of linux/arm64 did not succeed, so it has no release: the judged run took 130 s"},
		{name: "without the smoke results of a platform", modify: func(r *Release) { r.Smoke = r.Smoke[:1] },
			want: "no smoke results are given for linux/amd64"},
		{name: "with smoke results of a platform twice", modify: func(r *Release) { r.Smoke[0] = r.Smoke[1] },
			want: "two smoke results are given for linux/amd64"},
		{name: "with smoke results of a platform the index does not name", modify: func(r *Release) {
			r.Index = indexJSON(manifestJSON("amd64", amd64Image))
		}, want: "smoke results are given for linux/arm64, which the multi-platform index does not name"},
		{name: "without the comparison of the two platforms", modify: func(r *Release) { r.Comparison = nil },
			want: "no comparison of the two platforms' run records is given (SC-00045)"},
		{name: "whose platforms' records differ", modify: func(r *Release) {
			r.Comparison.IdenticalExceptPlatform = false
			r.Comparison.Differences = []string{`line 9: linux/amd64 "136", linux/arm64 "137"`}
		}, want: `the two platforms' run records differ in more than the platform field (SC-00045): line 9: linux/amd64 "136", linux/arm64 "137"`},
		{name: "whose comparison is of other records", modify: func(r *Release) { r.Comparison.ARM64RecordSHA256 = amd64Record },
			want: fmt.Sprintf("the comparison is of the linux/arm64 record %q, but its smoke results describe the record %q", amd64Record, arm64Record)},
		{name: "whose index names a platform the image is not built for", modify: func(r *Release) {
			r.Index = indexJSON(manifestJSON("amd64", amd64Image), manifestJSON("s390x", arm64Image))
		}, want: "the multi-platform index names a manifest for linux/s390x, which the image is not built for"},
		{name: "whose index names a platform twice", modify: func(r *Release) {
			r.Index = indexJSON(manifestJSON("amd64", amd64Image), manifestJSON("amd64", arm64Image))
		}, want: "the multi-platform index names two manifests for linux/amd64"},
		{name: "whose index names a manifest by a short digest", modify: func(r *Release) {
			r.Index = indexJSON(manifestJSON("amd64", "sha256:3333"))
		}, want: `the multi-platform index names linux/amd64 by digest "sha256:3333", not sha256:<64 lowercase hex digits>`},
		{name: "whose index is a single image manifest", modify: func(r *Release) {
			r.Index = []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json"}`)
		}, want: `the multi-platform index has media type "application/vnd.oci.image.manifest.v1+json", not one of application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json`},
		{name: "whose index names no manifest", modify: func(r *Release) { r.Index = indexJSON() },
			want: "the multi-platform index names no manifest"},
		{name: "with a pin that has no artefact for a platform of the index",
			set: func() *pinsv0.PinSet {
				set := releasedSet()
				set.Pin[1].Artefact = set.Pin[1].Artefact[:1]
				return set
			}(),
			want: `listing the pins of the release: pin "jdk" has no artefact for linux/arm64`},
		{name: "built from a short commit", modify: func(r *Release) { r.Revision = "bf665f4" },
			want: `the revision "bf665f4" is not a full 40-character lowercase hex commit`},
		{name: "whose version is a tag", modify: func(r *Release) { r.Version = "v0.1.0" },
			want: `the version "v0.1.0" is not a semantic version`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			release := twoPlatformRelease()
			if tt.modify != nil {
				tt.modify(&release)
			}
			set := tt.set
			if set == nil {
				set = releasedSet()
			}

			_, err := ReleaseNotes(set, release)

			require.EqualError(t, err, tt.want)
		})
	}
}
