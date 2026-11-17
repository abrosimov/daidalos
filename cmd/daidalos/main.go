// Command daidalos is the image's entrypoint: its first argument names a
// verifier, which runs on the working directory with the caller's arguments
// and the documented defaults.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
)

type cli struct {
	Sany     verifierCmd `cmd:"" passthrough:"" help:"Parse a module with SANY."`
	Tlc      verifierCmd `cmd:"" passthrough:"" help:"Check or simulate a model with TLC."`
	Pcal     verifierCmd `cmd:"" passthrough:"" help:"Translate a module's PlusCal algorithm in place."`
	Apalache verifierCmd `cmd:"" passthrough:"" help:"Run Apalache: typecheck, check, simulate or test."`
	Tlapm    verifierCmd `cmd:"" passthrough:"" help:"Check a module's proofs with TLAPS."`
}

type verifierCmd struct {
	Args []string `arg:"" optional:"" help:"The tool's own arguments, passed to it unchanged."`
}

type toolExited int

func (e toolExited) Error() string {
	return fmt.Sprintf("the tool exited with status %d", int(e))
}

func (c *verifierCmd) Run(kctx *kong.Context, runner *execution.Runner) error {
	v, err := execution.ParseVerifier(kctx.Selected().Name)
	if err != nil {
		return err
	}
	code, err := runner.Run(v, c.Args)
	if err != nil {
		return err
	}
	if code != 0 {
		return toolExited(code)
	}
	return nil
}

const description = `Run a bundled verifier on the working directory. Every argument after the
verifier's name goes to the tool unchanged; the entrypoint adds only the
documented defaults, each of which yields to the same option given by the
caller. ` + execution.JVMArgsVariable + ` sets the JVM heap and options of every Java tool,
for example -e ` + execution.JVMArgsVariable + `=-Xmx4g.`

func main() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daidalos: error: reading the working directory: %v\n", err)
		os.Exit(1)
	}
	runner := &execution.Runner{
		Root:     layout.Root,
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
		WorkDir:  wd,
		Environ:  os.Environ(),
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
	}
	var c cli
	k := kong.Parse(&c,
		kong.Name("daidalos"),
		kong.Description(description),
		kong.UsageOnError(),
		kong.Bind(runner))
	err = k.Run()
	var exited toolExited
	if errors.As(err, &exited) {
		os.Exit(int(exited))
	}
	k.FatalIfErrorf(err)
}
