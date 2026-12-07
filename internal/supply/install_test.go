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
	"github.com/abrosimov/daidalos/internal/pins"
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

func (u *upstream) pin(name, file, sha string) *pins.Pin {
	return &pins.Pin{
		Name:    name,
		Version: "1.0",
		Build:   pins.BuildIdentity{BuildID: "b-" + name, Commit: "c-" + name},
		Artefacts: []pins.Artefact{{
			Platform: pins.LinuxAMD64,
			URL:      u.srv.URL + "/releases/" + file,
			SHA256:   sha,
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
	set := &pins.Set{Pins: []*pins.Pin{up.pin("a", "a.jar", sum(jar)), up.pin("tool", "tool-1.0.tar.gz", sum(archive))}}

	require.NoError(t, in.Install(context.Background(), set, pins.LinuxAMD64))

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
	set := &pins.Set{Pins: []*pins.Pin{up.pin("a", "a.jar", sum(jar)), up.pin("b", "b.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pins.LinuxAMD64)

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
	both.Artefacts = append(both.Artefacts, pins.Artefact{Platform: pins.LinuxARM64, URL: both.Artefacts[0].URL, SHA256: sum(jar)})
	set := &pins.Set{Pins: []*pins.Pin{both, up.pin("tlapm", "tlapm.tar.gz", sum(jar)), up.pin("z", "z.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pins.LinuxARM64)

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
	set := &pins.Set{Pins: []*pins.Pin{up.pin("tool", "tool.tgz", sum(archive))}}

	err := in.Install(context.Background(), set, pins.LinuxAMD64)

	require.ErrorContains(t, err, "the archive unpacks to 2 top-level entries; the image layout needs exactly one directory")
}

func TestInstallReportsAnUpstreamThatDoesNotServeTheArtefact(t *testing.T) {
	up := serve(t, map[string][]byte{})
	in, _ := up.installer(t)
	set := &pins.Set{Pins: []*pins.Pin{up.pin("a", "a.jar", sum(jar))}}

	err := in.Install(context.Background(), set, pins.LinuxAMD64)

	require.ErrorContains(t, err, `pin "a": downloading `+up.srv.URL+"/releases/a.jar: 404 Not Found")
}

func TestInstallPlacesARunnableBinaryAndTheComponentsCarriedBesideIt(t *testing.T) {
	binary := []byte("\x7fELF not really")
	evaluator := tarGz(t, member{name: "quint_evaluator", typeflag: tar.TypeReg, body: "x", mode: 0o755})
	up := serve(t, map[string][]byte{"/releases/quint-linux-amd64": binary, "/releases/evaluator.tar.gz": evaluator})
	in, log := up.installer(t)
	quint := up.pin("quint", "quint-linux-amd64", sum(binary))
	quint.Components = []pins.Component{
		{Name: "deno", Version: "2.9.8"},
		{Name: "evaluator", Version: "0.8.0", Commit: "c-evaluator", Path: "quint-home/rust-evaluator-v0.8.0", Artefacts: []pins.Artefact{
			{Platform: pins.LinuxAMD64, URL: up.srv.URL + "/releases/evaluator.tar.gz", SHA256: sum(evaluator)},
		}},
	}

	require.NoError(t, in.Install(context.Background(), &pins.Set{Pins: []*pins.Pin{quint}}, pins.LinuxAMD64))

	bin, err := os.Stat(filepath.Join(in.Dest, "quint", "quint-linux-amd64"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), bin.Mode().Perm())
	ev, err := os.Stat(filepath.Join(in.Dest, "quint", "quint-home", "rust-evaluator-v0.8.0", "quint_evaluator"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), ev.Mode().Perm())
	require.Contains(t, log.String(), "ArtefactVerified quint/evaluator 0.8.0 linux/amd64 sha256 "+sum(evaluator)+" build 0.8.0 commit c-evaluator from upstream "+up.srv.URL+"/releases/evaluator.tar.gz\n")
}

func TestInstallNamesAComponentWithoutAnArtefactForThePlatformBeforeAnyDownload(t *testing.T) {
	up := serve(t, map[string][]byte{"/releases/a.jar": jar})
	in, _ := up.installer(t)
	a := up.pin("a", "a.jar", sum(jar))
	a.Components = []pins.Component{{Name: "part", Version: "2", Path: "part", Artefacts: []pins.Artefact{
		{Platform: pins.LinuxARM64, URL: up.srv.URL + "/releases/part.tgz", SHA256: sum(jar)},
	}}}

	err := in.Install(context.Background(), &pins.Set{Pins: []*pins.Pin{a}}, pins.LinuxAMD64)

	require.EqualError(t, err, "ArtefactMissing a/part 2 linux/amd64: the pins file names no artefact of this pin for the platform, so the image cannot be built for it; nothing was downloaded")
	require.Zero(t, up.hits.Load())
}
