package execution

// ariadne-kadmou[pass-through-defaults|implements|kadmos://oikos/requirements/2026/10/REQ-00032-pass-tool-outcomes-through-under-documented-defaults.md]
// ariadne-kadmou[jvm-options-variable|implements|kadmos://oikos/requirements/2026/10/REQ-00016-set-jvm-options-per-run.md]

import (
	"fmt"
	"slices"
	"strings"
)

type Verifier string

const (
	SANY     Verifier = "sany"
	TLC      Verifier = "tlc"
	PlusCal  Verifier = "pcal"
	Apalache Verifier = "apalache"
	TLAPS    Verifier = "tlapm"
	Quint    Verifier = "quint"
)

var Verifiers = []Verifier{SANY, TLC, PlusCal, Apalache, TLAPS, Quint}

func ParseVerifier(name string) (Verifier, error) {
	v := Verifier(name)
	if !slices.Contains(Verifiers, v) {
		return "", fmt.Errorf("%q names no verifier", name)
	}
	return v, nil
}

// JVMArgsVariable carries the heap and options of every Java tool; Apalache's
// launcher reads it under the same name.
const JVMArgsVariable = "JVM_ARGS"

type Image struct {
	Java             string
	Tla2tools        string
	CommunityModules string
	ApalacheLauncher string
	ApalacheConfig   string
	Tlapm            string
	// Quint is the standalone binary; QuintHome the directory Quint finds its
	// evaluator and its Apalache in by their layout, whose apalache-mc
	// QuintApalacheLauncher is (D-078).
	Quint                 string
	QuintHome             string
	QuintApalacheLauncher string
	// LibraryPath is empty for a verifier the registry serves no module to
	// beyond the tool's own.
	LibraryPath map[Verifier]string
}

type Scratch struct {
	TmpDir           string
	MetaDir          string
	OutDir           string
	Home             string
	IsabelleHomeUser string
}

type Request struct {
	Verifier Verifier
	Args     []string
	Getenv   func(string) string
	Image    Image
	Scratch  Scratch
	// ServerPort is the loopback port of the Apalache server daidalos starts
	// for a Quint command that needs one.
	ServerPort string
}

type InjectedDefault struct {
	Option string
	Value  string
	Reason string
}

type Invocation struct {
	Verifier   Verifier
	CallerArgs []string
	Injected   []InjectedDefault
	Path       string
	Args       []string
	// Env is added to the caller's environment.
	Env []string
	// Server, when set, is a process started before the tool and stopped
	// after it: the Apalache server a Quint command reaches (D-078).
	Server *Server
}

// Server is a process the tool reaches on a loopback port.
type Server struct {
	Path string
	Args []string
	Port string
}

const (
	reasonTmpdir      = "SANY's unpacked modules do not race, and temporary files stay under the scratch directory"
	reasonLibraryPath = "the registry's modules resolve with no flag"
	reasonErrorCodes  = "a module that fails to parse exits non-zero"
	reasonOverrides   = "Community Modules' Java overrides load"
	reasonMetadir     = "no states/ directory beside the specification"
	reasonNoSpecTE    = "no *_TTrace_* files beside the specification"
	reasonNoCfg       = "the configuration a check names is not overwritten"
	reasonNoOld       = "no .old file is left beside the module"
	reasonConfigFile  = "no .apalache.json or ~/.tlaplus configuration is read"
	reasonOutDir      = "no _apalache-out/ in the working directory"
	reasonApalacheTmp = "apalache-mc's java.io.tmpdir lies under the scratch directory"
	reasonStrict      = "a failed or incomplete proof exits non-zero"
	reasonQuintHome   = "the pinned Rust evaluator and Apalache are found by their layout, and Quint downloads nothing"
	reasonServer      = "an Apalache server started beforehand answers, so that two compilations of one source are identical and no _apalache-out/ is written into the working directory (D-078)"
)

// QuintRefusedError is a Quint command daidalos does not start (D-078).
type QuintRefusedError struct {
	Reason string
}

func (e *QuintRefusedError) Error() string {
	return "InvocationRefused quint: " + e.Reason + "; no tool was started"
}

// Build adds to the caller's arguments exactly the defaults of D-029, each
// yielding when the caller gives the same option.
func Build(r Request) (Invocation, error) {
	b := builder{r: r, jvmArgs: strings.Fields(r.Getenv(JVMArgsVariable))}
	switch r.Verifier {
	case SANY:
		b.jvmProperty("java.io.tmpdir", r.Scratch.TmpDir, reasonTmpdir)
		b.libraryPath()
		b.flag("-error-codes", reasonErrorCodes)
		return b.java("tla2sany.SANY"), nil
	case TLC:
		b.jvmProperty("java.io.tmpdir", r.Scratch.TmpDir, reasonTmpdir)
		b.libraryPath()
		b.classpath(r.Image.CommunityModules, reasonOverrides)
		b.separateOption("-metadir", r.Scratch.MetaDir, reasonMetadir)
		// TLC lets -generateSpecTE win over -noGenerateSpecTE in any order.
		b.flag("-noGenerateSpecTE", reasonNoSpecTE, "-generateSpecTE")
		return b.java("tlc2.TLC"), nil
	case PlusCal:
		b.jvmProperty("java.io.tmpdir", r.Scratch.TmpDir, reasonTmpdir)
		b.flag("-nocfg", reasonNoCfg)
		b.flag("-noold", reasonNoOld)
		return b.java("pcal.trans"), nil
	case Apalache:
		b.environment("TMPDIR", r.Scratch.TmpDir, reasonApalacheTmp)
		b.joinedOption("--config-file", r.Image.ApalacheConfig, "CONFIG_FILE", reasonConfigFile)
		b.joinedOption("--out-dir", r.Scratch.OutDir, "OUT_DIR", reasonOutDir)
		return b.invocation(r.Image.ApalacheLauncher, afterSubcommand(r.Args, b.toolArgs)), nil
	case TLAPS:
		b.flag("--strict", reasonStrict)
		return b.invocation(r.Image.Tlapm, slices.Concat(b.toolArgs, r.Args)), nil
	case Quint:
		if err := refusedQuint(r.Args); err != nil {
			return Invocation{}, err
		}
		b.environment("QUINT_HOME", r.Image.QuintHome, reasonQuintHome)
		var server *Server
		// The tools report builds with no arguments and names every default.
		if NeedsServer(r.Verifier, r.Args) || r.Args == nil {
			before := len(b.toolArgs)
			b.joinedOption("--server-endpoint", "localhost:"+r.ServerPort, "", reasonServer)
			if len(b.toolArgs) > before {
				server = &Server{Path: r.Image.QuintApalacheLauncher, Args: []string{"server", "--port=" + r.ServerPort}, Port: r.ServerPort}
			}
		}
		inv := b.invocation(r.Image.Quint, afterSubcommand(r.Args, b.toolArgs))
		inv.Server = server
		return inv, nil
	}
	return Invocation{}, fmt.Errorf("%q names no verifier", r.Verifier)
}

type builder struct {
	r        Request
	jvmArgs  []string
	jvmExtra []string
	cpExtra  []string
	toolArgs []string
	env      []string
	injected []InjectedDefault
}

func (b *builder) inject(option, value, reason string) {
	b.injected = append(b.injected, InjectedDefault{Option: option, Value: value, Reason: reason})
}

func (b *builder) jvmProperty(name, value, reason string) {
	option := "-D" + name
	for _, a := range b.jvmArgs {
		if a == option || strings.HasPrefix(a, option+"=") {
			return
		}
	}
	b.jvmExtra = append(b.jvmExtra, option+"="+value)
	b.inject(option, value, reason)
}

func (b *builder) libraryPath() {
	if dir := b.r.Image.LibraryPath[b.r.Verifier]; dir != "" {
		b.jvmProperty("TLA-Library", dir, reasonLibraryPath)
	}
}

func (b *builder) classpath(entry, reason string) {
	b.cpExtra = append(b.cpExtra, entry)
	b.inject("-cp", entry, reason)
}

// flag adds a switch unless the caller gives it or another spelling of the
// same setting.
func (b *builder) flag(option, reason string, sameSetting ...string) {
	for _, a := range b.r.Args {
		if a == option || slices.Contains(sameSetting, a) {
			return
		}
	}
	b.toolArgs = append(b.toolArgs, option)
	b.inject(option, "", reason)
}

func (b *builder) separateOption(option, value, reason string) {
	if slices.Contains(b.r.Args, option) {
		return
	}
	b.toolArgs = append(b.toolArgs, option, value)
	b.inject(option, value, reason)
}

// joinedOption adds `--option=value` unless the caller gives the option, in
// either spelling, or sets the variable the tool reads in its place.
func (b *builder) joinedOption(option, value, variable, reason string) {
	for _, a := range b.r.Args {
		if a == option || strings.HasPrefix(a, option+"=") {
			return
		}
	}
	if b.r.Getenv(variable) != "" {
		return
	}
	b.toolArgs = append(b.toolArgs, option+"="+value)
	b.inject(option, value, reason)
}

func (b *builder) environment(name, value, reason string) {
	if b.r.Getenv(name) != "" {
		return
	}
	b.env = append(b.env, name+"="+value)
	b.inject(name, value, reason)
}

func (b *builder) java(mainClass string) Invocation {
	classpath := strings.Join(slices.Concat([]string{b.r.Image.Tla2tools}, b.cpExtra), ":")
	args := slices.Concat(b.jvmArgs, b.jvmExtra, []string{"-cp", classpath, mainClass}, b.toolArgs, b.r.Args)
	return b.invocation(b.r.Image.Java, args)
}

func (b *builder) invocation(path string, args []string) Invocation {
	return Invocation{
		Verifier:   b.r.Verifier,
		CallerArgs: b.r.Args,
		Injected:   b.injected,
		Path:       path,
		Args:       args,
		Env:        b.env,
	}
}

// NeedsServer says whether the command reaches the Apalache server daidalos
// starts: Quint's compile and verify.
func NeedsServer(v Verifier, args []string) bool {
	return v == Quint && (quintCommand(args, "compile") || quintCommand(args, "verify"))
}

// quintCommand says whether any argument is the subcommand. Quint takes
// options before its subcommand as well as after, and an option's value may
// be the next argument, so no position is assumed; an argument that only
// spells the subcommand's name, a module called verify say, counts too.
func quintCommand(args []string, sub string) bool {
	return slices.Contains(args, sub)
}

// refusedQuint refuses what D-078 rules out: a temporal property checked by
// Apalache, before which Quint asks on its standard input and, with that at
// end of file, exits 0 having checked nothing; and Quint's own TLC back end,
// which runs a TLC of no identifiable build with deadlock checking off.
// Either is refused in any form and wherever it stands.
func refusedQuint(args []string) error {
	verify := quintCommand(args, "verify")
	for i, a := range args {
		name, value, joined := strings.Cut(a, "=")
		if !joined && i+1 < len(args) {
			value = args[i+1]
		}
		switch {
		case name == "--backend" && value == "tlc":
			return &QuintRefusedError{Reason: "Quint's TLC back end is not used; compile the model with quint compile --target tlaplus, commit the module and check it with tlc (D-078)"}
		case name == "--temporal" && verify:
			return &QuintRefusedError{Reason: "a temporal property is never checked with Apalache (D-078); compile the model with quint compile --target tlaplus --temporal and check the module with tlc"}
		}
	}
	return nil
}

// afterSubcommand places Apalache's general options after its subcommand,
// where every subcommand accepts them; `version` refuses them before it.
func afterSubcommand(args, options []string) []string {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return slices.Concat(args[:1], options, args[1:])
	}
	return slices.Concat(options, args)
}
