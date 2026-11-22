package supply

// ariadne-kadmou[licence-directory|implements|kadmos://oikos/requirements/2026/10/REQ-00028-anyone-can-pull-it.md]

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/abrosimov/daidalos/internal/layout"
	"github.com/abrosimov/daidalos/internal/pins"
)

// LicenceAssembler fills the image's licence directory from the pins: every
// pin's texts under licenses/<pin>/, every component's under
// licenses/<pin>/<component>/.
type LicenceAssembler struct {
	// Dest is the directory the pins were installed into; the licence
	// directory is created inside it.
	Dest string
	// Repository holds the texts this repository keeps for parts that ship
	// none: toolchain/licences/.
	Repository string
	Log        io.Writer
}

func (a LicenceAssembler) Assemble(set *pins.Set) error {
	out := filepath.Join(a.Dest, layout.LicencesDir)
	for _, pin := range set.Pins {
		dir := filepath.Join(out, pin.Name)
		if err := a.copyTexts(pin.Name, pin.Name, dir, pin.LicenceTexts); err != nil {
			return err
		}
		for _, c := range pin.Components {
			label := pin.Name + "/" + c.Name
			if !isPathElement(c.Name) {
				return fmt.Errorf("licence texts of %s: the component's name is not a single path element", label)
			}
			if err := a.copyTexts(pin.Name, label, filepath.Join(dir, c.Name), c.LicenceTexts); err != nil {
				return err
			}
		}
	}
	return nil
}

func isPathElement(name string) bool {
	return name != "" && !strings.ContainsAny(name, `/\`) && filepath.IsLocal(name)
}

func (a LicenceAssembler) copyTexts(pin, label, dir string, texts []pins.LicenceText) error {
	if len(texts) == 0 {
		return fmt.Errorf("licence texts of %s: the pins file names none, and the licence directory must hold one for every pin and component", label)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("licence texts of %s: %w", label, err)
	}
	for _, lt := range texts {
		from, err := a.copyText(pin, dir, lt)
		if err != nil {
			return fmt.Errorf("licence texts of %s: %w", label, err)
		}
		if _, err := fmt.Fprintf(a.Log, "LicenceText %s from %s\n", label, from); err != nil {
			return fmt.Errorf("writing the build log: %w", err)
		}
	}
	return nil
}

// copyText returns a description of the source it copied from.
func (a LicenceAssembler) copyText(pin, dir string, lt pins.LicenceText) (string, error) {
	switch {
	case lt.Path != "":
		root, err := os.OpenRoot(layout.PinDir(a.Dest, pin))
		if err != nil {
			return "", fmt.Errorf("opening the pin's directory: %w", err)
		}
		defer func() { _ = root.Close() }()
		from := pin + ":" + lt.Path
		if jar, member, inJar := strings.Cut(lt.Path, "!/"); inJar {
			return from, copyJarMember(root, jar, member, dir)
		}
		return from, copyFromRoot(root, lt.Path, dir)
	case lt.RepositoryFile != "":
		root, err := os.OpenRoot(a.Repository)
		if err != nil {
			return "", fmt.Errorf("opening %s: %w", a.Repository, err)
		}
		defer func() { _ = root.Close() }()
		from := "repository:" + lt.RepositoryFile
		f, err := root.Open(filepath.FromSlash(lt.RepositoryFile))
		if err != nil {
			return "", fmt.Errorf("repository_file %s: %w", lt.RepositoryFile, err)
		}
		defer func() { _ = f.Close() }()
		return from, writeText(f, filepath.Join(dir, path.Base(lt.RepositoryFile)))
	default:
		return "", errors.New("a licence_text names neither a path nor a repository_file")
	}
}

// copyFromRoot copies a file, or a directory whole with its links followed,
// under its base name.
func copyFromRoot(root *os.Root, name, dir string) error {
	fsys := root.FS()
	info, err := fs.Stat(fsys, name)
	if err != nil {
		return fmt.Errorf("path %s: %w", name, err)
	}
	if !info.IsDir() {
		return copyFSFile(fsys, name, filepath.Join(dir, path.Base(name)))
	}
	target := filepath.Join(dir, path.Base(name))
	return fs.WalkDir(fsys, name, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("path %s: %w", p, err)
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, name), "/")
		dst := filepath.Join(target, filepath.FromSlash(rel))
		if d.IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return fmt.Errorf("creating %s: %w", dst, err)
			}
			return nil
		}
		return copyFSFile(fsys, p, dst)
	})
}

func copyFSFile(fsys fs.FS, name, dst string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return fmt.Errorf("path %s: %w", name, err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("path %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("path %s is not a regular file", name)
	}
	return writeText(f, dst)
}

func copyJarMember(root *os.Root, jar, member, dir string) error {
	f, err := root.Open(filepath.FromSlash(jar))
	if err != nil {
		return fmt.Errorf("jar %s: %w", jar, err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("jar %s: %w", jar, err)
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return fmt.Errorf("jar %s: %w", jar, err)
	}
	for _, zf := range zr.File {
		if zf.Name != member || zf.FileInfo().IsDir() {
			continue
		}
		r, err := zf.Open()
		if err != nil {
			return fmt.Errorf("jar %s member %s: %w", jar, member, err)
		}
		defer func() { _ = r.Close() }()
		return writeText(r, filepath.Join(dir, path.Base(member)))
	}
	return fmt.Errorf("jar %s has no file %s", jar, member)
}

// writeText refuses to replace a file, so that two texts under one name are
// a build error rather than a lost licence.
func writeText(r io.Reader, dst string) error {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("writing %s: %w", dst, err)
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return fmt.Errorf("writing %s: %w", dst, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("writing %s: %w", dst, err)
	}
	return nil
}
