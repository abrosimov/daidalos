package supply

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/abrosimov/daidalos/internal/layout"
	"github.com/abrosimov/daidalos/internal/pins"
)

const MirrorManifest = "manifest.tsv"

// MirrorPreparer gathers the verified bytes of every pinned artefact into one
// directory, ready to be attached to the releases the mirror URLs name.
type MirrorPreparer struct {
	Client *http.Client
	Dest   string
	// From, when set, is a directory that already holds the artefacts under
	// their file names; they are read from it instead of from upstream.
	From string
	Log  io.Writer
}

type MirrorRelease struct {
	// Repository is the GitHub repository as owner/name.
	Repository string
	Tag        string
	Files      []string
}

// mirrorRow is one pin's or component's artefact for one platform; label is
// the pin's name, or <pin>/<component> for a component's own artefact.
type mirrorRow struct {
	label    string
	version  string
	platform string
}

type mirrorFile struct {
	name     string
	sha256   string
	upstream string
	release  MirrorRelease
	rows     []mirrorRow
}

func (p MirrorPreparer) Prepare(ctx context.Context, set *pins.Set) ([]MirrorRelease, error) {
	files, err := mirrorFiles(set)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(p.Dest, 0o755); err != nil {
		return nil, fmt.Errorf("creating %s: %w", p.Dest, err)
	}
	for _, f := range files {
		if err := p.obtain(ctx, f); err != nil {
			return nil, err
		}
	}
	if err := writeMirrorManifest(filepath.Join(p.Dest, MirrorManifest), files); err != nil {
		return nil, err
	}
	return releasesOf(files), nil
}

func mirrorFiles(set *pins.Set) ([]*mirrorFile, error) {
	var files []*mirrorFile
	byName := map[string]*mirrorFile{}
	type owned struct {
		label, version string
		artefacts      []pins.Artefact
	}
	var all []owned
	for _, pin := range set.Pins {
		all = append(all, owned{pin.Name, pin.Version, pin.Artefacts})
		for _, c := range pin.Components {
			if len(c.Artefacts) > 0 {
				all = append(all, owned{pin.Name + "/" + c.Name, c.Version, c.Artefacts})
			}
		}
	}
	for _, o := range all {
		for _, a := range o.artefacts {
			platform := pins.PlatformName(a.Platform)
			where := fmt.Sprintf("pin %q %s", o.label, platform)
			name, err := layout.ArtefactFileName(a.URL)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", where, err)
			}
			if a.MirrorURL == "" {
				return nil, fmt.Errorf("%s: mirror_url is empty, so the pins name no release to mirror %s to", where, name)
			}
			release, mirrorName, err := parseReleaseAsset(a.MirrorURL)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", where, err)
			}
			if mirrorName != name {
				return nil, fmt.Errorf("%s: mirror_url names the file %s; the mirror keeps the upstream file name %s", where, mirrorName, name)
			}
			f := byName[name]
			if f == nil {
				f = &mirrorFile{name: name, sha256: a.SHA256, upstream: a.URL, release: release}
				byName[name] = f
				files = append(files, f)
			} else if f.sha256 != a.SHA256 || f.release.Repository != release.Repository || f.release.Tag != release.Tag {
				first := f.rows[0]
				return nil, fmt.Errorf("%s and pin %q %s both name the mirror file %s, with different bytes or releases",
					where, first.label, first.platform, name)
			}
			f.rows = append(f.rows, mirrorRow{label: o.label, version: o.version, platform: platform})
		}
	}
	return files, nil
}

var releaseAssetPath = regexp.MustCompile(`^/([^/]+)/([^/]+)/releases/download/([^/]+)/([^/]+)$`)

func parseReleaseAsset(rawURL string) (MirrorRelease, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return MirrorRelease{}, "", fmt.Errorf("parsing mirror_url %q: %w", rawURL, err)
	}
	m := releaseAssetPath.FindStringSubmatch(u.Path)
	if u.Scheme != "https" || u.Host != "github.com" || m == nil {
		return MirrorRelease{}, "", fmt.Errorf("mirror_url %q is not https://github.com/<owner>/<repository>/releases/download/<tag>/<file>", rawURL)
	}
	return MirrorRelease{Repository: m[1] + "/" + m[2], Tag: m[3]}, m[4], nil
}

func (p MirrorPreparer) obtain(ctx context.Context, f *mirrorFile) error {
	first := f.rows[0]
	from := f.upstream
	fill := func(w io.Writer) error { return download(ctx, p.Client, f.upstream, w) }
	if p.From != "" {
		from = filepath.Join(p.From, f.name)
		fill = func(w io.Writer) error { return copyFrom(from, w) }
	}
	part, got, err := writeTemp(p.Dest, "."+f.name+"-*.part", fill)
	if err != nil {
		return fmt.Errorf("pin %q: %w", first.label, err)
	}
	if got != f.sha256 {
		_ = os.Remove(part)
		return &ArtefactRejectedError{
			Pin:      first.label,
			Version:  first.version,
			Platform: first.platform,
			URL:      from,
			Want:     f.sha256,
			Got:      got,
		}
	}
	if err := os.Chmod(part, 0o644); err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("pin %q: %w", first.label, err)
	}
	if err := os.Rename(part, filepath.Join(p.Dest, f.name)); err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("pin %q: placing %s: %w", first.label, f.name, err)
	}
	if _, err := fmt.Fprintf(p.Log, "MirrorFileVerified %s sha256 %s pin %s %s from %s\n",
		f.name, got, first.label, first.version, from); err != nil {
		return fmt.Errorf("writing the log: %w", err)
	}
	return nil
}

func copyFrom(path string, w io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(w, f); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	return nil
}

func writeMirrorManifest(path string, files []*mirrorFile) error {
	var b strings.Builder
	b.WriteString("file\tsha256\tpin\tversion\tplatform\n")
	for _, f := range files {
		for _, r := range f.rows {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", f.name, f.sha256, r.label, r.version, r.platform)
		}
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("writing the mirror manifest: %w", err)
	}
	return nil
}

func releasesOf(files []*mirrorFile) []MirrorRelease {
	var releases []MirrorRelease
	index := map[[2]string]int{}
	for _, f := range files {
		key := [2]string{f.release.Repository, f.release.Tag}
		i, ok := index[key]
		if !ok {
			i = len(releases)
			index[key] = i
			releases = append(releases, MirrorRelease{Repository: f.release.Repository, Tag: f.release.Tag})
		}
		releases[i].Files = append(releases[i].Files, f.name)
	}
	return releases
}

// --clobber is safe for every file: Prepare verified each against its pinned
// sha256, so a replaced asset of the same name gets exactly the pinned bytes.
func (r MirrorRelease) UploadCommand(dir string) string {
	args := []string{"gh", "release", "upload", r.Tag, "--repo", r.Repository, "--clobber"}
	for _, f := range r.Files {
		args = append(args, filepath.Join(dir, f))
	}
	for i, a := range args {
		args[i] = shellQuote(a)
	}
	return strings.Join(args, " ")
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./:=@%+-]+$`)

func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
