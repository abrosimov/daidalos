// Package pins reads pins.env, the file that names every external artefact of
// the image, and answers what the build, the entrypoint and the reports need
// from it.
package pins

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	pinNamePattern       = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	componentNamePattern = regexp.MustCompile(`^[a-z0-9]+([_-][a-z0-9]+)*$`)
	sha256Pattern        = regexp.MustCompile(`^[0-9a-f]{64}$`)
	imageDigestPattern   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

// Platform is numbered as daidalos.tools.v0.Platform, so that a conversion
// between the two keeps the platform. This package reads no generated code:
// cmd/checkpins runs where none has been generated.
type Platform int32

const (
	PlatformUnspecified Platform = 0
	LinuxAMD64          Platform = 1
	LinuxARM64          Platform = 2
)

type platformName struct {
	platform Platform
	name     string
	// key is the platform as the suffix of a pins.env key.
	key string
}

var platformNames = []platformName{
	{LinuxAMD64, "linux/amd64", "linux_amd64"},
	{LinuxARM64, "linux/arm64", "linux_arm64"},
}

type Set struct {
	// Pins are in the order the file's PINS names them.
	Pins []*Pin
	// BaseImage is nil when the file names no base image.
	BaseImage *BaseImage
}

type Pin struct {
	Name    string
	Version string
	Build   BuildIdentity
	// Artefacts holds at most one artefact per platform.
	Artefacts    []Artefact
	Banner       string
	Components   []Component
	Licence      string
	LicenceTexts []LicenceText
}

type BuildIdentity struct {
	Repository string
	BuildID    string
	Commit     string
	MovingTag  string
	PinnedOn   string
}

type Artefact struct {
	Platform  Platform
	URL       string
	MirrorURL string
	SHA256    string
	Origin    Origin
}

type Origin string

const (
	OriginRelease         Origin = "release"
	OriginBuiltFromSource Origin = "built-from-source"
)

type Component struct {
	Name    string
	Version string
	// Path is the component's place in the pin's directory: the file inside
	// the pin's artefact, or, for a component with artefacts of its own, the
	// directory its download is placed or unpacked into.
	Path string
	// SHA256 is the digest of the file at Path inside the pin's artefact
	// when every platform's artefact carries the same file.
	SHA256 string
	// PlatformSHA256 holds that digest per platform instead, at most one
	// each, for a file each platform's artefact carries in its own build.
	PlatformSHA256 []PlatformDigest
	Commit         string
	// Artefacts are the component's own downloads, at most one per platform,
	// for a part the pin carries beside its artefact rather than inside it
	// (D-078); empty for a part bundled inside the artefact.
	Artefacts    []Artefact
	Licence      string
	LicenceTexts []LicenceText
}

type PlatformDigest struct {
	Platform Platform
	SHA256   string
}

// LicenceText sets exactly one of its fields.
type LicenceText struct {
	// Path is relative to the pin's directory; `<jar>!/<member>` names a
	// member of a jar.
	Path string
	// RepositoryFile is relative to toolchain/licences/ of this repository.
	RepositoryFile string
}

type BaseImage struct {
	// Name is the name Docker resolves, with its tag: `ubuntu:24.04`.
	Name        string
	IndexDigest string
	Manifests   []ImageManifest
	PinnedOn    string
}

type ImageManifest struct {
	Platform Platform
	Digest   string
}

func Load(path string) (*Set, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the pins file: %w", err)
	}
	set, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("pins file %s: %w", path, err)
	}
	return set, nil
}

func Validate(set *Set) error {
	seen := map[string]bool{}
	for i, pin := range set.Pins {
		name := pin.Name
		if !pinNamePattern.MatchString(name) {
			return fmt.Errorf("pin %d: name %q is not lowercase and hyphenated", i, name)
		}
		if seen[name] {
			return fmt.Errorf("pin %q appears twice", name)
		}
		seen[name] = true
		if err := validateArtefacts(pin.Artefacts); err != nil {
			return fmt.Errorf("pin %q: %w", name, err)
		}
		if err := validateLicenceTexts(pin.LicenceTexts); err != nil {
			return fmt.Errorf("pin %q: %w", name, err)
		}
		for _, c := range pin.Components {
			if err := validateLicenceTexts(c.LicenceTexts); err != nil {
				return fmt.Errorf("pin %q component %q: %w", name, c.Name, err)
			}
			if err := validateArtefacts(c.Artefacts); err != nil {
				return fmt.Errorf("pin %q component %q: %w", name, c.Name, err)
			}
			if len(c.Artefacts) > 0 && !isLocalPath(c.Path) {
				return fmt.Errorf("pin %q component %q: path %q is not a relative path inside the pin's directory, where its artefact is placed", name, c.Name, c.Path)
			}
			if c.SHA256 != "" && !sha256Pattern.MatchString(c.SHA256) {
				return fmt.Errorf("pin %q component %q: sha256 %q is not 64 lowercase hex digits", name, c.Name, c.SHA256)
			}
			if err := validatePlatformSHA256(pin, c); err != nil {
				return fmt.Errorf("pin %q component %q: %w", name, c.Name, err)
			}
		}
	}
	if set.BaseImage != nil {
		if err := validateBaseImage(set.BaseImage); err != nil {
			return fmt.Errorf("base_image: %w", err)
		}
	}
	return nil
}

// A platform with an artefact and no digest of its own would go unchecked.
//
// ariadne-kadmou[component-digest-per-platform|implements|kadmos://oikos/decisions/2026/12/D-086-tlaps-for-linux-arm64-is-taken-from-upstreams-own-build-and-both-linux-archives-are-pinned-from-one-run.md]
func validatePlatformSHA256(pin *Pin, c Component) error {
	if len(c.PlatformSHA256) == 0 {
		return nil
	}
	if c.SHA256 != "" {
		return errors.New("names both one sha256 for every platform and a sha256 per platform")
	}
	if len(c.Artefacts) > 0 {
		return errors.New("names a sha256 per platform of a file inside the pin's artefact, but is carried beside it, verified by its own artefacts")
	}
	seen := map[Platform]bool{}
	for _, d := range c.PlatformSHA256 {
		if !knownPlatform(d.Platform) {
			return fmt.Errorf("sha256 with platform %v", d.Platform)
		}
		platform := PlatformName(d.Platform)
		if seen[d.Platform] {
			return fmt.Errorf("two sha256 for %s", platform)
		}
		seen[d.Platform] = true
		if !sha256Pattern.MatchString(d.SHA256) {
			return fmt.Errorf("sha256 for %s %q is not 64 lowercase hex digits", platform, d.SHA256)
		}
		if _, ok := artefactOf(pin.Artefacts, d.Platform); !ok {
			return fmt.Errorf("sha256 for %s, where the pin has no artefact", platform)
		}
	}
	for _, a := range pin.Artefacts {
		if !seen[a.Platform] {
			return fmt.Errorf("no sha256 for %s, where the pin has an artefact; %s names it", PlatformName(a.Platform), ComponentFileSHA256Key(pin.Name, c.Name, a.Platform))
		}
	}
	return nil
}

func validateLicenceTexts(texts []LicenceText) error {
	for _, lt := range texts {
		switch {
		case lt.Path != "" && lt.RepositoryFile != "":
			return fmt.Errorf("licence_text names both the path %q and the repository_file %q", lt.Path, lt.RepositoryFile)
		case lt.Path != "":
			jar, member, inJar := strings.Cut(lt.Path, "!/")
			if !isLocalPath(jar) || inJar && !isLocalPath(member) {
				return fmt.Errorf("licence_text path %q is not a relative path inside the pin's directory", lt.Path)
			}
		case lt.RepositoryFile != "":
			if !isLocalPath(lt.RepositoryFile) {
				return fmt.Errorf("licence_text repository_file %q is not a relative path inside toolchain/licences", lt.RepositoryFile)
			}
		default:
			return errors.New("licence_text names neither a path nor a repository_file")
		}
	}
	return nil
}

func isLocalPath(p string) bool {
	return p != "" && !strings.Contains(p, `\`) && filepath.IsLocal(filepath.FromSlash(p))
}

func validateBaseImage(base *BaseImage) error {
	if base.Name == "" {
		return errors.New("name is empty")
	}
	if d := base.IndexDigest; d != "" && !imageDigestPattern.MatchString(d) {
		return fmt.Errorf("index_digest %q is not sha256:<64 lowercase hex digits>", d)
	}
	seen := map[Platform]bool{}
	for _, m := range base.Manifests {
		if !knownPlatform(m.Platform) {
			return fmt.Errorf("manifest with platform %v", m.Platform)
		}
		if seen[m.Platform] {
			return fmt.Errorf("two manifests for %s", PlatformName(m.Platform))
		}
		seen[m.Platform] = true
		if !imageDigestPattern.MatchString(m.Digest) {
			return fmt.Errorf("manifest for %s: digest %q is not sha256:<64 lowercase hex digits>", PlatformName(m.Platform), m.Digest)
		}
	}
	return nil
}

func validateArtefacts(artefacts []Artefact) error {
	seen := map[Platform]bool{}
	for _, a := range artefacts {
		if !knownPlatform(a.Platform) {
			return fmt.Errorf("artefact with platform %v", a.Platform)
		}
		platform := PlatformName(a.Platform)
		if seen[a.Platform] {
			return fmt.Errorf("two artefacts for %s", platform)
		}
		seen[a.Platform] = true
		if !sha256Pattern.MatchString(a.SHA256) {
			return fmt.Errorf("artefact for %s: sha256 %q is not 64 lowercase hex digits", platform, a.SHA256)
		}
		if !isHTTPS(a.URL) {
			return fmt.Errorf("artefact for %s: url %q is not an https URL", platform, a.URL)
		}
		if a.MirrorURL != "" && !isHTTPS(a.MirrorURL) {
			return fmt.Errorf("artefact for %s: mirror_url %q is not an https URL", platform, a.MirrorURL)
		}
		if a.Origin != OriginRelease && a.Origin != OriginBuiltFromSource {
			return fmt.Errorf("artefact for %s: origin %q is neither %s nor %s", platform, a.Origin, OriginRelease, OriginBuiltFromSource)
		}
	}
	return nil
}

func isHTTPS(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

func knownPlatform(platform Platform) bool {
	for _, p := range platformNames {
		if p.platform == platform {
			return true
		}
	}
	return false
}

func ParsePlatform(name string) (Platform, error) {
	for _, p := range platformNames {
		if p.name == name {
			return p.platform, nil
		}
	}
	return PlatformUnspecified, fmt.Errorf("platform %q is not one the pins file names", name)
}

func PlatformName(platform Platform) string {
	for _, p := range platformNames {
		if p.platform == platform {
			return p.name
		}
	}
	return fmt.Sprintf("platform %d", platform)
}

func ArtefactFor(pin *Pin, platform Platform) (Artefact, error) {
	if a, ok := artefactOf(pin.Artefacts, platform); ok {
		return a, nil
	}
	return Artefact{}, fmt.Errorf("pin %q has no artefact for %s", pin.Name, PlatformName(platform))
}

// ComponentArtefactFor is the component's own download for the platform.
func ComponentArtefactFor(pin *Pin, c Component, platform Platform) (Artefact, error) {
	if a, ok := artefactOf(c.Artefacts, platform); ok {
		return a, nil
	}
	return Artefact{}, fmt.Errorf("pin %q component %q has no artefact for %s", pin.Name, c.Name, PlatformName(platform))
}

// ComponentFileSHA256For is the sha256 of the component's file inside the
// pin's artefact on the platform; empty when the pins file records none.
func ComponentFileSHA256For(pin *Pin, c Component, platform Platform) (string, error) {
	if len(c.PlatformSHA256) == 0 {
		return c.SHA256, nil
	}
	for _, d := range c.PlatformSHA256 {
		if d.Platform == platform {
			return d.SHA256, nil
		}
	}
	return "", fmt.Errorf("pin %q component %q has no sha256 for %s", pin.Name, c.Name, PlatformName(platform))
}

func artefactOf(artefacts []Artefact, platform Platform) (Artefact, bool) {
	for _, a := range artefacts {
		if a.Platform == platform {
			return a, true
		}
	}
	return Artefact{}, false
}

// BaseImageFor is the reference Docker pulls the base image by on the
// platform: the name with the digest of that platform's manifest.
func BaseImageFor(set *Set, platform Platform) (string, error) {
	base := set.BaseImage
	if base == nil {
		return "", errors.New("the pins file names no base image")
	}
	for _, m := range base.Manifests {
		if m.Platform == platform {
			return base.Name + "@" + m.Digest, nil
		}
	}
	return "", fmt.Errorf("the base image %s has no manifest for %s", base.Name, PlatformName(platform))
}

func Find(set *Set, name string) (*Pin, error) {
	for _, pin := range set.Pins {
		if pin.Name == name {
			return pin, nil
		}
	}
	return nil, fmt.Errorf("the pins file has no pin %q", name)
}
