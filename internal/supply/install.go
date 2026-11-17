package supply

// ariadne-kadmou[artefact-verification|implements|kadmos://oikos/requirements/2026/10/REQ-00025-every-artefact-is-verified-by-sha256.md]

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

// HomeLink is the link, inside a pin's directory, to the one top-level
// directory its archive unpacks to, so that paths to it carry no version.
const HomeLink = "home"

type ArtefactRejectedError struct {
	Pin      string
	Version  string
	Platform string
	URL      string
	Want     string
	Got      string
}

func (e *ArtefactRejectedError) Error() string {
	return fmt.Sprintf("ArtefactRejected %s %s %s: %s has sha256 %s, the pin says %s; refusing it",
		e.Pin, e.Version, e.Platform, e.URL, e.Got, e.Want)
}

type Installer struct {
	Client *http.Client
	// Dest receives one directory per pin, named after the pin.
	Dest string
	Log  io.Writer
}

type selected struct {
	pin      *pinsv0.Pin
	artefact *pinsv0.Artefact
	fileName string
}

// Install downloads every artefact of the pin set for the platform, verifies
// each against its sha256 and places it under Dest; it stops at the first
// artefact that does not match.
func (in Installer) Install(ctx context.Context, set *pinsv0.PinSet, platform pinsv0.Platform) error {
	var all []selected
	for _, pin := range set.GetPin() {
		a, err := pins.ArtefactFor(pin, platform)
		if err != nil {
			return err
		}
		name, err := fileName(a.GetUrl())
		if err != nil {
			return fmt.Errorf("pin %q: %w", pin.GetName(), err)
		}
		all = append(all, selected{pin: pin, artefact: a, fileName: name})
	}
	if err := os.MkdirAll(in.Dest, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", in.Dest, err)
	}
	for _, s := range all {
		if err := in.installOne(ctx, s, platform); err != nil {
			return err
		}
	}
	return nil
}

func fileName(rawURL string) (string, error) {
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

func (in Installer) installOne(ctx context.Context, s selected, platform pinsv0.Platform) error {
	pin, a := s.pin, s.artefact
	dir := filepath.Join(in.Dest, pin.GetName())
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("pin %q: creating %s: %w", pin.GetName(), dir, err)
	}
	part, err := os.CreateTemp(in.Dest, "."+pin.GetName()+"-*.part")
	if err != nil {
		return fmt.Errorf("pin %q: creating the download file: %w", pin.GetName(), err)
	}
	defer func() { _ = os.Remove(part.Name()) }()

	got, err := in.download(ctx, a.GetUrl(), part)
	if closeErr := part.Close(); err == nil && closeErr != nil {
		err = fmt.Errorf("closing %s: %w", part.Name(), closeErr)
	}
	if err != nil {
		return fmt.Errorf("pin %q: %w", pin.GetName(), err)
	}
	if got != a.GetSha256() {
		return &ArtefactRejectedError{
			Pin:      pin.GetName(),
			Version:  pin.GetVersion(),
			Platform: pins.PlatformName(platform),
			URL:      a.GetUrl(),
			Want:     a.GetSha256(),
			Got:      got,
		}
	}
	if _, err := fmt.Fprintf(in.Log, "ArtefactVerified %s %s %s sha256 %s build %s commit %s from %s\n",
		pin.GetName(), pin.GetVersion(), pins.PlatformName(platform), got,
		pin.GetBuild().GetBuildId(), pin.GetBuild().GetCommit(), a.GetUrl()); err != nil {
		return fmt.Errorf("pin %q: writing the build log: %w", pin.GetName(), err)
	}

	if isTarGz(s.fileName) {
		if err := unpack(part.Name(), dir); err != nil {
			return fmt.Errorf("pin %q: unpacking %s: %w", pin.GetName(), s.fileName, err)
		}
		return linkHome(dir)
	}
	if err := os.Chmod(part.Name(), 0o644); err != nil {
		return fmt.Errorf("pin %q: %w", pin.GetName(), err)
	}
	if err := os.Rename(part.Name(), filepath.Join(dir, s.fileName)); err != nil {
		return fmt.Errorf("pin %q: placing %s: %w", pin.GetName(), s.fileName, err)
	}
	return nil
}

func (in Installer) download(ctx context.Context, rawURL string, w io.Writer) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("building the request for %s: %w", rawURL, err)
	}
	req.Header.Set("User-Agent", "daidalos-supply")
	resp, err := in.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("downloading %s: %w", rawURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading %s: %s", rawURL, resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(w, h), resp.Body); err != nil {
		return "", fmt.Errorf("downloading %s: %w", rawURL, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func isTarGz(name string) bool {
	return strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz")
}

func linkHome(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dir, err)
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		return fmt.Errorf("%s: the archive unpacks to %d top-level entries; the image layout needs exactly one directory", dir, len(entries))
	}
	if entries[0].Name() == HomeLink {
		return fmt.Errorf("%s: the archive's top-level directory is named %q, the name of the link to it", dir, HomeLink)
	}
	if err := os.Symlink(entries[0].Name(), filepath.Join(dir, HomeLink)); err != nil {
		return fmt.Errorf("linking %s: %w", HomeLink, err)
	}
	return nil
}
