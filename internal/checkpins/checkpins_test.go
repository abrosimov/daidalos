package checkpins

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	staleDigest = "0000000000000000000000000000000000000000000000000000000000000001"
	staleCommit = "0000000000000000000000000000000000000001"
	today       = "2031-02-03"
)

var errUnreachable = errors.New("the publisher did not answer")

// fakeSource states, by default, the values the pins file holds; stated
// overrides one answer, failing makes one fail.
type fakeSource struct {
	urls      map[string]string
	commits   map[string]string
	manifests map[pins.Platform]string
	stated    map[string]string
	failing   map[string]error
	calls     []string
}

func newFakeSource(set *pins.Set) *fakeSource {
	f := &fakeSource{urls: map[string]string{}, commits: map[string]string{}, manifests: map[pins.Platform]string{},
		stated: map[string]string{}, failing: map[string]error{}}
	for _, pin := range set.Pins {
		for _, a := range pin.Artefacts {
			f.urls[a.URL] = a.SHA256
		}
		f.commits[strings.TrimPrefix(pin.Build.Repository, "https://github.com/")+" "+pin.Build.BuildID] = pin.Build.Commit
	}
	for _, m := range set.BaseImage.Manifests {
		f.manifests[m.Platform] = m.Digest
	}
	return f
}

func (f *fakeSource) answer(call, value string) (string, error) {
	f.calls = append(f.calls, call)
	if err, ok := f.failing[call]; ok {
		return "", err
	}
	if v, ok := f.stated[call]; ok {
		return v, nil
	}
	return value, nil
}

func (f *fakeSource) ReleaseAssetDigest(_ context.Context, repository, tag, asset string) (string, error) {
	call := "release " + repository + " " + tag + " " + asset
	value, ok := f.urls["https://github.com/"+repository+"/releases/download/"+tag+"/"+asset]
	if !ok {
		f.calls = append(f.calls, call)
		return "", fmt.Errorf("no asset %s: %w", asset, ErrNotPublished)
	}
	return f.answer(call, value)
}

func (f *fakeSource) TagCommit(_ context.Context, repository, ref string) (string, error) {
	return f.answer("commit "+repository+" "+ref, f.commits[repository+" "+ref])
}

func (f *fakeSource) ChecksumFile(_ context.Context, assetURL string) (string, error) {
	return f.answer("checksum "+assetURL, f.urls[assetURL])
}

func (f *fakeSource) ImageManifests(_ context.Context, name, indexDigest string) (map[pins.Platform]string, error) {
	call := "manifests " + name + " " + indexDigest
	f.calls = append(f.calls, call)
	if err, ok := f.failing[call]; ok {
		return nil, err
	}
	return f.manifests, nil
}

// repositoryCopy is a directory holding a copy of the repository's pins file,
// and its contents.
func repositoryCopy(t *testing.T) (string, []byte, *pins.Set) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", pins.FileName))
	require.NoError(t, err)
	set, err := pins.Parse(data)
	require.NoError(t, err)
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, pins.FileName), data, 0o644))
	return root, data, set
}

func pinsFileIn(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, pins.FileName))
	require.NoError(t, err)
	return data
}

func artefactOf(t *testing.T, set *pins.Set, pin string, platform pins.Platform) pins.Artefact {
	t.Helper()
	p, err := pins.Find(set, pin)
	require.NoError(t, err)
	a, err := pins.ArtefactFor(p, platform)
	require.NoError(t, err)
	return a
}

func releaseCall(t *testing.T, a pins.Artefact) string {
	t.Helper()
	repository, tag, asset, err := releaseAsset(a.URL)
	require.NoError(t, err)
	return "release " + repository + " " + tag + " " + asset
}

// commitCall is the question for the commit of the pin's build.
func commitCall(t *testing.T, set *pins.Set, pin string) string {
	t.Helper()
	p, err := pins.Find(set, pin)
	require.NoError(t, err)
	return "commit " + strings.TrimPrefix(p.Build.Repository, "https://github.com/") + " " + p.Build.BuildID
}

// withValues is data with each key's line set to its value, and the keys in
// the order of their lines.
func withValues(t *testing.T, data []byte, values map[string]string) ([]byte, []string) {
	t.Helper()
	out := string(data)
	line := map[string]int{}
	for key, value := range values {
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `=.*$`)
		loc := re.FindStringIndex(out)
		require.NotNil(t, loc, key)
		line[key] = loc[0]
		out = re.ReplaceAllLiteralString(out, key+"="+value)
	}
	keys := slices.Collect(maps.Keys(values))
	slices.SortFunc(keys, func(a, b string) int { return line[a] - line[b] })
	return []byte(out), keys
}

func TestOfflineRunReportsThePinsMovedByHandAndAsksNoPublisher(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)

	result, err := Run(context.Background(), Config{Root: root, Source: src})

	require.NoError(t, err)
	require.Equal(t, &Result{Pins: 6, ByHand: []string{"tla2tools", "tlapm", "quint"}}, result)
	require.Empty(t, src.calls)
	require.Equal(t, data, pinsFileIn(t, root))
}

// ariadne-kadmou[a-second-copy-of-the-same-apalache-is-refused|tests|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]
func TestAQuintApalacheComponentOfTheImagesApalacheVersionIsRefused(t *testing.T) {
	root, data, set := repositoryCopy(t)
	apalache, err := pins.Find(set, "apalache")
	require.NoError(t, err)
	same, _ := withValues(t, data, map[string]string{"QUINT_COMPONENT_APALACHE_VERSION": apalache.Version})
	require.NoError(t, os.WriteFile(filepath.Join(root, pins.FileName), same, 0o644))

	_, err = Run(context.Background(), Config{Root: root})

	require.ErrorContains(t, err, "the quint pin's apalache component is "+apalache.Version+", the version of the apalache pin")
}

func TestOnlineRunWithEveryValueAsPublishedHasNoFindingAndAsksOnlyTheRenovatePinsPublishers(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.NoError(t, err)
	require.Empty(t, result.Findings)
	require.Empty(t, result.Rewritten)
	require.Equal(t, 10, result.Held, "apalache and community-modules: two digests and a commit each; jdk: two digests; the base image: two manifests")
	require.Equal(t, data, pinsFileIn(t, root))
	jdk := artefactOf(t, set, "jdk", pins.LinuxAMD64)
	require.Contains(t, src.calls, "checksum "+jdk.URL, "the source is given the asset's URL, not its checksum file's")
	require.Contains(t, src.calls, commitCall(t, set, "apalache"))
	require.Contains(t, src.calls, "manifests "+set.BaseImage.Name+" "+set.BaseImage.IndexDigest)
	for _, call := range src.calls {
		require.NotContains(t, call, "tlaplus/tlaplus", "tla2tools is moved by hand")
		require.NotContains(t, call, "tlaplus/tlapm", "tlapm is moved by hand")
	}
	require.Len(t, src.calls, 9)
}

func TestOnlineRunReportsAValueThatDiffersFromItsPublisherAndWritesNothing(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	apalache := artefactOf(t, set, "apalache", pins.LinuxAMD64)
	src.stated[releaseCall(t, apalache)] = staleDigest

	result, err := Run(context.Background(), Config{Root: root, Online: true, Source: src, Today: today})

	require.NoError(t, err)
	repository, tag, _, err := releaseAsset(apalache.URL)
	require.NoError(t, err)
	require.Equal(t, []string{
		fmt.Sprintf("APALACHE_SHA256_linux_amd64 is %q; the release %s %s states %q", apalache.SHA256, repository, tag, staleDigest),
		fmt.Sprintf("APALACHE_SHA256_linux_arm64 is %q; the release %s %s states %q", apalache.SHA256, repository, tag, staleDigest),
	}, result.Findings, "both platforms name the one asset")
	require.Empty(t, result.Rewritten)
	require.Equal(t, data, pinsFileIn(t, root))
}

func TestOnlineWriteRewritesOnlyTheStaleValuesAndTheirPinsDatePinned(t *testing.T) {
	root, data, set := repositoryCopy(t)
	require.NoError(t, os.Chmod(filepath.Join(root, pins.FileName), 0o640))
	src := newFakeSource(set)
	community := artefactOf(t, set, "community-modules", pins.LinuxAMD64)
	jdkARM64 := artefactOf(t, set, "jdk", pins.LinuxARM64)
	src.stated[releaseCall(t, community)] = staleDigest
	src.stated[commitCall(t, set, "apalache")] = staleCommit
	src.stated["checksum "+jdkARM64.URL] = staleDigest
	src.manifests[pins.LinuxARM64] = "sha256:" + staleDigest

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.NoError(t, err)
	want, keys := withValues(t, data, map[string]string{
		"COMMUNITY_MODULES_SHA256_linux_amd64": staleDigest,
		"COMMUNITY_MODULES_SHA256_linux_arm64": staleDigest,
		"COMMUNITY_MODULES_BUILD_PINNED_ON":    today,
		"APALACHE_BUILD_COMMIT":                staleCommit,
		"APALACHE_BUILD_PINNED_ON":             today,
		"JDK_SHA256_linux_arm64":               staleDigest,
		"JDK_BUILD_PINNED_ON":                  today,
		"BASE_IMAGE_DIGEST_linux_arm64":        "sha256:" + staleDigest,
		pins.BaseImagePinnedOnKey:              today,
	})
	require.Equal(t, string(want), string(pinsFileIn(t, root)))
	require.Equal(t, keys, result.Rewritten)
	require.Empty(t, result.Findings)
	info, err := os.Stat(filepath.Join(root, pins.FileName))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	require.Len(t, entries, 1, "no temporary file is left beside the pins file")
}

func TestOnlineWriteLeavesADatePinnedThatIsAlreadyToday(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	apalache, err := pins.Find(set, "apalache")
	require.NoError(t, err)
	src.stated[commitCall(t, set, "apalache")] = staleCommit

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: apalache.Build.PinnedOn})

	require.NoError(t, err)
	require.Equal(t, []string{"APALACHE_BUILD_COMMIT"}, result.Rewritten)
	want, _ := withValues(t, data, map[string]string{"APALACHE_BUILD_COMMIT": staleCommit})
	require.Equal(t, string(want), string(pinsFileIn(t, root)))
}

func TestOnlineWriteRefusesToWriteWhenAnyPublishedValueCannotBeObtained(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	community := artefactOf(t, set, "community-modules", pins.LinuxAMD64)
	jdkARM64 := artefactOf(t, set, "jdk", pins.LinuxARM64)
	src.stated[releaseCall(t, community)] = staleDigest
	src.failing["checksum "+jdkARM64.URL] = errUnreachable
	src.failing[commitCall(t, set, "apalache")] = ErrNotPublished

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.ErrorIs(t, err, errUnreachable)
	require.ErrorIs(t, err, ErrNotPublished)
	require.ErrorContains(t, err, "2 published value(s) could not be obtained")
	require.ErrorContains(t, err, "JDK_SHA256_linux_arm64: ")
	require.ErrorContains(t, err, "APALACHE_BUILD_COMMIT: ")
	require.Nil(t, result)
	require.Equal(t, data, pinsFileIn(t, root))
}

func TestOnlineWriteRefusesToWriteWhenTheBaseImageIndexCannotBeRead(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	src.stated[releaseCall(t, artefactOf(t, set, "apalache", pins.LinuxAMD64))] = staleDigest
	src.failing["manifests "+set.BaseImage.Name+" "+set.BaseImage.IndexDigest] = errUnreachable

	_, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.ErrorIs(t, err, errUnreachable)
	require.ErrorContains(t, err, "the base image "+set.BaseImage.Name+": ")
	require.Equal(t, data, pinsFileIn(t, root))
}

func TestOnlineWriteRefusesAnIndexWithoutAManifestThePinsFileNames(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	delete(src.manifests, pins.LinuxARM64)

	_, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.ErrorContains(t, err, "BASE_IMAGE_DIGEST_linux_arm64: the index "+set.BaseImage.IndexDigest+" names no manifest for linux/arm64")
	require.Equal(t, data, pinsFileIn(t, root))
}

func TestOnlineWriteRefusesAStatedValueThePinsFileCannotHold(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	src.stated["checksum "+artefactOf(t, set, "jdk", pins.LinuxAMD64).URL] = "NOT A DIGEST"

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.ErrorIs(t, err, ErrDigestsNotWritten)
	require.Nil(t, result)
	require.Equal(t, data, pinsFileIn(t, root))
}

func TestOnlineWriteThatCannotReplaceThePinsFileLeavesItAsItWas(t *testing.T) {
	root, data, set := repositoryCopy(t)
	src := newFakeSource(set)
	src.stated[commitCall(t, set, "apalache")] = staleCommit
	require.NoError(t, os.Chmod(root, 0o500))
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })

	result, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: src, Today: today})

	require.ErrorIs(t, err, ErrDigestsNotWritten)
	require.Nil(t, result)
	require.Equal(t, data, pinsFileIn(t, root))
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestOnlineRunRefusesAPublishedPinWhoseURLsAreNotGitHubs(t *testing.T) {
	tests := []struct {
		name, from, to, key string
	}{
		{"an asset outside a GitHub release", "APALACHE_URL_linux_amd64=https://github.com/", "APALACHE_URL_linux_amd64=https://example.org/", "APALACHE_SHA256_linux_amd64"},
		{"a build repository outside GitHub", "APALACHE_BUILD_REPOSITORY=https://github.com/", "APALACHE_BUILD_REPOSITORY=https://gitlab.com/", "APALACHE_BUILD_COMMIT"},
		{"a build repository with a subpath", "APALACHE_BUILD_REPOSITORY=https://github.com/apalache-mc/apalache", "APALACHE_BUILD_REPOSITORY=https://github.com/apalache-mc/apalache/tree/main", "APALACHE_BUILD_COMMIT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, data, set := repositoryCopy(t)
			require.Contains(t, string(data), tt.from)
			data = []byte(strings.Replace(string(data), tt.from, tt.to, 1))
			require.NoError(t, os.WriteFile(filepath.Join(root, pins.FileName), data, 0o644))

			_, err := Run(context.Background(), Config{Root: root, Online: true, Write: true, Source: newFakeSource(set), Today: today})

			require.ErrorContains(t, err, tt.key+": ")
			require.ErrorContains(t, err, "is not https://github.com/<owner>/")
			require.Equal(t, data, pinsFileIn(t, root))
		})
	}
}

func TestOnlineRunNeedsASource(t *testing.T) {
	root, _, _ := repositoryCopy(t)

	_, err := Run(context.Background(), Config{Root: root, Online: true})

	require.EqualError(t, err, "an online check needs a source of the published values")
}

func TestRunRefusesAMissingOrMalformedPinsFile(t *testing.T) {
	root := t.TempDir()

	_, err := Run(context.Background(), Config{Root: root})
	require.ErrorContains(t, err, "reading the pins file: ")

	require.NoError(t, os.WriteFile(filepath.Join(root, pins.FileName), []byte("PINS=jdk\nJDK_VERSION = 1\n"), 0o644))
	_, err = Run(context.Background(), Config{Root: root})
	require.ErrorIs(t, err, pins.ErrMalformedLine)
}
