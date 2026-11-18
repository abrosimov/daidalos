package judging

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"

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
	modules, others := sourcesOf(m.Manifest)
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

// sourcesOf is the modules, listed and depended on, and the configurations,
// by their path relative to the manifest.
func sourcesOf(m *modelv0.Manifest) (modules, configurations []string) {
	for _, d := range m.GetModule() {
		modules = append(modules, d.GetPath())
	}
	modules = append(modules, m.GetSourceDependencies()...)
	for _, c := range m.GetCheck() {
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
