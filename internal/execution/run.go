package execution

// ariadne-kadmou[library-path|implements|kadmos://oikos/requirements/2026/10/REQ-00002-parse-with-sany.md]

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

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
	Stdin    *os.File
	Stdout   *os.File
	Stderr   *os.File
	// Signals are forwarded to the tool's process group while it runs; those
	// received before it starts reach it as soon as it has started.
	Signals <-chan os.Signal
	// ModulePath lists directories SANY and TLC search before the registry's
	// library path; validation sets it, a pass-through run never does.
	ModulePath []string
}

// Run starts the verifier with the caller's arguments and the defaults, and
// returns the tool's exit status, or 128 plus the signal number when a signal
// ended it.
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
		return 0, &RefusedError{Code: ExitPinMismatch, Err: err}
	}
	image, err := imageOf(r.Root, set, reg, platform)
	if err != nil {
		return 0, err
	}
	if len(r.ModulePath) > 0 {
		dirs := slices.DeleteFunc(slices.Concat(r.ModulePath, []string{image.LibraryPath[v]}), func(d string) bool { return d == "" })
		image.LibraryPath[v] = strings.Join(dirs, string(filepath.ListSeparator))
	}
	scratch, cleanup, err := prepareScratch(r.WorkDir, v)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	inv, err := Build(Request{Verifier: v, Args: args, Getenv: r.getenv, Image: image, Scratch: scratch})
	if err != nil {
		return 0, err
	}
	env := withEnv(r.Environ, slices.Concat(inv.Env, []string{
		"HOME=" + scratch.Home,
		"ISABELLE_HOME_USER=" + scratch.IsabelleHomeUser,
	}))
	return r.supervise(inv, env)
}

// withEnv sets each name=value of set in environ, replacing an earlier entry
// of the same name, since a C program's getenv reads the first one.
func withEnv(environ, set []string) []string {
	names := map[string]bool{}
	for _, kv := range set {
		name, _, _ := strings.Cut(kv, "=")
		names[name] = true
	}
	kept := slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return names[name]
	})
	return append(kept, set...)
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

// prepareScratch lays the run's scratch out under .build/ in the working
// directory or, when the mount is read-only, under a temporary directory
// outside it that is removed when the tool ends (D-027). The cleanup removes
// the run's own temporary directory in either case.
func prepareScratch(workDir string, v Verifier) (Scratch, func(), error) {
	scratch, err := layOutScratch(filepath.Join(workDir, ScratchDir), v)
	if err == nil {
		return scratch, func() { _ = os.RemoveAll(scratch.TmpDir) }, nil
	}
	if !errors.Is(err, syscall.EROFS) {
		return Scratch{}, nil, err
	}
	outside, err := os.MkdirTemp("", "daidalos-scratch-")
	if err != nil {
		return Scratch{}, nil, fmt.Errorf("the mount %s is read-only, and creating a scratch directory outside it failed: %w", workDir, err)
	}
	removeOutside := func() { _ = os.RemoveAll(outside) }
	scratch, err = layOutScratch(outside, v)
	if err != nil {
		removeOutside()
		return Scratch{}, nil, fmt.Errorf("the mount %s is read-only: %w", workDir, err)
	}
	return scratch, removeOutside, nil
}

// layOutScratch gives each run its own temporary directory and TLC its own
// metadata directory, as TLC's default does, and every tool one home.
func layOutScratch(root string, v Verifier) (Scratch, error) {
	tmpRoot := filepath.Join(root, scratchTmpDir)
	isabelleHomeUser := scratchUnder(root, "").IsabelleHomeUser
	for _, dir := range []string{tmpRoot, isabelleHomeUser} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Scratch{}, fmt.Errorf("creating the scratch directory %s: %w", dir, err)
		}
	}
	tmp, err := os.MkdirTemp(tmpRoot, string(v)+"-")
	if err != nil {
		return Scratch{}, fmt.Errorf("creating the run's temporary directory under %s: %w", tmpRoot, err)
	}
	return scratchUnder(root, filepath.Base(tmp)), nil
}

const scratchTmpDir = "tmp"

func scratchUnder(root, run string) Scratch {
	home := filepath.Join(root, "home")
	return Scratch{
		TmpDir:           filepath.Join(root, scratchTmpDir, run),
		MetaDir:          filepath.Join(root, "states", run),
		OutDir:           filepath.Join(root, "apalache-out"),
		Home:             home,
		IsabelleHomeUser: filepath.Join(home, ".isabelle"),
	}
}
