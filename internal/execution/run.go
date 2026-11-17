package execution

// ariadne-kadmou[library-path|implements|kadmos://oikos/requirements/2026/10/REQ-00002-parse-with-sany.md]

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/registry"
)

// ScratchDir is the model's scratch directory, under the working directory
// (D-016).
const ScratchDir = ".build"

type Runner struct {
	Root string
	// Platform is the one the image was built for, as linux/amd64.
	Platform string
	WorkDir  string
	Environ  []string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// Run starts the verifier with the caller's arguments and the defaults, and
// returns the tool's exit status.
func (r *Runner) Run(v Verifier, args []string) (int, error) {
	set, err := pins.Load(filepath.Join(r.Root, layout.PinsFile))
	if err != nil {
		return 0, err
	}
	reg, err := registry.Load(filepath.Join(r.Root, layout.RegistryFile))
	if err != nil {
		return 0, err
	}
	platform, err := pins.ParsePlatform(r.Platform)
	if err != nil {
		return 0, err
	}
	if err := CheckPins(r.Root, set, platform, v); err != nil {
		return 0, err
	}
	image, err := imageOf(r.Root, set, reg, platform)
	if err != nil {
		return 0, err
	}
	scratch, err := prepareScratch(r.WorkDir, v)
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(scratch.TmpDir) }()

	inv, err := Build(Request{Verifier: v, Args: args, Getenv: r.getenv, Image: image, Scratch: scratch})
	if err != nil {
		return 0, err
	}
	return r.start(inv)
}

// getenv reads the last entry of a name, the one the started tool sees.
func (r *Runner) getenv(name string) string {
	for _, kv := range slices.Backward(r.Environ) {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			return v
		}
	}
	return ""
}

func (r *Runner) start(inv Invocation) (int, error) {
	cmd := exec.Command(inv.Path, inv.Args...)
	cmd.Dir = r.WorkDir
	cmd.Env = append(append([]string{}, r.Environ...), inv.Env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Stdin, r.Stdout, r.Stderr
	err := cmd.Run()
	var exited *exec.ExitError
	if errors.As(err, &exited) {
		if code := exited.ExitCode(); code >= 0 {
			return code, nil
		}
		return 0, fmt.Errorf("%s %s ended without an exit status: %w", inv.Verifier, inv.Path, err)
	}
	if err != nil {
		return 0, fmt.Errorf("starting %s %s: %w", inv.Verifier, inv.Path, err)
	}
	return 0, nil
}

func imageOf(root string, set *pinsv0.PinSet, reg *registryv0.LibraryRegistry, platform pinsv0.Platform) (Image, error) {
	tla2tools, err := jarOf(root, set, pinTla2tools, platform)
	if err != nil {
		return Image{}, err
	}
	communityModules, err := jarOf(root, set, pinCommunityModules, platform)
	if err != nil {
		return Image{}, err
	}
	home := func(pin string, rel ...string) string {
		return filepath.Join(append([]string{layout.PinDir(root, pin), layout.HomeLink}, rel...)...)
	}
	image := Image{
		Java:             home(pinJDK, "bin", "java"),
		Tla2tools:        tla2tools,
		CommunityModules: communityModules,
		ApalacheLauncher: home(pinApalache, "bin", "apalache-mc"),
		ApalacheConfig:   filepath.Join(root, layout.ApalacheEmptyConfig),
		Tlapm:            home(pinTlapm, "bin", "tlapm"),
		LibraryPath:      map[Verifier]string{},
	}
	for v, tool := range map[Verifier]registryv0.Tool{SANY: registryv0.Tool_TOOL_SANY, TLC: registryv0.Tool_TOOL_TLC} {
		if len(registry.ServedOutsideTheTool(reg, tool)) > 0 {
			image.LibraryPath[v] = layout.LibraryPathDir(root, tool)
		}
	}
	return image, nil
}

func jarOf(root string, set *pinsv0.PinSet, name string, platform pinsv0.Platform) (string, error) {
	pin, err := pins.Find(set, name)
	if err != nil {
		return "", err
	}
	a, err := pins.ArtefactFor(pin, platform)
	if err != nil {
		return "", err
	}
	file, err := layout.ArtefactFileName(a.GetUrl())
	if err != nil {
		return "", fmt.Errorf("pin %q: %w", name, err)
	}
	return filepath.Join(layout.PinDir(root, name), file), nil
}

// prepareScratch gives each run its own temporary directory, removed when the
// tool ends, and TLC its own metadata directory, as TLC's default does.
func prepareScratch(workDir string, v Verifier) (Scratch, error) {
	scratch := filepath.Join(workDir, ScratchDir)
	tmpRoot := filepath.Join(scratch, "tmp")
	if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
		return Scratch{}, fmt.Errorf("creating the scratch directory: %w", err)
	}
	tmp, err := os.MkdirTemp(tmpRoot, string(v)+"-")
	if err != nil {
		return Scratch{}, fmt.Errorf("creating the run's temporary directory: %w", err)
	}
	return Scratch{
		TmpDir:  tmp,
		MetaDir: filepath.Join(scratch, "states", filepath.Base(tmp)),
		OutDir:  filepath.Join(scratch, "apalache-out"),
	}, nil
}
