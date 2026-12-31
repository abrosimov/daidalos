// Command daidalos is the image's entrypoint: its first argument names a
// verifier, which runs on the working directory with the caller's arguments
// and the documented defaults, or asks for the tools report, the validation,
// the listing or the judged run of the model in the working directory.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/selection"
	"github.com/abrosimov/daidalos/internal/toolsreport"
	"github.com/abrosimov/daidalos/internal/validation"
)

// imageVersion is set by the image build with -ldflags -X.
var imageVersion string

type cli struct {
	Sany     verifierCmd `cmd:"" passthrough:"" help:"Parse a module with SANY."`
	Tlc      verifierCmd `cmd:"" passthrough:"" help:"Check or simulate a model with TLC."`
	Pcal     verifierCmd `cmd:"" passthrough:"" help:"Translate a module's PlusCal algorithm in place."`
	Apalache verifierCmd `cmd:"" passthrough:"" help:"Run Apalache: typecheck, check, simulate or test."`
	Tlapm    verifierCmd `cmd:"" passthrough:"" help:"Check a module's proofs with TLAPS."`
	Quint    verifierCmd `cmd:"" passthrough:"" help:"Run Quint: typecheck, test, run, verify or compile. compile and verify reach an Apalache server the entrypoint starts; verify --temporal and --backend tlc are refused with 64."`
	Tools    toolsCmd    `cmd:"" help:"Report every pinned tool and library, the image's version and platform, and the defaults each verifier adds."`
	Validate validateCmd `cmd:"" help:"Validate the model in the working directory: daidalos.jsonc (manifest.txtpb in a unit without one), the configurations and modules it names, the directory against it, its module references and its links, reporting every finding. A key the manifest's newer revision may define is ignored with a warning on stderr, which does not change the exit status. Every module is parsed with SANY under .build/; nothing else is written."`
	List     listCmd     `cmd:"" help:"List the checks the manifest declares, in manifest order, each with its id, tool, mode, expected outcome, violated property, kind and claim, under a line naming the model's status. The model is validated first, as validate does, and an invalid one exits 67 with its findings. Several patterns list every check any of them matches; a pattern that matches no check exits 64."`
	Template templateCmd `cmd:"" help:"Copy the image's template model directory into the working directory, or into the directory given, and print the files written. The files belong to the working directory's owner. A target that already holds a file the template would write is refused with 68 and left unchanged; a directory outside the mount is refused with 64."`
	Check    checkCmd    `cmd:"" help:"Run the checks the patterns select and judge each against its declared outcome: pass, fail, or inconclusive when its timeout stops it. The model is validated first, as validate does, and an invalid one exits 67 with its findings and runs nothing. The model's modules, configurations and source dependencies are copied once under .build/, every check runs on that copy with its declared tool, mode and options, and the run record is written as protobuf JSON, the message daidalos.evidence.v0.RunRecord, to .build/run-record.json. A check that expects a violation and whose outcome matched passes only when counterexamples/<check id>.json holds the same counterexample, compared structurally, and its trace is the one the tool's own document beside it gives; --update-kept rewrites both files from this run instead. A check that expects a holding outcome and is violated fails, and its trace is written there in the same two files, which validation reports as an orphan until the check expects that violation as a finding or the files are deleted. The run exits 69, judged run failed, when any selected check is not pass or a pattern selects no check."`
}

type toolsCmd struct {
	JSON bool `name:"json" help:"Write the report as protobuf JSON, the message daidalos.tools.v0.ToolsReport."`
}

type reportTools func() (*toolsv0.ToolsReport, error)

func (c *toolsCmd) Run(kctx *kong.Context, report reportTools) error {
	r, err := report()
	if err != nil {
		return err
	}
	if c.JSON {
		return toolsreport.WriteJSON(kctx.Stdout, r)
	}
	return toolsreport.WriteText(kctx.Stdout, r)
}

type validateCmd struct{}

// validateDirectory validates the working directory and returns its manifest
// when there is no finding, with how the manifest was read either way.
type validateDirectory func() (validation.Validated, error)

func (c *validateCmd) Run(kctx *kong.Context, validate validateDirectory) error {
	v, err := validate()
	if err != nil {
		return err
	}
	if err := validation.WriteWarnings(kctx.Stderr, v.Reading.Warnings); err != nil {
		return err
	}
	if len(v.Findings) == 0 {
		return nil
	}
	return refuseInvalid(kctx, v.Reading.File, v.Findings)
}

// refuseInvalid reports the findings of the manifest read from file.
func refuseInvalid(kctx *kong.Context, file string, findings []validation.Finding) error {
	if err := validation.WriteReport(kctx.Stdout, findings); err != nil {
		return fmt.Errorf("writing the validation report: %w", err)
	}
	noun := "findings"
	if len(findings) == 1 {
		noun = "finding"
	}
	return &execution.RefusedError{Code: execution.ExitInvalidManifest,
		Err: fmt.Errorf("%s is invalid: %d %s", file, len(findings), noun)}
}

type verifierCmd struct {
	Args []string `arg:"" optional:"" help:"The tool's own arguments, passed to it unchanged."`
}

// runVerifier starts a verifier and returns the container's exit status.
type runVerifier func(v execution.Verifier, args []string) (int, error)

type toolExited int

func (e toolExited) Error() string {
	return fmt.Sprintf("the tool exited with status %d", int(e))
}

func (c *verifierCmd) Run(kctx *kong.Context, run runVerifier) error {
	v, err := execution.ParseVerifier(kctx.Selected().Name)
	if err != nil {
		return err
	}
	code, err := run(v, c.Args)
	if err != nil {
		return err
	}
	if code != 0 {
		return toolExited(code)
	}
	return nil
}

func description() string {
	var codes strings.Builder
	for _, c := range execution.EntrypointExitCodes {
		fmt.Fprintf(&codes, "    %d  %s: %s\n", c.Code, c.Name, c.Meaning)
	}
	return `Run a bundled verifier on the working directory. Every argument after the
verifier's name goes to the tool unchanged; the entrypoint adds only the
documented defaults, each of which yields to the same option given by the
caller. ` + execution.JVMArgsVariable + ` sets the JVM heap and options of every Java tool,
for example -e ` + execution.JVMArgsVariable + `=-Xmx4g.

Started as root on a working directory another user owns, the entrypoint
runs every tool as that user. Every tool gets HOME, ISABELLE_HOME_USER and
its temporary files under ` + execution.ScratchDir + `/ in the working directory, or under a
temporary directory outside it when the mount is read-only.

Exit status: the tool's own, or 128 plus the signal number when a signal
ended it. The entrypoint's own outcomes use these codes, which no bundled
tool, the JVM launcher or the container runtime uses:

` + codes.String()
}

func main() {
	signals := make(chan os.Signal, 8)
	signal.Notify(signals, execution.ForwardedSignals...)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func(v execution.Verifier, args []string) (int, error) {
		return runInWorkingDirectory(v, args, signals)
	}, reportImageTools, func() (validation.Validated, error) {
		return validateWorkingDirectory(signals)
	}, copyTemplateInto, func(patterns []selection.Pattern, record string, updateKept bool) (judgedRun, error) {
		return judgeWorkingDirectory(patterns, record, updateKept, signals)
	}))
}

func reportImageTools() (*toolsv0.ToolsReport, error) {
	platform, err := pins.ParsePlatform(imagePlatform())
	if err != nil {
		return nil, err
	}
	return toolsreport.Load(layout.Root, platform, imageVersion)
}

func imagePlatform() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}

func runInWorkingDirectory(v execution.Verifier, args []string, signals <-chan os.Signal) (int, error) {
	wd, err := os.Getwd()
	if err != nil {
		return 0, fmt.Errorf("reading the working directory: %w", err)
	}
	if err := execution.BecomeOwnerOf(wd); err != nil {
		return 0, err
	}
	runner := &execution.Runner{
		Root:     layout.Root,
		Platform: imagePlatform(),
		WorkDir:  wd,
		Environ:  os.Environ(),
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		Signals:  signals,
	}
	return runner.Run(v, args)
}

// run returns the exit status: the tool's, or one of the entrypoint's own.
// It prints the usage only for a usage error, and nothing when a tool ran.
func run(args []string, stdout, stderr io.Writer, start runVerifier, report reportTools, validate validateDirectory, copyTo copyTemplate, judge judgeChecks) int {
	var c cli
	helpExit := -1
	parser, err := kong.New(&c,
		kong.Name("daidalos"),
		kong.Description(description()),
		kong.Writers(stdout, stderr),
		kong.Exit(func(code int) { helpExit = code }),
		kong.Bind(start, report, validate, copyTo, judge))
	if err != nil {
		printError(stderr, err)
		return int(execution.ExitRunFailed)
	}
	kctx, err := parser.Parse(args)
	if helpExit >= 0 {
		return helpExit
	}
	if err != nil {
		var parseErr *kong.ParseError
		if errors.As(err, &parseErr) {
			_ = parseErr.Context.PrintUsage(false)
			_, _ = fmt.Fprintln(stdout)
		}
		printError(stderr, err)
		return int(execution.ExitUsage)
	}
	err = kctx.Run()
	var exited toolExited
	if errors.As(err, &exited) {
		return int(exited)
	}
	if err != nil {
		printError(stderr, err)
		return int(execution.ExitCodeOf(err))
	}
	return 0
}

func printError(stderr io.Writer, err error) {
	_, _ = fmt.Fprintf(stderr, "daidalos: error: %v\n", err)
}
