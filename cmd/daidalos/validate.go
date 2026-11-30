package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/registry"
	"github.com/abrosimov/daidalos/internal/validation"
)

func validateWorkingDirectory(signals <-chan os.Signal) (*modelv0.Manifest, []validation.Finding, error) {
	m, err := validateWorkingModel(signals)
	return m.manifest, m.findings, err
}

// workingModelName is the model's name: the name of the unit directory, the
// working directory (D-070). A variable, so that tests can name the model.
var workingModelName = func() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return filepath.Base(wd)
}

// workingModel is the model in the working directory, validated.
type workingModel struct {
	workDir string
	// mount is the directory mounted into the container; dir the working
	// directory inside it, slash-separated.
	mount    string
	dir      string
	manifest *modelv0.Manifest
	// manifestText is the manifest's bytes as validation read them.
	manifestText []byte
	findings     []validation.Finding
}

// validateWorkingModel validates the working directory, as the owner of the
// directory, and returns its manifest when there is no finding.
func validateWorkingModel(signals <-chan os.Signal) (workingModel, error) {
	wd, err := os.Getwd()
	if err != nil {
		return workingModel{}, fmt.Errorf("reading the working directory: %w", err)
	}
	if err := execution.BecomeOwnerOf(wd); err != nil {
		return workingModel{}, err
	}
	reg, err := registry.Load(filepath.Join(layout.Root, layout.RegistryFile))
	if err != nil {
		return workingModel{}, err
	}
	mount, err := mountOf(wd, deviceOf)
	if err != nil {
		return workingModel{}, err
	}
	modelDir, err := filepath.Rel(mount, wd)
	if err != nil {
		return workingModel{}, fmt.Errorf("placing the working directory %s inside its mount %s: %w", wd, mount, err)
	}
	root, err := os.OpenRoot(mount)
	if err != nil {
		return workingModel{}, fmt.Errorf("opening the mount %s: %w", mount, err)
	}
	defer func() { _ = root.Close() }()
	m := workingModel{workDir: wd, mount: mount, dir: filepath.ToSlash(modelDir)}
	m.manifest, m.manifestText, m.findings, err = validation.ValidManifest(validation.Input{
		Mount:    root.FS(),
		Dir:      m.dir,
		Registry: reg,
		Parser: &sanyParser{mount: mount, runner: execution.Runner{
			Root:     layout.Root,
			Platform: imagePlatform(),
			WorkDir:  wd,
			Environ:  os.Environ(),
			Signals:  signals,
		}},
	})
	return m, err
}

// mountOf is the highest directory above dir on dir's own file system: the
// directory mounted into the container. When that is the root, dir lies in
// the image itself and is its own mount.
func mountOf(dir string, device func(string) (uint64, error)) (string, error) {
	own, err := device(dir)
	if err != nil {
		return "", err
	}
	mount := dir
	for parent := filepath.Dir(mount); parent != mount; parent = filepath.Dir(mount) {
		dev, err := device(parent)
		if err != nil {
			return "", err
		}
		if dev != own {
			return mount, nil
		}
		mount = parent
	}
	return dir, nil
}

func deviceOf(p string) (uint64, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(p, &st); err != nil {
		return 0, fmt.Errorf("reading the file system of %s: %w", p, err)
	}
	return uint64(st.Dev), nil
}

// sanyParser parses a module through the pass-through path of SANY, with the
// run's output captured instead of passed to the caller.
type sanyParser struct {
	mount  string
	runner execution.Runner
}

func (p *sanyParser) ParseModule(module string, searchPath []string) (string, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return "", fmt.Errorf("creating the pipe for SANY's report: %w", err)
	}
	defer func() { _ = r.Close() }()
	var report bytes.Buffer
	copied := make(chan error, 1)
	go func() {
		_, err := io.Copy(&report, r)
		copied <- err
	}()

	runner := p.runner
	runner.Stdout, runner.Stderr = w, w
	for _, dir := range searchPath {
		runner.ModulePath = append(runner.ModulePath, filepath.Join(p.mount, filepath.FromSlash(dir)))
	}
	code, runErr := runner.Run(execution.SANY, []string{filepath.Join(p.mount, filepath.FromSlash(module))})
	_ = w.Close()
	if err := <-copied; err != nil {
		return "", fmt.Errorf("reading SANY's report on %s: %w", module, err)
	}
	if runErr != nil {
		return "", runErr
	}
	if code > 128 && slices.Contains(execution.ForwardedSignals, os.Signal(syscall.Signal(code-128))) {
		return "", fmt.Errorf("SANY was ended by signal %d while parsing %s", code-128, module)
	}
	if code == 0 {
		return "", nil
	}
	return report.String(), nil
}
