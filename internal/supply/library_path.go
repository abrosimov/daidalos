package supply

// ariadne-kadmou[library-path-build|implements|kadmos://oikos/requirements/2026/10/REQ-00002-parse-with-sany.md]

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/abrosimov/daidalos/internal/layout"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	"github.com/abrosimov/daidalos/internal/registry"
)

var moduleNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// BuildLibraryPaths writes, for every tool whose lookup takes a library path,
// a directory holding a copy of exactly the modules the registry says that
// tool resolves, taken from the installed pins under root. A directory rather
// than the pins' own locations, because tlapm's stdlib also holds copies of
// standard modules and apalache.jar carries its own tla2tools classes.
func BuildLibraryPaths(root string, reg *registryv0.LibraryRegistry, log io.Writer) error {
	if err := os.Mkdir(layout.LibraryPathRoot(root), 0o755); err != nil {
		return fmt.Errorf("creating the library path directory: %w", err)
	}
	for _, tool := range layout.LibraryPathTools {
		dir := layout.LibraryPathDir(root, tool)
		if err := os.Mkdir(dir, 0o755); err != nil {
			return fmt.Errorf("creating the library path of %s: %w", tool, err)
		}
		var counts []string
		for _, s := range registry.ServedOutsideTheTool(reg, tool) {
			lib := s.Library
			loc, err := layout.ResolveLocation(root, lib.GetPin(), lib.GetLocation())
			if err != nil {
				return fmt.Errorf("library %q: %w", lib.GetName(), err)
			}
			if err := copyModules(loc, s.Modules, dir); err != nil {
				return fmt.Errorf("library %q for %s: %w", lib.GetName(), tool, err)
			}
			counts = append(counts, fmt.Sprintf("%s %d", lib.GetName(), len(s.Modules)))
		}
		if _, err := fmt.Fprintf(log, "LibraryPath %s %s: %s\n", tool, dir, strings.Join(counts, ", ")); err != nil {
			return fmt.Errorf("writing the build log: %w", err)
		}
	}
	return nil
}

func copyModules(loc layout.Location, modules []string, dest string) error {
	for _, m := range modules {
		if !moduleNamePattern.MatchString(m) {
			return fmt.Errorf("module name %q is not a TLA+ module name", m)
		}
	}
	if loc.Jar == "" {
		return copyModulesFromDir(loc.Dir, modules, dest)
	}
	return copyModulesFromJar(loc.Jar, loc.Dir, modules, dest)
}

func copyModulesFromDir(src string, modules []string, dest string) error {
	for _, m := range modules {
		f, err := os.Open(filepath.Join(src, m+".tla"))
		if err != nil {
			return fmt.Errorf("module %s: %w", m, err)
		}
		err = writeModule(dest, m, f)
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("module %s: %w", m, closeErr)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func copyModulesFromJar(jar, dir string, modules []string, dest string) error {
	r, err := zip.OpenReader(jar)
	if err != nil {
		return fmt.Errorf("opening %s: %w", jar, err)
	}
	defer func() { _ = r.Close() }()
	for _, m := range modules {
		name := path.Join(dir, m+".tla")
		f, err := r.Open(name)
		if err != nil {
			return fmt.Errorf("module %s: %s holds no %s: %w", m, jar, name, err)
		}
		err = writeModule(dest, m, f)
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("module %s: %w", m, closeErr)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func writeModule(dest, module string, r io.Reader) error {
	out, err := os.OpenFile(filepath.Join(dest, module+".tla"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("module %s is served by two libraries", module)
	}
	if err != nil {
		return fmt.Errorf("module %s: %w", module, err)
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return fmt.Errorf("module %s: %w", module, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("module %s: %w", module, err)
	}
	return nil
}
