// Command supply is the Go step of the image build: it installs the pinned
// artefacts after verifying each against its sha256, and records the facts the
// first build must establish about tlapm, and assembles the licence directory
// from the pins. Its mirror command prepares the upload of the pinned
// artefacts to the mirror release; its build-args command gives the image
// build the base image, version and labels the pins determine.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/registry"
	"github.com/abrosimov/daidalos/internal/supply"
)

type cli struct {
	Install         installCmd         `cmd:"" help:"Download every artefact the pins file names for one platform, verify each against its sha256 and install it under the destination, one directory per pin."`
	CheckTlapm      checkTlapmCmd      `cmd:"" name:"check-tlapm" help:"Refuse a tlapm that does not accept --strict."`
	ObserveIsabelle observeIsabelleCmd `cmd:"" name:"observe-isabelle" help:"Print what the installed tlapm's Isabelle-install contains."`
	LibraryPath     libraryPathCmd     `cmd:"" name:"library-path" help:"Write, for each tool whose module lookup takes a library path, a directory of exactly the registry modules that tool resolves."`
	Mirror          mirrorCmd          `cmd:"" help:"Gather every artefact of every platform the pins file names, verified against its sha256, into one directory with a manifest, and print the gh command that uploads them to the mirror release."`
	Licences        licencesCmd        `cmd:"" help:"Copy every pin's and every component's licence texts into the licence directory of the installed pins."`
	BuildArgs       buildArgsCmd       `cmd:"" name:"build-args" help:"Print, shell-quoted, the arguments docker buildx build takes from the pins for one platform: the base image by digest, the image version and the labels."`
}

type licencesCmd struct {
	Pins       string `required:"" type:"existingfile" help:"The pins file."`
	Dest       string `required:"" type:"existingdir" help:"The directory the pins were installed into; the licence directory is created inside it."`
	Repository string `required:"" type:"existingdir" help:"The licence texts this repository keeps for parts that ship none (toolchain/licences)."`
}

func (c *licencesCmd) Run() error {
	set, err := pins.Load(c.Pins)
	if err != nil {
		return err
	}
	return supply.LicenceAssembler{Dest: c.Dest, Repository: c.Repository, Log: os.Stderr}.Assemble(set)
}

type buildArgsCmd struct {
	Pins     string `required:"" type:"existingfile" help:"The pins file."`
	Platform string `required:"" help:"The platform to build, as linux/amd64."`
	Version  string `default:"0.1.0-dev" help:"The image's version; a development version until a published tag, the first of which is 0.1.0 (D-045)."`
	Revision string `required:"" help:"The full commit the image is built from."`
}

func (c *buildArgsCmd) Run() error {
	set, err := pins.Load(c.Pins)
	if err != nil {
		return err
	}
	platform, err := pins.ParsePlatform(c.Platform)
	if err != nil {
		return err
	}
	args, err := supply.BuildArgs(set, platform, c.Version, c.Revision)
	if err != nil {
		return err
	}
	if _, err := fmt.Println(supply.ShellWords(args)); err != nil {
		return fmt.Errorf("printing the build arguments: %w", err)
	}
	return nil
}

type mirrorCmd struct {
	Pins    string        `required:"" type:"existingfile" help:"The pins file."`
	Dest    string        `required:"" help:"The directory that receives the verified files, under their upstream file names, and the manifest."`
	From    string        `type:"existingdir" help:"Read the artefacts from this directory, where an earlier run left them under their file names, instead of downloading them from upstream."`
	Timeout time.Duration `default:"30m" help:"Time limit for the download of one artefact."`
}

func (c *mirrorCmd) Run(ctx context.Context) error {
	set, err := pins.Load(c.Pins)
	if err != nil {
		return err
	}
	dest, err := filepath.Abs(c.Dest)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", c.Dest, err)
	}
	p := supply.MirrorPreparer{
		Client: &http.Client{Timeout: c.Timeout},
		Dest:   dest,
		From:   c.From,
		Log:    os.Stderr,
	}
	releases, err := p.Prepare(ctx, set)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(os.Stderr, "MirrorPrepared manifest %s; upload with:\n", filepath.Join(dest, supply.MirrorManifest)); err != nil {
		return fmt.Errorf("writing the log: %w", err)
	}
	for _, r := range releases {
		if _, err := fmt.Println(r.UploadCommand(dest)); err != nil {
			return fmt.Errorf("printing the upload command: %w", err)
		}
	}
	return nil
}

type libraryPathCmd struct {
	Registry string `required:"" type:"existingfile" help:"The registry file."`
	Dest     string `required:"" type:"existingdir" help:"The directory the pins were installed into."`
}

func (c *libraryPathCmd) Run() error {
	reg, err := registry.Load(c.Registry)
	if err != nil {
		return err
	}
	return supply.BuildLibraryPaths(c.Dest, reg, os.Stderr)
}

type installCmd struct {
	Pins     string        `required:"" type:"existingfile" help:"The pins file."`
	Platform string        `required:"" help:"The platform to install, as linux/amd64."`
	Dest     string        `required:"" help:"The directory that receives one directory per pin."`
	Timeout  time.Duration `default:"30m" help:"Time limit for the download of one artefact."`
}

func (c *installCmd) Run(ctx context.Context) error {
	set, err := pins.Load(c.Pins)
	if err != nil {
		return err
	}
	platform, err := pins.ParsePlatform(c.Platform)
	if err != nil {
		return err
	}
	in := supply.Installer{
		Client: &http.Client{Timeout: c.Timeout},
		Dest:   c.Dest,
		Log:    os.Stderr,
	}
	return in.Install(ctx, set, platform)
}

type checkTlapmCmd struct {
	Tlapm   string        `default:"tlapm" help:"The tlapm executable."`
	Timeout time.Duration `default:"5m" help:"Time limit for tlapm to answer."`
}

func (c *checkTlapmCmd) Run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	return supply.CheckTlapmStrict(ctx, c.Tlapm, os.Stderr)
}

type observeIsabelleCmd struct {
	Pins      string `required:"" type:"existingfile" help:"The pins file."`
	Dest      string `required:"" type:"existingdir" help:"The directory the pins were installed into."`
	Pin       string `default:"tlapm" help:"The pin whose artefact bundles Isabelle."`
	Component string `default:"isabelle" help:"The component of that pin that is the Isabelle-install."`
}

func (c *observeIsabelleCmd) Run() error {
	set, err := pins.Load(c.Pins)
	if err != nil {
		return err
	}
	pin, err := pins.Find(set, c.Pin)
	if err != nil {
		return err
	}
	for _, comp := range pin.GetComponent() {
		if comp.GetName() != c.Component {
			continue
		}
		obs, err := supply.ObserveIsabelle(filepath.Join(c.Dest, pin.GetName(), filepath.FromSlash(comp.GetPath())))
		if err != nil {
			return err
		}
		return obs.Print(os.Stderr)
	}
	return fmt.Errorf("pin %q has no component %q", c.Pin, c.Component)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var c cli
	k := kong.Parse(&c,
		kong.Name("supply"),
		kong.Description("The Go step of the image build: install the pinned artefacts, verified by sha256."),
		kong.UsageOnError(),
		kong.BindTo(ctx, (*context.Context)(nil)))
	k.FatalIfErrorf(k.Run())
}
