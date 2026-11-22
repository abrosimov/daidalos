package checkpins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	gitHubAPI      = "https://api.github.com"
	dockerHubAuth  = "https://auth.docker.io/token"
	dockerHub      = "https://registry-1.docker.io"
	checksumSuffix = ".sha256.txt"

	// A release document describes every asset of the release.
	maxReleaseBody = 8 << 20
	maxSmallBody   = 64 << 10
	maxIndexBody   = 1 << 20

	// requestTimeout bounds one request; every answer is a small document.
	requestTimeout = time.Minute
)

var (
	sha256Hex         = regexp.MustCompile(`^[0-9a-f]{64}$`)
	commitHex         = regexp.MustCompile(`^[0-9a-f]{40}$`)
	releaseAssetPath  = regexp.MustCompile(`^/([^/]+)/([^/]+)/releases/download/([^/]+)/([^/]+)$`)
	gitHubProjectPath = regexp.MustCompile(`^/([^/]+)/([^/]+)$`)
)

var ErrNotPublished = errors.New("the publisher does not state it")

type HTTPSource struct {
	Client *http.Client
	// GitHubToken, when set, authenticates the requests to the GitHub API,
	// whose anonymous rate limit a shared runner can exhaust.
	GitHubToken string
	releases    map[string][]releaseAssetJSON
}

func NewHTTPSource(gitHubToken string) *HTTPSource {
	return &HTTPSource{Client: &http.Client{Timeout: requestTimeout}, GitHubToken: gitHubToken}
}

type releaseAssetJSON struct {
	Name   string  `json:"name"`
	Digest *string `json:"digest"`
}

func (s *HTTPSource) ReleaseAssetDigest(ctx context.Context, repository, tag, asset string) (string, error) {
	assets, err := s.release(ctx, repository, tag)
	if err != nil {
		return "", err
	}
	for _, a := range assets {
		if a.Name != asset {
			continue
		}
		if a.Digest == nil {
			return "", fmt.Errorf("the release %s %s: asset %s: %w", repository, tag, asset, ErrNotPublished)
		}
		digest, ok := strings.CutPrefix(*a.Digest, "sha256:")
		if !ok || !sha256Hex.MatchString(digest) {
			return "", fmt.Errorf("the release %s %s: asset %s has the digest %q, not sha256:<64 lowercase hex digits>", repository, tag, asset, *a.Digest)
		}
		return digest, nil
	}
	return "", fmt.Errorf("the release %s %s has no asset %s", repository, tag, asset)
}

func (s *HTTPSource) release(ctx context.Context, repository, tag string) ([]releaseAssetJSON, error) {
	cacheKey := repository + "@" + tag
	if assets, ok := s.releases[cacheKey]; ok {
		return assets, nil
	}
	body, err := s.get(ctx, gitHubAPI+"/repos/"+repository+"/releases/tags/"+url.PathEscape(tag), s.gitHubHeader("application/vnd.github+json"), maxReleaseBody)
	if err != nil {
		return nil, err
	}
	var release struct {
		Assets []releaseAssetJSON `json:"assets"`
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, fmt.Errorf("reading the release %s %s: %w", repository, tag, err)
	}
	if s.releases == nil {
		s.releases = map[string][]releaseAssetJSON{}
	}
	s.releases[cacheKey] = release.Assets
	return release.Assets, nil
}

func (s *HTTPSource) TagCommit(ctx context.Context, repository, ref string) (string, error) {
	body, err := s.get(ctx, gitHubAPI+"/repos/"+repository+"/commits/"+url.PathEscape(ref), s.gitHubHeader("application/vnd.github.sha"), maxSmallBody)
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(body))
	if !commitHex.MatchString(commit) {
		return "", fmt.Errorf("%s at %s: the answer is not a 40-character lowercase hex commit", repository, ref)
	}
	return commit, nil
}

func (s *HTTPSource) ChecksumFile(ctx context.Context, assetURL string) (string, error) {
	u, err := url.Parse(assetURL)
	if err != nil {
		return "", fmt.Errorf("parsing %q: %w", assetURL, err)
	}
	asset := path.Base(u.Path)
	checksumURL := assetURL + checksumSuffix
	body, err := s.get(ctx, checksumURL, http.Header{}, maxSmallBody)
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(body))
	if len(fields) == 0 || !sha256Hex.MatchString(fields[0]) {
		return "", fmt.Errorf("%s does not start with a sha256", checksumURL)
	}
	if len(fields) > 1 && strings.TrimPrefix(fields[1], "*") != asset {
		return "", fmt.Errorf("%s states the digest of %s, not of %s", checksumURL, fields[1], asset)
	}
	return fields[0], nil
}

// ImageManifests reads the index from Docker Hub, the registry of a name with
// no registry host, and refuses an index whose bytes do not carry its digest.
func (s *HTTPSource) ImageManifests(ctx context.Context, name, indexDigest string) (map[pins.Platform]string, error) {
	repository, err := dockerHubRepository(name)
	if err != nil {
		return nil, err
	}
	token, err := s.dockerHubToken(ctx, repository)
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Accept", "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json")
	header.Set("Authorization", "Bearer "+token)
	body, err := s.get(ctx, dockerHub+"/v2/"+repository+"/manifests/"+indexDigest, header, maxIndexBody)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	if got := "sha256:" + hex.EncodeToString(sum[:]); got != indexDigest {
		return nil, fmt.Errorf("the registry served %s as the index %s", got, indexDigest)
	}
	var index struct {
		Manifests []struct {
			Digest   string `json:"digest"`
			Platform struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(body, &index); err != nil {
		return nil, fmt.Errorf("reading the index %s: %w", indexDigest, err)
	}
	manifests := map[pins.Platform]string{}
	for _, m := range index.Manifests {
		platform, err := pins.ParsePlatform(m.Platform.OS + "/" + m.Platform.Architecture)
		if err != nil {
			continue
		}
		if _, ok := manifests[platform]; ok {
			return nil, fmt.Errorf("the index %s names two manifests for %s", indexDigest, pins.PlatformName(platform))
		}
		manifests[platform] = m.Digest
	}
	return manifests, nil
}

func (s *HTTPSource) dockerHubToken(ctx context.Context, repository string) (string, error) {
	query := url.Values{"service": {"registry.docker.io"}, "scope": {"repository:" + repository + ":pull"}}
	body, err := s.get(ctx, dockerHubAuth+"?"+query.Encode(), http.Header{}, maxSmallBody)
	if err != nil {
		return "", err
	}
	var answer struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &answer); err != nil || answer.Token == "" {
		return "", fmt.Errorf("no token from Docker Hub to pull %s", repository)
	}
	return answer.Token, nil
}

func (s *HTTPSource) gitHubHeader(accept string) http.Header {
	header := http.Header{}
	header.Set("Accept", accept)
	header.Set("X-GitHub-Api-Version", "2022-11-28")
	if s.GitHubToken != "" {
		header.Set("Authorization", "Bearer "+s.GitHubToken)
	}
	return header
}

func (s *HTTPSource) get(ctx context.Context, rawURL string, header http.Header, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building the request for %s: %w", rawURL, err)
	}
	req.Header = header
	req.Header.Set("User-Agent", "daidalos-checkpins")
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", rawURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("reading %s: %s", rawURL, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", rawURL, err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("reading %s: the answer exceeds %d bytes", rawURL, limit)
	}
	return body, nil
}

// releaseAsset splits https://github.com/<owner>/<name>/releases/download/<tag>/<asset>.
func releaseAsset(rawURL string) (repository, tag, asset string, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", "", fmt.Errorf("parsing %q: %w", rawURL, err)
	}
	m := releaseAssetPath.FindStringSubmatch(u.Path)
	if u.Scheme != "https" || u.Host != "github.com" || m == nil {
		return "", "", "", fmt.Errorf("%q is not https://github.com/<owner>/<repository>/releases/download/<tag>/<file>", rawURL)
	}
	return m[1] + "/" + m[2], m[3], m[4], nil
}

func gitHubRepository(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parsing %q: %w", rawURL, err)
	}
	m := gitHubProjectPath.FindStringSubmatch(u.Path)
	if u.Scheme != "https" || u.Host != "github.com" || m == nil {
		return "", fmt.Errorf("the build repository %q is not https://github.com/<owner>/<repository>", rawURL)
	}
	return m[1] + "/" + m[2], nil
}

// dockerHubRepository is the repository of `name[:tag]`, `library/name` for an
// official image.
func dockerHubRepository(name string) (string, error) {
	repository := name
	if i := strings.LastIndex(repository, ":"); i > strings.LastIndex(repository, "/") {
		repository = repository[:i]
	}
	first, _, hasNamespace := strings.Cut(repository, "/")
	if hasNamespace && (strings.ContainsAny(first, ".:") || first == "localhost") {
		return "", fmt.Errorf("the base image %s is not on Docker Hub, the one registry checkpins reads", name)
	}
	if !hasNamespace {
		repository = "library/" + repository
	}
	return repository, nil
}
