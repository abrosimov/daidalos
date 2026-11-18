package supply

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

const testRelease = "https://github.com/abrosimov/daidalos/releases/download/mirror-test/"

func (u *upstream) artefactFor(platform pinsv0.Platform, file, sha string) *pinsv0.Artefact {
	return &pinsv0.Artefact{Platform: platform, Url: u.srv.URL + "/releases/" + file, MirrorUrl: testRelease + file, Sha256: sha}
}

func (u *upstream) preparer(t *testing.T) (MirrorPreparer, *bytes.Buffer) {
	t.Helper()
	var log bytes.Buffer
	return MirrorPreparer{Client: u.srv.Client(), Dest: filepath.Join(t.TempDir(), "mirror"), Log: &log}, &log
}

func twoPlatformSet(up *upstream, amd64Tool, arm64Tool []byte) *pinsv0.PinSet {
	amd, arm := pinsv0.Platform_PLATFORM_LINUX_AMD64, pinsv0.Platform_PLATFORM_LINUX_ARM64
	return &pinsv0.PinSet{Pin: []*pinsv0.Pin{
		{Name: "a", Version: "1.0", Artefact: []*pinsv0.Artefact{
			up.artefactFor(amd, "a.jar", sum(jar)),
			up.artefactFor(arm, "a.jar", sum(jar)),
		}},
		{Name: "tool", Version: "2.0", Artefact: []*pinsv0.Artefact{
			up.artefactFor(amd, "tool-amd64.tgz", sum(amd64Tool)),
			up.artefactFor(arm, "tool-arm64.tgz", sum(arm64Tool)),
		}},
	}}
}

func TestPrepareMirrorGathersEveryArtefactOfEveryPlatformVerifiedWithItsManifest(t *testing.T) {
	amd64Tool, arm64Tool := []byte("amd64 build"), []byte("arm64 build")
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/releases/tool-amd64.tgz": amd64Tool, "/releases/tool-arm64.tgz": arm64Tool})
	p, log := up.preparer(t)

	releases, err := p.Prepare(context.Background(), twoPlatformSet(up, amd64Tool, arm64Tool))

	require.NoError(t, err)
	require.Equal(t, []MirrorRelease{{Repository: "abrosimov/daidalos", Tag: "mirror-test", Files: []string{"a.jar", "tool-amd64.tgz", "tool-arm64.tgz"}}}, releases)
	for name, want := range map[string][]byte{"a.jar": jar, "tool-amd64.tgz": amd64Tool, "tool-arm64.tgz": arm64Tool} {
		got, err := os.ReadFile(filepath.Join(p.Dest, name))
		require.NoError(t, err)
		require.Equal(t, want, got, name)
	}
	manifest, err := os.ReadFile(filepath.Join(p.Dest, MirrorManifest))
	require.NoError(t, err)
	require.Equal(t, "file\tsha256\tpin\tversion\tplatform\n"+
		"a.jar\t"+sum(jar)+"\ta\t1.0\tlinux/amd64\n"+
		"a.jar\t"+sum(jar)+"\ta\t1.0\tlinux/arm64\n"+
		"tool-amd64.tgz\t"+sum(amd64Tool)+"\ttool\t2.0\tlinux/amd64\n"+
		"tool-arm64.tgz\t"+sum(arm64Tool)+"\ttool\t2.0\tlinux/arm64\n", string(manifest))
	require.ElementsMatch(t, []string{"/releases/a.jar", "/releases/tool-amd64.tgz", "/releases/tool-arm64.tgz"}, up.requested(),
		"a file two platforms share is downloaded once")
	require.Contains(t, log.String(), "MirrorFileVerified a.jar sha256 "+sum(jar)+" pin a 1.0 from "+up.srv.URL+"/releases/a.jar\n")
	entries, err := os.ReadDir(p.Dest)
	require.NoError(t, err)
	require.Len(t, entries, 4, "the three files and the manifest, no partial download")
}

func TestPrepareMirrorRefusesUpstreamBytesThatDoNotMatchThePin(t *testing.T) {
	amd64Tool, arm64Tool := []byte("amd64 build"), []byte("arm64 build")
	moved := []byte("a rebuild upstream published under the same name")
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/releases/tool-amd64.tgz": moved, "/releases/tool-arm64.tgz": arm64Tool})
	p, _ := up.preparer(t)

	_, err := p.Prepare(context.Background(), twoPlatformSet(up, amd64Tool, arm64Tool))

	var rejected *ArtefactRejectedError
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, ArtefactRejectedError{
		Pin: "tool", Version: "2.0", Platform: "linux/amd64", URL: up.srv.URL + "/releases/tool-amd64.tgz", Want: sum(amd64Tool), Got: sum(moved),
	}, *rejected)
	require.NoFileExists(t, filepath.Join(p.Dest, "tool-amd64.tgz"))
	require.NoFileExists(t, filepath.Join(p.Dest, MirrorManifest))
}

func TestPrepareMirrorReadsTheArtefactsFromADirectoryWithoutDownloading(t *testing.T) {
	amd64Tool, arm64Tool := []byte("amd64 build"), []byte("arm64 build")
	up := serve(t, map[string][]byte{})
	from := t.TempDir()
	for name, body := range map[string][]byte{"a.jar": jar, "tool-amd64.tgz": amd64Tool, "tool-arm64.tgz": arm64Tool} {
		require.NoError(t, os.WriteFile(filepath.Join(from, name), body, 0o600))
	}
	p, log := up.preparer(t)
	p.From = from

	_, err := p.Prepare(context.Background(), twoPlatformSet(up, amd64Tool, arm64Tool))

	require.NoError(t, err)
	require.Zero(t, up.hits.Load())
	got, err := os.ReadFile(filepath.Join(p.Dest, "tool-arm64.tgz"))
	require.NoError(t, err)
	require.Equal(t, arm64Tool, got)
	require.Contains(t, log.String(), "MirrorFileVerified tool-arm64.tgz sha256 "+sum(arm64Tool)+" pin tool 2.0 from "+filepath.Join(from, "tool-arm64.tgz")+"\n")
}

func TestPrepareMirrorRerunsInTheDirectoryItReadsFrom(t *testing.T) {
	amd64Tool, arm64Tool := []byte("amd64 build"), []byte("arm64 build")
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/releases/tool-amd64.tgz": amd64Tool, "/releases/tool-arm64.tgz": arm64Tool})
	p, _ := up.preparer(t)
	set := twoPlatformSet(up, amd64Tool, arm64Tool)
	_, err := p.Prepare(context.Background(), set)
	require.NoError(t, err)
	p.From = p.Dest

	_, err = p.Prepare(context.Background(), set)

	require.NoError(t, err)
	got, err := os.ReadFile(filepath.Join(p.Dest, "a.jar"))
	require.NoError(t, err)
	require.Equal(t, jar, got)
}

func TestPrepareMirrorRefusesPinsThatNameNoUsableMirrorBeforeAnyDownload(t *testing.T) {
	tests := []struct {
		name   string
		mirror string
		file   string
		want   string
	}{
		{"an empty mirror_url", "", "a.jar", `pin "a" linux/amd64: mirror_url is empty, so the pins name no release to mirror a.jar to`},
		{"a mirror outside a GitHub release", "https://example.org/mirror/a.jar", "a.jar", `is not https://github.com/<owner>/<repository>/releases/download/<tag>/<file>`},
		{"a mirror under another file name", testRelease + "b.jar", "a.jar", "mirror_url names the file b.jar; the mirror keeps the upstream file name a.jar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			up := serve(t, map[string][]byte{"/releases/a.jar": jar})
			p, _ := up.preparer(t)
			set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "a", Artefact: []*pinsv0.Artefact{{
				Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Url: up.srv.URL + "/releases/" + tt.file, MirrorUrl: tt.mirror, Sha256: sum(jar),
			}}}}}

			_, err := p.Prepare(context.Background(), set)

			require.ErrorContains(t, err, tt.want)
			require.Zero(t, up.hits.Load())
		})
	}
}

func TestPrepareMirrorRefusesTwoArtefactsWithOneFileNameAndDifferentBytes(t *testing.T) {
	up := serve(t, map[string][]byte{})
	p, _ := up.preparer(t)
	amd, arm := pinsv0.Platform_PLATFORM_LINUX_AMD64, pinsv0.Platform_PLATFORM_LINUX_ARM64
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{{Name: "tool", Artefact: []*pinsv0.Artefact{
		up.artefactFor(amd, "tool.tgz", sum([]byte("amd64"))),
		up.artefactFor(arm, "tool.tgz", sum([]byte("arm64"))),
	}}}}

	_, err := p.Prepare(context.Background(), set)

	require.EqualError(t, err, `pin "tool" linux/arm64 and pin "tool" linux/amd64 both name the mirror file tool.tgz, with different bytes or releases`)
	require.Zero(t, up.hits.Load())
}

func TestUploadCommandNamesTheReleaseAndQuotesThePaths(t *testing.T) {
	r := MirrorRelease{Repository: "abrosimov/daidalos", Tag: "mirror-2026-11-20", Files: []string{"tla2tools.jar", "apalache-0.62.4.tgz"}}

	require.Equal(t, "gh release upload mirror-2026-11-20 --repo abrosimov/daidalos /tmp/mirror/tla2tools.jar /tmp/mirror/apalache-0.62.4.tgz",
		r.UploadCommand("/tmp/mirror"))
	require.Equal(t, "gh release upload mirror-2026-11-20 --repo abrosimov/daidalos '/tmp/the mirror/tla2tools.jar' '/tmp/the mirror/apalache-0.62.4.tgz'",
		r.UploadCommand("/tmp/the mirror"))
}

func TestTheRepositoryPinsMirrorEveryArtefactToOneReleaseUnderItsUpstreamFileName(t *testing.T) {
	set, err := pins.Load(filepath.Join("..", "..", "toolchain", "pins.txtpb"))
	require.NoError(t, err)

	files, err := mirrorFiles(set)

	require.NoError(t, err)
	releases := releasesOf(files)
	require.Len(t, releases, 1)
	require.Equal(t, "abrosimov/daidalos", releases[0].Repository)
	require.Equal(t, "mirror-2026-11-20", releases[0].Tag)
	for _, pin := range set.GetPin() {
		for _, a := range pin.GetArtefact() {
			name, err := layout.ArtefactFileName(a.GetUrl())
			require.NoError(t, err)
			require.Equal(t, "https://github.com/abrosimov/daidalos/releases/download/mirror-2026-11-20/"+name, a.GetMirrorUrl(), pin.GetName())
		}
	}
}
