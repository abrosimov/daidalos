package execution

// ariadne-kadmou[pin-check-before-start|implements|kadmos://oikos/requirements/2026/10/REQ-00032-pass-tool-outcomes-through-under-documented-defaults.md]

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/abrosimov/daidalos/internal/layout"
	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	pinJDK              = "jdk"
	pinTla2tools        = "tla2tools"
	pinCommunityModules = "community-modules"
	pinApalache         = "apalache"
	pinTlapm            = "tlapm"
	pinQuint            = "quint"
)

var pinsOf = map[Verifier][]string{
	SANY:     {pinJDK, pinTla2tools},
	TLC:      {pinJDK, pinTla2tools, pinCommunityModules},
	PlusCal:  {pinJDK, pinTla2tools},
	Apalache: {pinJDK, pinApalache},
	TLAPS:    {pinTlapm},
	// The JDK runs the Apalache server Quint reaches.
	Quint: {pinJDK, pinQuint},
}

type PinMismatchError struct {
	Pin  string
	File string
	Want string
	Got  string
}

func (e *PinMismatchError) Error() string {
	return fmt.Sprintf("InvocationRefused pin mismatch: %s has sha256 %s, the pin %q says %s; no tool was started",
		e.File, e.Got, e.Pin, e.Want)
}

// CheckPins compares, for every pin the verifier runs on, each installed file
// the pins file gives a sha256 for: a jar artefact itself, and the components
// of an archive whose digest the pins file records for the platform. An
// unpacked archive has no digest of its own in the image.
func CheckPins(root string, set *pins.Set, platform pins.Platform, v Verifier) error {
	for _, name := range pinsOf[v] {
		pin, err := pins.Find(set, name)
		if err != nil {
			return fmt.Errorf("InvocationRefused: %w", err)
		}
		a, err := pins.ArtefactFor(pin, platform)
		if err != nil {
			return fmt.Errorf("InvocationRefused: %w", err)
		}
		file, err := layout.ArtefactFileName(a.URL)
		if err != nil {
			return fmt.Errorf("InvocationRefused pin %q: %w", name, err)
		}
		dir := layout.PinDir(root, name)
		if !layout.IsArchive(file) {
			if err := checkFile(name, filepath.Join(dir, file), a.SHA256); err != nil {
				return err
			}
		}
		for _, c := range pin.Components {
			want, err := pins.ComponentFileSHA256For(pin, c, platform)
			if err != nil {
				return fmt.Errorf("InvocationRefused: %w", err)
			}
			if want == "" {
				continue
			}
			if err := checkFile(name, filepath.Join(dir, filepath.FromSlash(c.Path)), want); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkFile(pin, path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("InvocationRefused pin %q: %w", pin, err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("InvocationRefused pin %q: reading %s: %w", pin, path, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return &PinMismatchError{Pin: pin, File: path, Want: want, Got: got}
	}
	return nil
}
