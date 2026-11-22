package checkpins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	assetDigest  = "b781b53bba32fac14ac2e02b0332e1dc2edc64cb7b850c0608d8142cc7aa2ef4"
	otherDigest  = "68982529869257d0ee6b824ec5aa270ff8b118bb438670da0b97ebdab178d7fb"
	releaseRoute = "api.github.com/repos/apalache-mc/apalache/releases/tags/v0.62.4"
	jdkAsset     = "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5%2B8/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz"
	jdkChecksum  = "github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5+8/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz.sha256.txt"
)

// fakeHosts stands in for every host the source reads: a route is the
// host the source asked for and the decoded path.
type fakeHosts struct {
	mu       sync.Mutex
	routes   map[string]http.HandlerFunc
	requests []*http.Request
}

func (p *fakeHosts) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	p.requests = append(p.requests, r)
	handler, ok := p.routes[r.Host+r.URL.Path]
	p.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	handler(w, r)
}

func (p *fakeHosts) seen() []*http.Request {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]*http.Request(nil), p.requests...)
}

// toServer sends every request to the test server, keeping the host it was
// addressed to.
type toServer struct{ server *url.URL }

func (t toServer) RoundTrip(req *http.Request) (*http.Response, error) {
	out := req.Clone(req.Context())
	out.Host = req.URL.Host
	out.URL.Scheme = t.server.Scheme
	out.URL.Host = t.server.Host
	return http.DefaultTransport.RoundTrip(out)
}

func newSource(t *testing.T, token string, routes map[string]http.HandlerFunc) (*HTTPSource, *fakeHosts) {
	t.Helper()
	p := &fakeHosts{routes: routes}
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	src := NewHTTPSource(token)
	src.Client.Transport = toServer{server: u}
	return src, p
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }
}

func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func TestReleaseAssetDigestIsTheDigestGitHubStatesAskedOncePerRelease(t *testing.T) {
	src, p := newSource(t, "the-token", map[string]http.HandlerFunc{releaseRoute: answer(`{"assets": [
		{"name": "apalache-0.62.4.tgz", "digest": "sha256:` + assetDigest + `"},
		{"name": "apalache-0.62.4.zip", "digest": "sha256:` + otherDigest + `"}]}`)})

	tgz, err := src.ReleaseAssetDigest(context.Background(), "apalache-mc/apalache", "v0.62.4", "apalache-0.62.4.tgz")
	require.NoError(t, err)
	zip, err := src.ReleaseAssetDigest(context.Background(), "apalache-mc/apalache", "v0.62.4", "apalache-0.62.4.zip")
	require.NoError(t, err)

	require.Equal(t, assetDigest, tgz)
	require.Equal(t, otherDigest, zip)
	requests := p.seen()
	require.Len(t, requests, 1)
	require.Equal(t, "application/vnd.github+json", requests[0].Header.Get("Accept"))
	require.Equal(t, "2022-11-28", requests[0].Header.Get("X-GitHub-Api-Version"))
	require.Equal(t, "Bearer the-token", requests[0].Header.Get("Authorization"))
	require.Equal(t, "daidalos-checkpins", requests[0].Header.Get("User-Agent"))
}

func TestReleaseAssetDigestSendsNoAuthorisationWithoutAToken(t *testing.T) {
	src, p := newSource(t, "", map[string]http.HandlerFunc{releaseRoute: answer(`{"assets": [{"name": "a.tgz", "digest": "sha256:` + assetDigest + `"}]}`)})

	_, err := src.ReleaseAssetDigest(context.Background(), "apalache-mc/apalache", "v0.62.4", "a.tgz")

	require.NoError(t, err)
	require.Empty(t, p.seen()[0].Header.Values("Authorization"))
}

func TestReleaseAssetDigestEscapesTheTag(t *testing.T) {
	src, p := newSource(t, "", map[string]http.HandlerFunc{
		"api.github.com/repos/o/r/releases/tags/release/1.0": answer(`{"assets": [{"name": "a.tgz", "digest": "sha256:` + assetDigest + `"}]}`),
	})

	_, err := src.ReleaseAssetDigest(context.Background(), "o/r", "release/1.0", "a.tgz")

	require.NoError(t, err)
	require.Equal(t, "/repos/o/r/releases/tags/release%2F1.0", p.seen()[0].URL.EscapedPath())
}

func TestReleaseAssetDigestRefusesWhatGitHubDoesNotStateAsASha256(t *testing.T) {
	tests := []struct {
		name   string
		assets string
		want   string
	}{
		{"no digest", `[{"name": "a.tgz", "digest": null}]`, ""},
		{"no such asset", `[{"name": "b.tgz", "digest": "sha256:` + assetDigest + `"}]`, "the release o/r v1 has no asset a.tgz"},
		{"another algorithm", `[{"name": "a.tgz", "digest": "sha512:` + assetDigest + `"}]`, "not sha256:<64 lowercase hex digits>"},
		{"no algorithm", `[{"name": "a.tgz", "digest": "` + assetDigest + `"}]`, "not sha256:<64 lowercase hex digits>"},
		{"upper case", `[{"name": "a.tgz", "digest": "sha256:` + strings.ToUpper(assetDigest) + `"}]`, "not sha256:<64 lowercase hex digits>"},
		{"too short", `[{"name": "a.tgz", "digest": "sha256:` + assetDigest[:63] + `"}]`, "not sha256:<64 lowercase hex digits>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, _ := newSource(t, "", map[string]http.HandlerFunc{"api.github.com/repos/o/r/releases/tags/v1": answer(`{"assets": ` + tt.assets + `}`)})

			_, err := src.ReleaseAssetDigest(context.Background(), "o/r", "v1", "a.tgz")

			if tt.want == "" {
				require.ErrorIs(t, err, ErrNotPublished)
				return
			}
			require.ErrorContains(t, err, tt.want)
			require.NotErrorIs(t, err, ErrNotPublished)
		})
	}
}

func TestReleaseAssetDigestRefusesAFailedOrUnreadableAnswer(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"not found", status(http.StatusNotFound), "404 Not Found"},
		{"rate limited", status(http.StatusForbidden), "403 Forbidden"},
		{"not JSON", answer("<html>"), "reading the release o/r v1: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, _ := newSource(t, "", map[string]http.HandlerFunc{"api.github.com/repos/o/r/releases/tags/v1": tt.handler})

			_, err := src.ReleaseAssetDigest(context.Background(), "o/r", "v1", "a.tgz")

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestTagCommitIsTheFullCommitGitHubNames(t *testing.T) {
	commit := "7954daf7563a69cce9d0b89c8542e40bf46f7c6e"
	src, p := newSource(t, "", map[string]http.HandlerFunc{"api.github.com/repos/apalache-mc/apalache/commits/v0.62.4": answer(commit + "\n")})

	got, err := src.TagCommit(context.Background(), "apalache-mc/apalache", "v0.62.4")

	require.NoError(t, err)
	require.Equal(t, commit, got)
	require.Equal(t, "application/vnd.github.sha", p.seen()[0].Header.Get("Accept"))
}

func TestTagCommitRefusesAnAnswerThatIsNotAFullLowercaseCommit(t *testing.T) {
	commit := "7954daf7563a69cce9d0b89c8542e40bf46f7c6e"
	for name, body := range map[string]string{
		"short":      commit[:7],
		"upper case": strings.ToUpper(commit),
		"JSON":       `{"sha": "` + commit + `"}`,
		"empty":      "",
		"two":        commit + "\n" + commit,
	} {
		t.Run(name, func(t *testing.T) {
			src, _ := newSource(t, "", map[string]http.HandlerFunc{"api.github.com/repos/o/r/commits/v1": answer(body)})

			_, err := src.TagCommit(context.Background(), "o/r", "v1")

			require.EqualError(t, err, "o/r at v1: the answer is not a 40-character lowercase hex commit")
		})
	}
}

func TestAnAnswerLargerThanItsLimitIsRefused(t *testing.T) {
	route := "api.github.com/repos/o/r/commits/v1"

	src, _ := newSource(t, "", map[string]http.HandlerFunc{route: answer(strings.Repeat("a", maxSmallBody))})
	_, err := src.TagCommit(context.Background(), "o/r", "v1")
	require.ErrorContains(t, err, "the answer is not a 40-character", "an answer of the limit is read")

	src, _ = newSource(t, "", map[string]http.HandlerFunc{route: answer(strings.Repeat("a", maxSmallBody+1))})
	_, err = src.TagCommit(context.Background(), "o/r", "v1")
	require.ErrorContains(t, err, fmt.Sprintf("the answer exceeds %d bytes", maxSmallBody))
}

func TestARequestEndsWithItsContext(t *testing.T) {
	src, p := newSource(t, "", map[string]http.HandlerFunc{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := src.TagCommit(ctx, "o/r", "v1")

	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, p.seen())
}

func TestChecksumFileIsTheDigestThePublishersFileBesideTheAssetStates(t *testing.T) {
	for name, body := range map[string]string{
		"with the file name":       assetDigest + "  OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz\n",
		"in binary mode":           assetDigest + " *OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz\n",
		"the digest alone":         assetDigest + "\n",
		"without a newline at end": assetDigest,
	} {
		t.Run(name, func(t *testing.T) {
			src, p := newSource(t, "the-token", map[string]http.HandlerFunc{jdkChecksum: answer(body)})

			got, err := src.ChecksumFile(context.Background(), jdkAsset)

			require.NoError(t, err)
			require.Equal(t, assetDigest, got)
			require.Empty(t, p.seen()[0].Header.Values("Authorization"), "the GitHub token goes to the API only")
		})
	}
}

func TestChecksumFileRefusesAFileThatDoesNotStateTheAssetsSha256(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"another asset's digest", assetDigest + "  OpenJDK25U-jdk_aarch64_linux_hotspot_25.0.5_8.tar.gz\n",
			"states the digest of OpenJDK25U-jdk_aarch64_linux_hotspot_25.0.5_8.tar.gz, not of OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz"},
		{"empty", "", "does not start with a sha256"},
		{"upper case", strings.ToUpper(assetDigest) + "  OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz", "does not start with a sha256"},
		{"with an algorithm", "sha256:" + assetDigest, "does not start with a sha256"},
		{"an HTML page", "<html><body>Not Found</body></html>", "does not start with a sha256"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, _ := newSource(t, "", map[string]http.HandlerFunc{jdkChecksum: answer(tt.body)})

			_, err := src.ChecksumFile(context.Background(), jdkAsset)

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestChecksumFileRefusesAMissingFile(t *testing.T) {
	src, _ := newSource(t, "", map[string]http.HandlerFunc{})

	_, err := src.ChecksumFile(context.Background(), jdkAsset)

	require.ErrorContains(t, err, "404 Not Found")
}

// registry serves the index body for the repository, behind a token for
// pulling it.
func registry(repository, body string) map[string]http.HandlerFunc {
	sum := sha256.Sum256([]byte(body))
	return map[string]http.HandlerFunc{
		"auth.docker.io/token": answer(`{"token": "pull-token"}`),
		"registry-1.docker.io/v2/" + repository + "/manifests/sha256:" + hex.EncodeToString(sum[:]): answer(body),
	}
}

func digestOf(body string) string {
	sum := sha256.Sum256([]byte(body))
	return "sha256:" + hex.EncodeToString(sum[:])
}

const ubuntuIndex = `{"schemaVersion": 2, "mediaType": "application/vnd.oci.image.index.v1+json", "manifests": [
	{"digest": "sha256:1111111111111111111111111111111111111111111111111111111111111111", "platform": {"architecture": "amd64", "os": "linux"}},
	{"digest": "sha256:2222222222222222222222222222222222222222222222222222222222222222", "platform": {"architecture": "arm64", "os": "linux", "variant": "v8"}},
	{"digest": "sha256:3333333333333333333333333333333333333333333333333333333333333333", "platform": {"architecture": "s390x", "os": "linux"}},
	{"digest": "sha256:4444444444444444444444444444444444444444444444444444444444444444", "platform": {"architecture": "unknown", "os": "unknown"}}]}`

func TestImageManifestsAreThePlatformManifestsOfTheIndexDockerHubServes(t *testing.T) {
	src, p := newSource(t, "the-github-token", registry("library/ubuntu", ubuntuIndex))

	got, err := src.ImageManifests(context.Background(), "ubuntu:24.04", digestOf(ubuntuIndex))

	require.NoError(t, err)
	require.Equal(t, map[pins.Platform]string{
		pins.LinuxAMD64: "sha256:1111111111111111111111111111111111111111111111111111111111111111",
		pins.LinuxARM64: "sha256:2222222222222222222222222222222222222222222222222222222222222222",
	}, got)
	requests := p.seen()
	require.Len(t, requests, 2)
	token, index := requests[0], requests[1]
	require.Equal(t, url.Values{"service": {"registry.docker.io"}, "scope": {"repository:library/ubuntu:pull"}}, token.URL.Query())
	require.Empty(t, token.Header.Values("Authorization"), "the GitHub token goes to the API only")
	require.Equal(t, "Bearer pull-token", index.Header.Get("Authorization"))
	require.Contains(t, index.Header.Get("Accept"), "application/vnd.oci.image.index.v1+json")
	require.Contains(t, index.Header.Get("Accept"), "application/vnd.docker.distribution.manifest.list.v2+json")
}

func TestImageManifestsReadTheRepositoryOfTheImageName(t *testing.T) {
	for name, repository := range map[string]string{
		"ubuntu":                 "library/ubuntu",
		"ubuntu:24.04":           "library/ubuntu",
		"abrosimov/base:1.0":     "abrosimov/base",
		"abrosimov/base":         "abrosimov/base",
		"library/debian:12-slim": "library/debian",
	} {
		t.Run(name, func(t *testing.T) {
			src, p := newSource(t, "", registry(repository, ubuntuIndex))

			_, err := src.ImageManifests(context.Background(), name, digestOf(ubuntuIndex))

			require.NoError(t, err)
			require.Equal(t, "repository:"+repository+":pull", p.seen()[0].URL.Query().Get("scope"))
		})
	}
}

func TestImageManifestsRefuseAnImageOnAnotherRegistryWithoutAskingIt(t *testing.T) {
	for _, name := range []string{"ghcr.io/x/y:1", "localhost/x", "localhost:5000/x:1", "registry.example.com/team/base"} {
		t.Run(name, func(t *testing.T) {
			src, p := newSource(t, "", map[string]http.HandlerFunc{})

			_, err := src.ImageManifests(context.Background(), name, digestOf(ubuntuIndex))

			require.EqualError(t, err, "the base image "+name+" is not on Docker Hub, the one registry checkpins reads")
			require.Empty(t, p.seen())
		})
	}
}

func TestImageManifestsRefuseAnIndexWhoseBytesDoNotCarryItsDigest(t *testing.T) {
	pinned := digestOf(ubuntuIndex)
	src, _ := newSource(t, "", map[string]http.HandlerFunc{
		"auth.docker.io/token": answer(`{"token": "pull-token"}`),
		"registry-1.docker.io/v2/library/ubuntu/manifests/" + pinned: answer(ubuntuIndex + "\n"),
	})

	_, err := src.ImageManifests(context.Background(), "ubuntu:24.04", pinned)

	require.EqualError(t, err, "the registry served "+digestOf(ubuntuIndex+"\n")+" as the index "+pinned)
}

func TestImageManifestsRefuseAnIndexWithTwoManifestsForOnePlatform(t *testing.T) {
	index := `{"manifests": [
		{"digest": "sha256:1111111111111111111111111111111111111111111111111111111111111111", "platform": {"architecture": "arm64", "os": "linux", "variant": "v8"}},
		{"digest": "sha256:2222222222222222222222222222222222222222222222222222222222222222", "platform": {"architecture": "arm64", "os": "linux"}}]}`
	src, _ := newSource(t, "", registry("library/ubuntu", index))

	_, err := src.ImageManifests(context.Background(), "ubuntu:24.04", digestOf(index))

	require.EqualError(t, err, "the index "+digestOf(index)+" names two manifests for linux/arm64")
}

func TestImageManifestsRefuseAnUnreadableIndex(t *testing.T) {
	index := `{"manifests": "none"}`
	src, _ := newSource(t, "", registry("library/ubuntu", index))

	_, err := src.ImageManifests(context.Background(), "ubuntu:24.04", digestOf(index))

	require.ErrorContains(t, err, "reading the index "+digestOf(index)+": ")
}

func TestImageManifestsNeedAPullToken(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"no token in the answer", answer(`{"access_token": ""}`), "no token from Docker Hub to pull library/ubuntu"},
		{"not JSON", answer("denied"), "no token from Docker Hub to pull library/ubuntu"},
		{"refused", status(http.StatusUnauthorized), "401 Unauthorized"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes := registry("library/ubuntu", ubuntuIndex)
			routes["auth.docker.io/token"] = tt.handler
			src, p := newSource(t, "", routes)

			_, err := src.ImageManifests(context.Background(), "ubuntu:24.04", digestOf(ubuntuIndex))

			require.ErrorContains(t, err, tt.want)
			require.Len(t, p.seen(), 1, "the index is not asked for without a token")
		})
	}
}
