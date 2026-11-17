package supply

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

type member struct {
	name     string
	typeflag byte
	body     string
	linkname string
	mode     int64
}

func tarGz(t *testing.T, members ...member) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, m := range members {
		mode := m.mode
		if mode == 0 {
			mode = 0o644
		}
		h := &tar.Header{Name: m.name, Typeflag: m.typeflag, Linkname: m.linkname, Mode: mode, Size: int64(len(m.body))}
		require.NoError(t, tw.WriteHeader(h))
		_, err := tw.Write([]byte(m.body))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

type upstream struct {
	srv   *httptest.Server
	hits  atomic.Int32
	mu    sync.Mutex
	paths []string
}

func (u *upstream) requested() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.paths)
}

func serve(t *testing.T, files map[string][]byte) *upstream {
	t.Helper()
	u := &upstream{}
	u.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.hits.Add(1)
		u.mu.Lock()
		u.paths = append(u.paths, r.URL.Path)
		u.mu.Unlock()
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(u.srv.Close)
	return u
}

func (u *upstream) pin(name, file, sha string) *pinsv0.Pin {
	return &pinsv0.Pin{
		Name:    name,
		Version: "1.0",
		Build:   &pinsv0.BuildIdentity{BuildId: "b-" + name, Commit: "c-" + name},
		Artefact: []*pinsv0.Artefact{{
			Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64,
			Url:      u.srv.URL + "/releases/" + file,
			Sha256:   sha,
		}},
	}
}

func (u *upstream) installer(t *testing.T) (Installer, *bytes.Buffer) {
	t.Helper()
	var log bytes.Buffer
	return Installer{Client: u.srv.Client(), Dest: filepath.Join(t.TempDir(), "opt"), Log: &log}, &log
}

var jar = []byte("not really a jar")

func TestInstallPlacesAVerifiedJarAndUnpacksAVerifiedArchiveBehindAHomeLink(t *testing.T) {
	archive := tarGz(t,
		member{name: "tool-1.0/", typeflag: tar.TypeDir, mode: 0o700},
		member{name: "tool-1.0/bin/tool", typeflag: tar.TypeReg, body: "#!/bin/sh\n", mode: 0o700},
		member{name: "tool-1.0/lib/data.txt", typeflag: tar.TypeReg, body: "data", mode: 0o600},
	)
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/releases/tool-1.0.tar.gz": archive})
	in, log := up.installer(t)
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{up.pin("a", "a.jar", sum(jar)), up.pin("tool", "tool-1.0.tar.gz", sum(archive))}}

	require.NoError(t, in.Install(context.Background(), set, pinsv0.Platform_PLATFORM_LINUX_AMD64))

	got, err := os.ReadFile(filepath.Join(in.Dest, "a", "a.jar"))
	require.NoError(t, err)
	require.Equal(t, jar, got)
	launcher, err := os.Stat(filepath.Join(in.Dest, "tool", layout.HomeLink, "bin", "tool"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), launcher.Mode().Perm())
	data, err := os.Stat(filepath.Join(in.Dest, "tool", "tool-1.0", "lib", "data.txt"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o644), data.Mode().Perm())
	require.Contains(t, log.String(), "ArtefactVerified tool 1.0 linux/amd64 sha256 "+sum(archive)+" build b-tool commit c-tool from upstream "+up.srv.URL+"/releases/tool-1.0.tar.gz\n")
	entries, err := os.ReadDir(in.Dest)
	require.NoError(t, err)
	require.Len(t, entries, 2, "nothing but the pin directories is left in the destination")
}

func TestInstallRefusesAWrongDigestAndNamesTheArtefact(t *testing.T) {
	other := []byte("bytes upstream replaced")
	up := serve(t, map[string][]byte{"/releases/a.jar": jar, "/releases/b.jar": other})
	in, _ := up.installer(t)
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{up.pin("a", "a.jar", sum(jar)), up.pin("b", "b.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pinsv0.Platform_PLATFORM_LINUX_AMD64)

	var rejected *ArtefactRejectedError
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, ArtefactRejectedError{
		Pin: "b", Version: "1.0", Platform: "linux/amd64", URL: up.srv.URL + "/releases/b.jar", Want: sum(jar), Got: sum(other),
	}, *rejected)
	require.ErrorContains(t, err, "ArtefactRejected b 1.0 linux/amd64")
	left, err := os.ReadDir(filepath.Join(in.Dest, "b"))
	require.NoError(t, err)
	require.Empty(t, left, "the rejected bytes are not installed")
	matches, err := filepath.Glob(filepath.Join(in.Dest, ".*.part"))
	require.NoError(t, err)
	require.Empty(t, matches, "the rejected download is removed")
}

func TestInstallNamesEveryPinWithoutAnArtefactForThePlatformBeforeAnyDownload(t *testing.T) {
	up := serve(t, map[string][]byte{"/releases/a.jar": jar})
	in, _ := up.installer(t)
	both := up.pin("a", "a.jar", sum(jar))
	both.Artefact = append(both.Artefact, &pinsv0.Artefact{Platform: pinsv0.Platform_PLATFORM_LINUX_ARM64, Url: both.Artefact[0].Url, Sha256: sum(jar)})
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{both, up.pin("tlapm", "tlapm.tar.gz", sum(jar)), up.pin("z", "z.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pinsv0.Platform_PLATFORM_LINUX_ARM64)

	require.EqualError(t, err, "ArtefactMissing tlapm 1.0 linux/arm64: the pins file names no artefact of this pin for the platform, so the image cannot be built for it; nothing was downloaded\n"+
		"ArtefactMissing z 1.0 linux/arm64: the pins file names no artefact of this pin for the platform, so the image cannot be built for it; nothing was downloaded")
	var missing *ArtefactMissingError
	require.ErrorAs(t, err, &missing)
	require.Equal(t, "tlapm", missing.Pin)
	require.Zero(t, up.hits.Load())
}

func TestInstallRefusesAnArchiveWithoutOneTopLevelDirectory(t *testing.T) {
	archive := tarGz(t,
		member{name: "bin/tool", typeflag: tar.TypeReg, body: "x"},
		member{name: "README", typeflag: tar.TypeReg, body: "x"},
	)
	up := serve(t, map[string][]byte{"/releases/tool.tgz": archive})
	in, _ := up.installer(t)
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{up.pin("tool", "tool.tgz", sum(archive))}}

	err := in.Install(context.Background(), set, pinsv0.Platform_PLATFORM_LINUX_AMD64)

	require.ErrorContains(t, err, "the archive unpacks to 2 top-level entries; the image layout needs exactly one directory")
}

func TestInstallReportsAnUpstreamThatDoesNotServeTheArtefact(t *testing.T) {
	up := serve(t, map[string][]byte{})
	in, _ := up.installer(t)
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{up.pin("a", "a.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pinsv0.Platform_PLATFORM_LINUX_AMD64)

	require.ErrorContains(t, err, `pin "a": downloading `+up.srv.URL+"/releases/a.jar: 404 Not Found")
}
