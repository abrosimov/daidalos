package judging

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/abrosimov/daidalos/internal/execution"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// Snapshot is the one copy of the model's sources every check of a judged
// run executes on (D-040). It mirrors the mount, so that a source dependency
// keeps its path relative to the model.
type Snapshot struct {
	// Dir is the model directory inside the snapshot.
	Dir string
	// SearchPath holds the snapshot's directories of the listed modules and
	// the source dependencies, which SANY and TLC search first.
	SearchPath []string
	// Modules are the texts of the listed modules and source dependencies.
	Modules [][]byte
	// files are the copied files' bytes by their path in the model directory.
	files map[string][]byte
}

// takeSnapshot copies the listed modules, every configuration a check names
// and the source dependencies from the mount into a fresh directory at
// target. os.Root confines every read to the mount and every write to the
// target, whatever a path says.
func takeSnapshot(m Model, target string) (*Snapshot, error) {
	if err := os.RemoveAll(target); err != nil {
		return nil, fmt.Errorf("removing the previous snapshot %s: %w", target, err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, fmt.Errorf("creating the snapshot directory %s: %w", target, err)
	}
	mount, err := os.OpenRoot(m.Mount)
	if err != nil {
		return nil, fmt.Errorf("opening the mount %s: %w", m.Mount, err)
	}
	defer func() { _ = mount.Close() }()
	into, err := os.OpenRoot(target)
	if err != nil {
		return nil, fmt.Errorf("opening the snapshot directory %s: %w", target, err)
	}
	defer func() { _ = into.Close() }()

	s := &Snapshot{Dir: filepath.Join(target, filepath.FromSlash(m.Dir)), files: map[string][]byte{}}
	listed, quint, err := unitModules(mount, m.Dir)
	if err != nil {
		return nil, err
	}
	modules, others := sourcesOf(m.Manifest, listed)
	others = append(others, quint...)
	for _, rel := range slices.Concat(modules, others) {
		if _, done := s.files[rel]; done {
			continue
		}
		inMount := path.Join(m.Dir, rel)
		data, err := mount.ReadFile(inMount)
		if err != nil {
			return nil, fmt.Errorf("reading %s for the snapshot: %w", rel, err)
		}
		if err := into.MkdirAll(path.Dir(inMount), 0o755); err != nil {
			return nil, fmt.Errorf("creating the snapshot's directory for %s: %w", rel, err)
		}
		if err := into.WriteFile(inMount, data, 0o644); err != nil {
			return nil, fmt.Errorf("copying %s into the snapshot: %w", rel, err)
		}
		s.files[rel] = data
		if slices.Contains(modules, rel) {
			s.Modules = append(s.Modules, data)
			if dir := filepath.Join(target, filepath.FromSlash(path.Dir(inMount))); !slices.Contains(s.SearchPath, dir) {
				s.SearchPath = append(s.SearchPath, dir)
			}
		}
	}
	return s, nil
}

// unitModules is the unit's modules, every .tla file of its directory
// outside the reserved and generated directories, by their path relative to
// the manifest (D-072), and its Quint sources, every .qnt file (D-078).
func unitModules(mount *os.Root, dir string) (modules, quint []string, err error) {
	unit, err := fs.Sub(mount.FS(), dir)
	if err != nil {
		return nil, nil, fmt.Errorf("opening the unit's directory %s: %w", dir, err)
	}
	err = fs.WalkDir(unit, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("listing the unit's directory at %s: %w", p, err)
		}
		if d.IsDir() {
			if p != "." && skippedByModules(p, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || strings.Contains(d.Name(), "_TTrace_") {
			return nil
		}
		switch path.Ext(p) {
		case ".tla":
			modules = append(modules, p)
		case ".qnt":
			quint = append(quint, p)
		}
		return nil
	})
	return modules, quint, err
}

// skippedByModules is a directory no module is read from: what the tools
// and the judge write, and git's own (the directories validation skips).
func skippedByModules(p, name string) bool {
	switch name {
	case ".git", "states", "_apalache-out", ".tlacache":
		return true
	}
	return p == "counterexamples" || p == execution.ScratchDir
}

// sourcesOf is the modules, the unit's and depended on, and the
// configurations, by their path relative to the manifest.
func sourcesOf(m *modelv0.Manifest, listed []string) (modules, configurations []string) {
	modules = slices.Clone(listed)
	modules = append(modules, m.GetDependsOn()...)
	for _, c := range m.GetChecks() {
		if cfg := c.GetConfig(); cfg != "" && !slices.Contains(configurations, cfg) {
			configurations = append(configurations, cfg)
		}
	}
	return modules, configurations
}

// file is the snapshot's copy of a model file.
func (s *Snapshot) file(rel string) ([]byte, error) {
	data, ok := s.files[rel]
	if !ok {
		return nil, fmt.Errorf("%s is not part of the snapshot", rel)
	}
	return data, nil
}
