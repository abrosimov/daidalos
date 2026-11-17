package pins

import (
	"fmt"
	"net/url"
	"os"
	"regexp"

	"google.golang.org/protobuf/encoding/prototext"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

var (
	pinNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	sha256Pattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

var platformNames = map[pinsv0.Platform]string{
	pinsv0.Platform_PLATFORM_LINUX_AMD64: "linux/amd64",
	pinsv0.Platform_PLATFORM_LINUX_ARM64: "linux/arm64",
}

func Load(path string) (*pinsv0.PinSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the pins file: %w", err)
	}
	var set pinsv0.PinSet
	if err := prototext.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("pins file %s does not conform to daidalos.pins.v0.PinSet: %w", path, err)
	}
	if err := Validate(&set); err != nil {
		return nil, fmt.Errorf("pins file %s: %w", path, err)
	}
	return &set, nil
}

func Validate(set *pinsv0.PinSet) error {
	seen := map[string]bool{}
	for i, pin := range set.GetPin() {
		name := pin.GetName()
		if !pinNamePattern.MatchString(name) {
			return fmt.Errorf("pin %d: name %q is not lowercase and hyphenated", i, name)
		}
		if seen[name] {
			return fmt.Errorf("pin %q appears twice", name)
		}
		seen[name] = true
		if err := validateArtefacts(pin); err != nil {
			return fmt.Errorf("pin %q: %w", name, err)
		}
	}
	return nil
}

func validateArtefacts(pin *pinsv0.Pin) error {
	platforms := map[pinsv0.Platform]bool{}
	for _, a := range pin.GetArtefact() {
		platform := a.GetPlatform()
		if _, known := platformNames[platform]; !known {
			return fmt.Errorf("artefact with platform %v", platform)
		}
		if platforms[platform] {
			return fmt.Errorf("two artefacts for %s", platformNames[platform])
		}
		platforms[platform] = true
		if !sha256Pattern.MatchString(a.GetSha256()) {
			return fmt.Errorf("artefact for %s: sha256 %q is not 64 lowercase hex digits", platformNames[platform], a.GetSha256())
		}
		if !isHTTPS(a.GetUrl()) {
			return fmt.Errorf("artefact for %s: url %q is not an https URL", platformNames[platform], a.GetUrl())
		}
		if a.GetMirrorUrl() != "" && !isHTTPS(a.GetMirrorUrl()) {
			return fmt.Errorf("artefact for %s: mirror_url %q is not an https URL", platformNames[platform], a.GetMirrorUrl())
		}
	}
	return nil
}

func isHTTPS(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

func ParsePlatform(name string) (pinsv0.Platform, error) {
	for platform, n := range platformNames {
		if n == name {
			return platform, nil
		}
	}
	return pinsv0.Platform_PLATFORM_UNSPECIFIED, fmt.Errorf("platform %q is not one the pins file names", name)
}

func PlatformName(platform pinsv0.Platform) string {
	if name, ok := platformNames[platform]; ok {
		return name
	}
	return platform.String()
}

func ArtefactFor(pin *pinsv0.Pin, platform pinsv0.Platform) (*pinsv0.Artefact, error) {
	for _, a := range pin.GetArtefact() {
		if a.GetPlatform() == platform {
			return a, nil
		}
	}
	return nil, fmt.Errorf("pin %q has no artefact for %s", pin.GetName(), PlatformName(platform))
}

func Find(set *pinsv0.PinSet, name string) (*pinsv0.Pin, error) {
	for _, pin := range set.GetPin() {
		if pin.GetName() == name {
			return pin, nil
		}
	}
	return nil, fmt.Errorf("the pins file has no pin %q", name)
}
