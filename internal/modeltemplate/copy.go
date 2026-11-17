// Package modeltemplate copies the template model directory baked into the
// image into a directory of the caller's.
package modeltemplate

// ariadne-kadmou[copy-the-template|implements|kadmos://oikos/requirements/2026/10/REQ-00023-ship-a-template-model-directory.md]

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// OccupiedError is the refusal of a target that already holds something the
// template would write (DM-13): the target is left unchanged.
type OccupiedError struct {
	Target string
	Paths  []string
}

func (e *OccupiedError) Error() string {
	return fmt.Sprintf("%s already holds %s, which the template would write; nothing was written, so that no file of yours is overwritten",
		e.Target, strings.Join(e.Paths, ", "))
}

// entry is a directory or a file of the template, slash-separated.
type entry struct {
	path string
	dir  bool
	mode fs.FileMode
}

// Copy copies every directory and file of src into target, creating target
// when it is absent, and returns the files written, slash-separated relative
// to target, in lexical order. A failure part-way removes what it wrote.
func Copy(src fs.FS, target string) ([]string, error) {
	entries, err := templateEntries(src)
	if err != nil {
		return nil, err
	}
	createdTarget, err := prepareTarget(target, entries)
	if err != nil {
		return nil, err
	}
	c := &copier{src: src, target: target, createdTarget: createdTarget}
	if err := c.copy(entries); err != nil {
		return nil, errors.Join(err, c.rollback())
	}
	var written []string
	for _, e := range entries {
		if !e.dir {
			written = append(written, e.path)
		}
	}
	return written, nil
}

// templateEntries lists src in lexical order, every directory before what it
// holds.
func templateEntries(src fs.FS) ([]entry, error) {
	var entries []entry
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("reading the template at %s: %w", p, err)
		}
		if p == "." {
			return nil
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("the template's %s is not a regular file or a directory", p)
		}
		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("reading the template at %s: %w", p, err)
		}
		entries = append(entries, entry{path: p, dir: d.IsDir(), mode: info.Mode().Perm()})
		return nil
	})
	return entries, err
}

// prepareTarget refuses a target holding anything the template would write,
// and creates an absent target; it returns the highest directory it created.
func prepareTarget(target string, entries []entry) (string, error) {
	info, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) {
		highest, err := highestMissing(target)
		if err != nil {
			return "", err
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			return "", fmt.Errorf("creating the target directory %s: %w", target, err)
		}
		return highest, nil
	}
	if err != nil {
		return "", fmt.Errorf("reading the target directory %s: %w", target, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("the target %s is not a directory", target)
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return "", fmt.Errorf("opening the target directory %s: %w", target, err)
	}
	defer func() { _ = root.Close() }()

	var occupied []string
	for _, e := range entries {
		if slices.ContainsFunc(occupied, func(o string) bool { return strings.HasPrefix(e.path, o+"/") }) {
			continue
		}
		info, err := root.Lstat(filepath.FromSlash(e.path))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("reading %s in the target directory %s: %w", e.path, target, err)
		}
		// A directory the template also has is shared, not overwritten; a
		// symbolic link in its place is never followed.
		if e.dir && info.IsDir() {
			continue
		}
		occupied = append(occupied, e.path)
	}
	if len(occupied) > 0 {
		return "", &OccupiedError{Target: target, Paths: occupied}
	}
	return "", nil
}

// highestMissing is the highest ancestor of p, p included, that does not exist.
func highestMissing(p string) (string, error) {
	highest := p
	for parent := filepath.Dir(highest); parent != highest; parent = filepath.Dir(highest) {
		_, err := os.Lstat(parent)
		if err == nil {
			return highest, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("reading %s: %w", parent, err)
		}
		highest = parent
	}
	return highest, nil
}

type copier struct {
	src    fs.FS
	target string
	// createdTarget is the highest directory created for an absent target.
	createdTarget string
	// created holds what the copy created inside an existing target, in order.
	created []string
}

func (c *copier) copy(entries []entry) error {
	root, err := os.OpenRoot(c.target)
	if err != nil {
		return fmt.Errorf("opening the target directory %s: %w", c.target, err)
	}
	defer func() { _ = root.Close() }()
	for _, e := range entries {
		if e.dir {
			err := root.Mkdir(filepath.FromSlash(e.path), 0o755)
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			if err != nil {
				return fmt.Errorf("creating %s in %s: %w", e.path, c.target, err)
			}
			c.created = append(c.created, e.path)
			continue
		}
		if err := c.copyFile(root, e); err != nil {
			return err
		}
	}
	return nil
}

func (c *copier) copyFile(root *os.Root, f entry) error {
	in, err := c.src.Open(f.path)
	if err != nil {
		return fmt.Errorf("opening the template's %s: %w", f.path, err)
	}
	defer func() { _ = in.Close() }()
	// O_EXCL: a file that appeared since the target was checked is never overwritten.
	out, err := root.OpenFile(filepath.FromSlash(f.path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, f.mode)
	if err != nil {
		return fmt.Errorf("creating %s in %s: %w", f.path, c.target, err)
	}
	c.created = append(c.created, f.path)
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return fmt.Errorf("writing %s in %s: %w", f.path, c.target, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("writing %s in %s: %w", f.path, c.target, err)
	}
	return nil
}

func (c *copier) rollback() error {
	if c.createdTarget != "" {
		if err := os.RemoveAll(c.createdTarget); err != nil {
			return fmt.Errorf("removing the partial copy %s: %w", c.createdTarget, err)
		}
		return nil
	}
	var errs []error
	for _, p := range slices.Backward(c.created) {
		if err := os.Remove(filepath.Join(c.target, filepath.FromSlash(p))); err != nil {
			errs = append(errs, fmt.Errorf("removing %s of the partial copy: %w", p, err))
		}
	}
	return errors.Join(errs...)
}
