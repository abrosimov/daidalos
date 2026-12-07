package layout

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	Root = "/opt/daidalos"
	// HomeLink is the link, inside a pin's directory, to the one top-level
	// directory its archive unpacks to, so that paths to it carry no version.
	HomeLink = "home"

	PinsFile             = pins.FileName
	RegistryFile         = "registry.txtpb"
	ApalacheEmptyConfig  = "apalache-empty-config.json"
	libraryPathDirectory = "library-path"
	// TemplateDir holds the template model directory the template command copies.
	TemplateDir = "template"
	// LicencesDir holds this repository's licence and notice under OwnLicences
	// and every pin's licence texts under the pin's name (REQ-00028).
	LicencesDir = "licenses"
	OwnLicences = "daidalos"
)

// LibraryPathTools are the tools whose module lookup takes a library path;
// Apalache's and tlapm's lookups are fixed (D-034).
var LibraryPathTools = []registryv0.Tool{registryv0.Tool_TOOL_SANY, registryv0.Tool_TOOL_TLC}

func PinDir(root, pin string) string {
	return filepath.Join(root, pin)
}

// LibraryPathDir holds a copy of exactly the registry modules the tool
// resolves outside its own jar.
func LibraryPathDir(root string, tool registryv0.Tool) string {
	name := strings.ToLower(strings.TrimPrefix(tool.String(), "TOOL_"))
	return filepath.Join(root, libraryPathDirectory, name)
}

func LibraryPathRoot(root string) string {
	return filepath.Join(root, libraryPathDirectory)
}

// ArtefactFileName is the name an artefact is downloaded and, for a jar,
// installed under: the last element of its URL's path.
func ArtefactFileName(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parsing url %q: %w", rawURL, err)
	}
	name := path.Base(u.Path)
	if name == "." || name == "/" || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("url %q names no file", rawURL)
	}
	return name, nil
}

// InstalledFileMode is the mode a downloaded file that is not an archive is
// installed with: a jar is read, any other file, such as Quint's standalone
// binary, is run.
func InstalledFileMode(fileName string) os.FileMode {
	if strings.HasSuffix(fileName, ".jar") {
		return 0o644
	}
	return 0o755
}

func IsArchive(fileName string) bool {
	return strings.HasSuffix(fileName, ".tar.gz") || strings.HasSuffix(fileName, ".tgz")
}

// Location is a directory, or a directory inside a jar when Jar is set.
type Location struct {
	Jar string
	Dir string
}

// ResolveLocation resolves a registry location, `<dir>` or `<jar>!/<dir>`,
// relative to the pin's directory under root.
func ResolveLocation(root, pin, location string) (Location, error) {
	jar, inner, inJar := strings.Cut(location, "!/")
	base := jar
	if !inJar {
		base = location
	}
	clean := path.Clean(base)
	if base == "" || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return Location{}, fmt.Errorf("location %q of pin %q lies outside the pin's directory", location, pin)
	}
	resolved := filepath.Join(PinDir(root, pin), filepath.FromSlash(clean))
	if !inJar {
		return Location{Dir: resolved}, nil
	}
	return Location{Jar: resolved, Dir: strings.Trim(path.Clean("/"+inner), "/")}, nil
}
