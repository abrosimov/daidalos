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
	"strings"

	"github.com/abrosimov/daidalos/internal/layout"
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
	pin      *pins.Pin
	artefact pins.Artefact
	fileName string
	// component is set for a component's own artefact, which is placed in
	// the pin's directory at the component's path.
	component *pins.Component
}

// label names what a selected artefact is in errors and the build log.
func (s selected) label() string {
	if s.component != nil {
		return s.pin.Name + "/" + s.component.Name
	}
	return s.pin.Name
}

func (s selected) version() string {
	if s.component != nil {
		return s.component.Version
	}
	return s.pin.Version
}

// Install downloads every artefact of the pin set for the platform, verifies
// each against its sha256 and places it under Dest; it stops at the first
// artefact that no source serves as pinned.
func (in Installer) Install(ctx context.Context, set *pins.Set, platform pins.Platform) error {
	var all []selected
	var missing []error
	for _, pin := range set.Pins {
		a, err := pins.ArtefactFor(pin, platform)
		if err != nil {
			missing = append(missing, &ArtefactMissingError{Pin: pin.Name, Version: pin.Version, Platform: pins.PlatformName(platform)})
			continue
		}
		name, err := layout.ArtefactFileName(a.URL)
		if err != nil {
			return fmt.Errorf("pin %q: %w", pin.Name, err)
		}
		all = append(all, selected{pin: pin, artefact: a, fileName: name})
		for i := range pin.Components {
			c := &pin.Components[i]
			if len(c.Artefacts) == 0 {
				continue
			}
			ca, err := pins.ComponentArtefactFor(pin, *c, platform)
			if err != nil {
				missing = append(missing, &ArtefactMissingError{Pin: pin.Name + "/" + c.Name, Version: c.Version, Platform: pins.PlatformName(platform)})
				continue
			}
			cname, err := layout.ArtefactFileName(ca.URL)
			if err != nil {
				return fmt.Errorf("pin %q component %q: %w", pin.Name, c.Name, err)
			}
			all = append(all, selected{pin: pin, artefact: ca, fileName: cname, component: c})
		}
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

// installOne places a pin's artefact in a new directory named after the pin,
// or a component's own artefact in a new directory at the component's path
// inside it, which the pin's artefact installed before it.
func (in Installer) installOne(ctx context.Context, s selected, platform pins.Platform) error {
	label := s.label()
	dir := filepath.Join(in.Dest, s.pin.Name)
	if s.component != nil {
		dir = filepath.Join(dir, filepath.FromSlash(s.component.Path))
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return fmt.Errorf("pin %q: creating %s: %w", label, filepath.Dir(dir), err)
		}
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("pin %q: creating %s: %w", label, dir, err)
	}
	part, err := in.fetch(ctx, s, platform)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(part) }()

	if layout.IsArchive(s.fileName) {
		if err := unpack(part, dir); err != nil {
			return fmt.Errorf("pin %q: unpacking %s: %w", label, s.fileName, err)
		}
		if s.component != nil {
			return nil
		}
		return linkHome(dir)
	}
	if err := os.Chmod(part, layout.InstalledFileMode(s.fileName)); err != nil {
		return fmt.Errorf("pin %q: %w", label, err)
	}
	if err := os.Rename(part, filepath.Join(dir, s.fileName)); err != nil {
		return fmt.Errorf("pin %q: placing %s: %w", label, s.fileName, err)
	}
	return nil
}

// fetch returns the path of the verified download and logs which source served it.
func (in Installer) fetch(ctx context.Context, s selected, platform pins.Platform) (string, error) {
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
	return "", unavailable(s.label(), failures)
}

func (in Installer) fetchFrom(ctx context.Context, s selected, src source, platform pins.Platform) (string, error) {
	part, got, err := writeTemp(in.Dest, "."+strings.ReplaceAll(s.label(), "/", "-")+"-*.part", func(w io.Writer) error {
		return download(ctx, in.Client, src.url, w)
	})
	if err != nil {
		return "", err
	}
	if got != s.artefact.SHA256 {
		_ = os.Remove(part)
		return "", &ArtefactRejectedError{
			Pin:      s.label(),
			Version:  s.version(),
			Platform: pins.PlatformName(platform),
			URL:      src.url,
			Want:     s.artefact.SHA256,
			Got:      got,
		}
	}
	return part, nil
}

func (in Installer) logVerified(s selected, platform pins.Platform, src source, failures []sourceFailure) error {
	pin := s.pin
	build, commit := pin.Build.BuildID, pin.Build.Commit
	if s.component != nil {
		build, commit = s.component.Version, s.component.Commit
	}
	line := fmt.Sprintf("ArtefactVerified %s %s %s sha256 %s build %s commit %s from %s",
		s.label(), s.version(), pins.PlatformName(platform), s.artefact.SHA256,
		build, commit, src)
	for _, f := range failures {
		line += fmt.Sprintf(" after %s failed: %s", f.source.kind, f.reason())
	}
	if _, err := fmt.Fprintln(in.Log, line); err != nil {
		return fmt.Errorf("pin %q: writing the build log: %w", s.label(), err)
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
