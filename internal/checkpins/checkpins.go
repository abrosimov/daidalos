// Package checkpins holds the values of pins.env that a publisher states — an
// artefact's sha256, a release's commit, the base image's platform manifests —
// to what the publisher states, and rewrites them to it on request.
package checkpins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/abrosimov/daidalos/internal/pins"
)

type Source interface {
	// ReleaseAssetDigest is the sha256, as lowercase hex, that GitHub states
	// for an asset of the release tagged tag in repository (`owner/name`).
	ReleaseAssetDigest(ctx context.Context, repository, tag, asset string) (string, error)
	// TagCommit is the full commit ref names in repository.
	TagCommit(ctx context.Context, repository, ref string) (string, error)
	// ChecksumFile is the sha256 the publisher's `<asset>.sha256.txt` beside
	// the asset states.
	ChecksumFile(ctx context.Context, assetURL string) (string, error)
	// ImageManifests are the platform manifests of the image index the
	// registry serves for name by indexDigest.
	ImageManifests(ctx context.Context, name, indexDigest string) (map[pins.Platform]string, error)
}

type publisher int

const (
	gitHubRelease publisher = iota + 1
	checksumFile
)

// publishers are the pins Renovate moves. A rolling build is absent: its
// upstream replaces the bytes under the same name, so the publisher's current
// digest is not the pinned one.
var publishers = map[string]publisher{
	"apalache":          gitHubRelease,
	"community-modules": gitHubRelease,
	"jdk":               checksumFile,
}

var ErrDigestsNotWritten = errors.New(pins.FileName + " was left unchanged")

type Config struct {
	Root   string
	Online bool
	Write  bool
	Source Source
	// Today is the date, YYYY-MM-DD, a rewritten pin records as pinned on.
	Today string
}

type Result struct {
	Pins int
	// Held is the number of values compared with their publisher.
	Held int
	// ByHand names the pins no publisher is read for.
	ByHand []string
	// Findings are the values that differ from what their publisher states;
	// after a write, none.
	Findings  []string
	Rewritten []string
}

type published struct {
	key string
	// pin is empty for a value of the base image.
	pin     string
	current string
	stated  string
	source  string
}

// oneApalacheCopy refuses a Quint pin whose Apalache component is the
// version the image's own Apalache pin carries. D-078 keeps one copy and a
// link then, which the build does not do yet, so it would carry the same
// release twice.
//
// ariadne-kadmou[refuse-a-second-copy-of-the-same-apalache|implements|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]
func oneApalacheCopy(set *pins.Set) error {
	quint, errQuint := pins.Find(set, "quint")
	apalache, errApalache := pins.Find(set, "apalache")
	if errQuint != nil || errApalache != nil {
		return nil
	}
	for _, c := range quint.Components {
		if c.Name == "apalache" && c.Version == apalache.Version {
			return fmt.Errorf("the quint pin's apalache component is %s, the version of the apalache pin: D-078 keeps one copy and a link then, which the build does not do yet; link the copies in supply, or keep the versions apart", c.Version)
		}
	}
	return nil
}

func Run(ctx context.Context, cfg Config) (*Result, error) {
	path := filepath.Join(cfg.Root, pins.FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the pins file: %w", err)
	}
	set, err := pins.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("pins file %s: %w", path, err)
	}
	if err := oneApalacheCopy(set); err != nil {
		return nil, fmt.Errorf("pins file %s: %w", path, err)
	}
	result := &Result{Pins: len(set.Pins)}
	for _, pin := range set.Pins {
		if _, ok := publishers[pin.Name]; !ok {
			result.ByHand = append(result.ByHand, pin.Name)
		}
	}
	if !cfg.Online {
		return result, nil
	}
	if cfg.Source == nil {
		return nil, errors.New("an online check needs a source of the published values")
	}
	values, err := statedValues(ctx, cfg.Source, set)
	if err != nil {
		return nil, err
	}
	result.Held = len(values)
	for _, v := range values {
		if v.current != v.stated {
			result.Findings = append(result.Findings, fmt.Sprintf("%s is %q; %s states %q", v.key, v.current, v.source, v.stated))
		}
	}
	if !cfg.Write || len(result.Findings) == 0 {
		return result, nil
	}
	rewritten, err := write(path, data, values, cfg.Today)
	if err != nil {
		return nil, err
	}
	result.Rewritten = rewritten
	result.Findings = nil
	return result, nil
}

func write(path string, data []byte, values []published, today string) ([]string, error) {
	update := map[string]string{}
	for _, v := range values {
		if v.current == v.stated {
			continue
		}
		update[v.key] = v.stated
		if v.pin == "" {
			update[pins.BaseImagePinnedOnKey] = today
		} else {
			update[pins.BuildPinnedOnKey(v.pin)] = today
		}
	}
	out, changed, err := pins.Rewrite(data, update)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDigestsNotWritten, err)
	}
	if err := replaceFile(path, out); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDigestsNotWritten, err)
	}
	return changed, nil
}

// replaceFile renames a complete copy over path, so that an interrupted
// write leaves the pins file as it was.
func replaceFile(path string, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	_, err = tmp.Write(data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), info.Mode().Perm())
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

// statedValues asks every publisher, and fails naming every value it could
// not obtain, so that a write never mixes stated and stale values.
func statedValues(ctx context.Context, src Source, set *pins.Set) ([]published, error) {
	var values []published
	var failures []error
	fail := func(key string, err error) {
		failures = append(failures, fmt.Errorf("%s: %w", key, err))
	}
	for _, pin := range set.Pins {
		switch publishers[pin.Name] {
		case gitHubRelease:
			for _, a := range pin.Artefacts {
				key := pins.SHA256Key(pin.Name, a.Platform)
				repository, tag, asset, err := releaseAsset(a.URL)
				if err != nil {
					fail(key, err)
					continue
				}
				digest, err := src.ReleaseAssetDigest(ctx, repository, tag, asset)
				if err != nil {
					fail(key, err)
					continue
				}
				values = append(values, published{key, pin.Name, a.SHA256, digest, "the release " + repository + " " + tag})
			}
			key := pins.BuildCommitKey(pin.Name)
			repository, err := gitHubRepository(pin.Build.Repository)
			if err != nil {
				fail(key, err)
				continue
			}
			commit, err := src.TagCommit(ctx, repository, pin.Build.BuildID)
			if err != nil {
				fail(key, err)
				continue
			}
			values = append(values, published{key, pin.Name, pin.Build.Commit, commit, repository + " at " + pin.Build.BuildID})
		case checksumFile:
			for _, a := range pin.Artefacts {
				key := pins.SHA256Key(pin.Name, a.Platform)
				digest, err := src.ChecksumFile(ctx, a.URL)
				if err != nil {
					fail(key, err)
					continue
				}
				values = append(values, published{key, pin.Name, a.SHA256, digest, a.URL + checksumSuffix})
			}
		}
	}
	if set.BaseImage != nil {
		base, err := baseImageValues(ctx, src, set.BaseImage)
		values = append(values, base...)
		if err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) > 0 {
		return nil, fmt.Errorf("%d published value(s) could not be obtained:\n%w", len(failures), errors.Join(failures...))
	}
	return values, nil
}

func baseImageValues(ctx context.Context, src Source, base *pins.BaseImage) ([]published, error) {
	manifests, err := src.ImageManifests(ctx, base.Name, base.IndexDigest)
	if err != nil {
		return nil, fmt.Errorf("the base image %s: %w", base.Name, err)
	}
	var values []published
	for _, m := range base.Manifests {
		key := pins.BaseImageDigestKey(m.Platform)
		stated, ok := manifests[m.Platform]
		if !ok {
			return nil, fmt.Errorf("%s: the index %s names no manifest for %s", key, base.IndexDigest, pins.PlatformName(m.Platform))
		}
		values = append(values, published{key, "", m.Digest, stated, "the index " + base.IndexDigest})
	}
	return values, nil
}
