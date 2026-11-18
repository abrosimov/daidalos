package supply

// ariadne-kadmou[rebuild-reads-the-mirror|tests|kadmos://oikos/scenarios/2026/11/SC-00043-a-release-rebuilds-from-the-mirror-after-upstream-moved.md]

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

func (u *upstream) mirroredPin(name, file, sha, movingTag string) *pinsv0.Pin {
	p := u.pin(name, file, sha)
	p.Artefact[0].MirrorUrl = u.srv.URL + "/mirror/" + file
	p.Build.MovingTag = movingTag
	return p
}

func installOnePin(t *testing.T, up *upstream, pin *pinsv0.Pin) (Installer, string, error) {
	t.Helper()
	in, log := up.installer(t)
	err := in.Install(context.Background(), &pinsv0.PinSet{Pin: []*pinsv0.Pin{pin}}, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	return in, log.String(), err
}

func requireInstalledJar(t *testing.T, in Installer, pin, file string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(in.Dest, pin, file))
	require.NoError(t, err)
	require.Equal(t, jar, got)
}

func requireNothingInstalled(t *testing.T, in Installer, pin string) {
	t.Helper()
	left, err := os.ReadDir(filepath.Join(in.Dest, pin))
	require.NoError(t, err)
	require.Empty(t, left)
	parts, err := filepath.Glob(filepath.Join(in.Dest, ".*.part"))
	require.NoError(t, err)
	require.Empty(t, parts)
}

func TestARebuildReadsTheMirrorWhenUpstreamServesOtherBytesUnderThePinnedName(t *testing.T) {
	replaced := []byte("bytes upstream published later under the same name")
	up := serve(t, map[string][]byte{"/releases/a.jar": replaced, "/mirror/a.jar": jar})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "")

	in, log, err := installOnePin(t, up, pin)

	require.NoError(t, err)
	requireInstalledJar(t, in, "a", "a.jar")
	require.Contains(t, log, "ArtefactVerified a 1.0 linux/amd64 sha256 "+sum(jar)+" build b-a commit c-a from mirror "+up.srv.URL+"/mirror/a.jar"+
		" after upstream failed: "+up.srv.URL+"/releases/a.jar has sha256 "+sum(replaced)+"\n")
	require.Equal(t, []string{"/releases/a.jar", "/mirror/a.jar"}, up.requested())
}

func TestAnImmutableReleaseIsReadFromTheMirrorWhenUpstreamNoLongerServesIt(t *testing.T) {
	up := serve(t, map[string][]byte{"/mirror/a.jar": jar})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "")

	in, log, err := installOnePin(t, up, pin)

	require.NoError(t, err)
	requireInstalledJar(t, in, "a", "a.jar")
	require.Contains(t, log, "from mirror "+up.srv.URL+"/mirror/a.jar after upstream failed: downloading "+up.srv.URL+"/releases/a.jar: 404 Not Found\n")
}

func TestAnImmutableReleaseIsReadFromTheMirrorWhenUpstreamCannotBeReached(t *testing.T) {
	up := serve(t, map[string][]byte{"/mirror/a.jar": jar})
	gone := httptest.NewTLSServer(nil)
	gone.Close()
	pin := up.mirroredPin("a", "a.jar", sum(jar), "")
	pin.Artefact[0].Url = gone.URL + "/releases/a.jar"

	in, log, err := installOnePin(t, up, pin)

	require.NoError(t, err)
	requireInstalledJar(t, in, "a", "a.jar")
	require.Contains(t, log, "from mirror "+up.srv.URL+"/mirror/a.jar after upstream failed: downloading "+gone.URL+"/releases/a.jar: ")
}

func TestAMovingTagBuildWithAMirrorIsReadFromTheMirrorAlone(t *testing.T) {
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/mirror/a.jar": jar})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "v1.8.0")

	in, log, err := installOnePin(t, up, pin)

	require.NoError(t, err)
	requireInstalledJar(t, in, "a", "a.jar")
	require.Contains(t, log, "from mirror "+up.srv.URL+"/mirror/a.jar\n")
	require.Equal(t, []string{"/mirror/a.jar"}, up.requested())
}

func TestAMovingTagBuildIsReadFromUpstreamWhileTheMirrorLacksTheFile(t *testing.T) {
	up := serve(t, map[string][]byte{"/releases/a.jar": jar})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "v1.8.0")

	in, log, err := installOnePin(t, up, pin)

	require.NoError(t, err)
	requireInstalledJar(t, in, "a", "a.jar")
	require.Contains(t, log, "from upstream "+up.srv.URL+"/releases/a.jar after mirror failed: downloading "+up.srv.URL+"/mirror/a.jar: 404 Not Found\n")
}

func TestAMovingTagBuildWhoseMirrorServesOtherBytesIsRefusedWithoutReadingUpstream(t *testing.T) {
	other := []byte("not the pinned bytes")
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/mirror/a.jar": other})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "v1.8.0")

	in, _, err := installOnePin(t, up, pin)

	var rejected *ArtefactRejectedError
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, ArtefactRejectedError{
		Pin: "a", Version: "1.0", Platform: "linux/amd64", URL: up.srv.URL + "/mirror/a.jar", Want: sum(jar), Got: sum(other),
	}, *rejected)
	require.Equal(t, []string{"/mirror/a.jar"}, up.requested())
	requireNothingInstalled(t, in, "a")
}

func TestAnArtefactNeitherSourceServesAsPinnedIsRefused(t *testing.T) {
	atUpstream := []byte("upstream's other bytes")
	atMirror := []byte("the mirror's other bytes")
	up := serve(t, map[string][]byte{"/releases/a.jar": atUpstream, "/mirror/a.jar": atMirror})
	pin := up.mirroredPin("a", "a.jar", sum(jar), "")

	in, log, err := installOnePin(t, up, pin)

	require.EqualError(t, err, `pin "a": no source serves the pinned bytes: `+
		"upstream: ArtefactRejected a 1.0 linux/amd64: "+up.srv.URL+"/releases/a.jar has sha256 "+sum(atUpstream)+", the pin says "+sum(jar)+"; refusing it; "+
		"mirror: ArtefactRejected a 1.0 linux/amd64: "+up.srv.URL+"/mirror/a.jar has sha256 "+sum(atMirror)+", the pin says "+sum(jar)+"; refusing it")
	var rejected *ArtefactRejectedError
	require.ErrorAs(t, err, &rejected)
	require.NotContains(t, log, "ArtefactVerified")
	requireNothingInstalled(t, in, "a")
}
