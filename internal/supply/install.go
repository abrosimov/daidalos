package supply

// ariadne-kadmou[artefact-verification|implements|kadmos://oikos/requirements/2026/10/REQ-00025-every-artefact-is-verified-by-sha256.md]

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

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

type ArtefactMissingError struct {
	Pin      string
	Version  string
	Platform string
}

func (e *ArtefactMissingError) Error() string {
	return fmt.Sprintf("ArtefactMissing %s %s %s: the pins file names no artefact of this pin for the platform, so the image cannot be built for it; nothing was downloaded",
		e.Pin, e.Version, e.Platform)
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
// artefact that no source serves as pinned.
func (in Installer) Install(ctx context.Context, set *pinsv0.PinSet, platform pinsv0.Platform) error {
	var all []selected
	var missing []error
	for _, pin := range set.GetPin() {
		a, err := pins.ArtefactFor(pin, platform)
		if err != nil {
			missing = append(missing, &ArtefactMissingError{Pin: pin.GetName(), Version: pin.GetVersion(), Platform: pins.PlatformName(platform)})
			continue
		}
		name, err := layout.ArtefactFileName(a.GetUrl())
		if err != nil {
			return fmt.Errorf("pin %q: %w", pin.GetName(), err)
		}
		all = append(all, selected{pin: pin, artefact: a, fileName: name})
	}
	if len(missing) > 0 {
		return errors.Join(missing...)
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

func (in Installer) installOne(ctx context.Context, s selected, platform pinsv0.Platform) error {
	pin := s.pin
	dir := filepath.Join(in.Dest, pin.GetName())
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("pin %q: creating %s: %w", pin.GetName(), dir, err)
	}
	part, err := in.fetch(ctx, s, platform)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(part) }()

	if layout.IsArchive(s.fileName) {
		if err := unpack(part, dir); err != nil {
			return fmt.Errorf("pin %q: unpacking %s: %w", pin.GetName(), s.fileName, err)
		}
		return linkHome(dir)
	}
	if err := os.Chmod(part, 0o644); err != nil {
		return fmt.Errorf("pin %q: %w", pin.GetName(), err)
	}
	if err := os.Rename(part, filepath.Join(dir, s.fileName)); err != nil {
		return fmt.Errorf("pin %q: placing %s: %w", pin.GetName(), s.fileName, err)
	}
	return nil
}

// fetch returns the path of the verified download and logs which source served it.
func (in Installer) fetch(ctx context.Context, s selected, platform pinsv0.Platform) (string, error) {
	var failures []sourceFailure
	for _, src := range readOrder(s.pin, s.artefact) {
		part, err := in.fetchFrom(ctx, s, src, platform)
		if err == nil {
			if err := in.logVerified(s, platform, src, failures); err != nil {
				_ = os.Remove(part)
				return "", err
			}
			return part, nil
		}
		failures = append(failures, sourceFailure{source: src, err: err})
		if ctx.Err() != nil || !fallsBack(src, err) {
			break
		}
	}
	return "", unavailable(s.pin.GetName(), failures)
}

func (in Installer) fetchFrom(ctx context.Context, s selected, src source, platform pinsv0.Platform) (string, error) {
	part, got, err := writeTemp(in.Dest, "."+s.pin.GetName()+"-*.part", func(w io.Writer) error {
		return download(ctx, in.Client, src.url, w)
	})
	if err != nil {
		return "", err
	}
	if got != s.artefact.GetSha256() {
		_ = os.Remove(part)
		return "", &ArtefactRejectedError{
			Pin:      s.pin.GetName(),
			Version:  s.pin.GetVersion(),
			Platform: pins.PlatformName(platform),
			URL:      src.url,
			Want:     s.artefact.GetSha256(),
			Got:      got,
		}
	}
	return part, nil
}

func (in Installer) logVerified(s selected, platform pinsv0.Platform, src source, failures []sourceFailure) error {
	pin := s.pin
	line := fmt.Sprintf("ArtefactVerified %s %s %s sha256 %s build %s commit %s from %s",
		pin.GetName(), pin.GetVersion(), pins.PlatformName(platform), s.artefact.GetSha256(),
		pin.GetBuild().GetBuildId(), pin.GetBuild().GetCommit(), src)
	for _, f := range failures {
		line += fmt.Sprintf(" after %s failed: %s", f.source.kind, f.reason())
	}
	if _, err := fmt.Fprintln(in.Log, line); err != nil {
		return fmt.Errorf("pin %q: writing the build log: %w", pin.GetName(), err)
	}
	return nil
}

// unavailable keeps the error of a single source as it read before the mirror
// existed, and names both sources when both were read.
func unavailable(pin string, failures []sourceFailure) error {
	if len(failures) == 1 {
		var rejected *ArtefactRejectedError
		if errors.As(failures[0].err, &rejected) {
			return rejected
		}
		return fmt.Errorf("pin %q: %w", pin, failures[0].err)
	}
	first, second := failures[0], failures[1]
	return fmt.Errorf("pin %q: no source serves the pinned bytes: %s: %w; %s: %w",
		pin, first.source.kind, first.err, second.source.kind, second.err)
}

func linkHome(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dir, err)
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		return fmt.Errorf("%s: the archive unpacks to %d top-level entries; the image layout needs exactly one directory", dir, len(entries))
	}
	if entries[0].Name() == layout.HomeLink {
		return fmt.Errorf("%s: the archive's top-level directory is named %q, the name of the link to it", dir, layout.HomeLink)
	}
	if err := os.Symlink(entries[0].Name(), filepath.Join(dir, layout.HomeLink)); err != nil {
		return fmt.Errorf("linking %s: %w", layout.HomeLink, err)
	}
	return nil
}
