package supply

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// unpack writes a gzipped tar archive into dest through an os.Root, so that no
// member, link or path through a link lands outside dest.
func unpack(archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("opening the archive: %w", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("reading the archive: %w", err)
	}
	defer func() { _ = gz.Close() }()
	root, err := os.OpenRoot(dest)
	if err != nil {
		return fmt.Errorf("opening %s: %w", dest, err)
	}
	defer func() { _ = root.Close() }()

	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading the archive: %w", err)
		}
		if err := unpackMember(root, tr, h); err != nil {
			return err
		}
	}
}

func unpackMember(root *os.Root, r io.Reader, h *tar.Header) error {
	name, err := memberPath(h.Name)
	if err != nil {
		return err
	}
	if name == "." || h.Typeflag == tar.TypeXGlobalHeader {
		return nil
	}
	if h.Typeflag != tar.TypeDir {
		if err := mkdirParent(root, name); err != nil {
			return err
		}
	}
	switch h.Typeflag {
	case tar.TypeDir:
		if err := root.MkdirAll(name, 0o755); err != nil {
			return fmt.Errorf("member %q: %w", h.Name, err)
		}
	case tar.TypeReg:
		return writeFile(root, name, r, h)
	case tar.TypeSymlink:
		if path.IsAbs(h.Linkname) {
			return fmt.Errorf("member %q links to the absolute path %q", h.Name, h.Linkname)
		}
		if _, err := memberPath(path.Join(path.Dir(path.Clean(h.Name)), h.Linkname)); err != nil {
			return fmt.Errorf("member %q links to %q, outside the destination", h.Name, h.Linkname)
		}
		if err := root.Symlink(h.Linkname, name); err != nil {
			return fmt.Errorf("member %q: %w", h.Name, err)
		}
	case tar.TypeLink:
		target, err := memberPath(h.Linkname)
		if err != nil {
			return fmt.Errorf("member %q: %w", h.Name, err)
		}
		if err := root.Link(target, name); err != nil {
			return fmt.Errorf("member %q: %w", h.Name, err)
		}
	default:
		return fmt.Errorf("member %q has tar type %q, which is neither a file, a directory nor a link", h.Name, h.Typeflag)
	}
	return nil
}

// writeFile normalises the mode to 0644 or 0755, so that any uid the
// entrypoint switches to can read every installed file.
func writeFile(root *os.Root, name string, r io.Reader, h *tar.Header) error {
	mode := os.FileMode(0o644)
	if h.Mode&0o111 != 0 {
		mode = 0o755
	}
	out, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("member %q: %w", h.Name, err)
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return fmt.Errorf("member %q: %w", h.Name, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("member %q: %w", h.Name, err)
	}
	return nil
}

func mkdirParent(root *os.Root, name string) error {
	parent := filepath.Dir(name)
	if parent == "." {
		return nil
	}
	if err := root.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", parent, err)
	}
	return nil
}

func memberPath(raw string) (string, error) {
	clean := path.Clean(raw)
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("member %q lies outside the destination", raw)
	}
	return filepath.FromSlash(clean), nil
}
