// Command smoke is the release's smoke suite (WS-00026): against one
// platform's image, with the network disabled, it calls every verifier once,
// validates the template and runs its full judged run twice under two CPUs,
// timing the first against the budget and comparing the two records, checks
// that a directory owned by a non-root user is left clean and owned by that
// user, and runs every mutation fixture as a judged check, none of which may
// pass. Its compare command compares the template's records of the two
// platforms. Each command writes its results as JSON for the release to
// attach, and exits 1 when anything does not hold.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/smokeresults"
)

type cli struct {
	Run     runCmd     `cmd:"" help:"Run the smoke suite against one platform's image."`
	Compare compareCmd `cmd:"" help:"Compare the template's run records of the two platforms, which may differ only in the platform field (SC-00045)."`
}

type runCmd struct {
	Image          string `required:"" help:"The image to test, already loaded into Docker."`
	Platform       string `default:"linux/amd64" help:"The image's platform."`
	Fixtures       string `default:"fixtures" type:"existingdir" help:"The fixtures directory, whose mutation suite is run as judged checks."`
	Results        string `placeholder:"DIR" help:"The directory that receives ${results_file} and ${record_file}; a new temporary directory when not given."`
	BudgetSeconds  int    `default:"120" help:"The wall time validation and the template's full judged run may take together under --cpus 2 (REQ-00034)."`
	OwnedDirectory string `default:"auto" enum:"auto,bind,volume" help:"How the directory owned by a non-root user is made: a host directory bound into the container, which shows Linux ownership on a Linux host, or a named volume, which keeps it inside Docker Desktop's VM; auto binds on Linux and uses a volume elsewhere."`
}

func (c *runCmd) Run(ctx context.Context) error {
	if c.BudgetSeconds <= 0 {
		return fmt.Errorf("--budget-seconds must be positive, not %d", c.BudgetSeconds)
	}
	results, err := resultsDir(c.Results)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "daidalos-smoke-")
	if err != nil {
		return fmt.Errorf("creating the work directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(work); err != nil {
			fmt.Fprintf(os.Stderr, "smoke: the work directory %s was not removed: %v\n", work, err)
		}
	}()
	s := &suite{
		docker:    docker{image: c.Image, platform: c.Platform},
		fixtures:  c.Fixtures,
		work:      work,
		budget:    time.Duration(c.BudgetSeconds) * time.Second,
		ownedMode: chooseMode(c.OwnedDirectory, runtime.GOOS),
		log:       os.Stderr,
	}
	r, err := s.run(ctx)
	if err != nil {
		return err
	}
	if err := writeJSON(results, smokeresults.ResultsFile, r); err != nil {
		return err
	}
	if s.firstRecord != nil {
		if err := writeFile(results, smokeresults.RecordFile, s.firstRecord); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "smoke: the results are in %s\n", results)
	if !r.Succeeded {
		return fmt.Errorf("the smoke suite found %d problems; they are listed above and in %s", len(r.Problems), smokeresults.ResultsFile)
	}
	return nil
}

func resultsDir(dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	dir, err := os.MkdirTemp("", "daidalos-smoke-results-")
	if err != nil {
		return "", fmt.Errorf("creating the results directory: %w", err)
	}
	return dir, nil
}

type compareCmd struct {
	Amd64   string `required:"" name:"amd64" type:"existingfile" help:"The template's run record of the linux/amd64 image."`
	Arm64   string `required:"" name:"arm64" type:"existingfile" help:"The template's run record of the linux/arm64 image."`
	Results string `placeholder:"DIR" help:"The directory that receives ${comparison_file}."`
}

func (c *compareCmd) Run() error {
	amd64, err := os.ReadFile(c.Amd64)
	if err != nil {
		return fmt.Errorf("reading the linux/amd64 record: %w", err)
	}
	arm64, err := os.ReadFile(c.Arm64)
	if err != nil {
		return fmt.Errorf("reading the linux/arm64 record: %w", err)
	}
	comparison, err := comparePlatforms(amd64, arm64)
	if err != nil {
		return err
	}
	if c.Results != "" {
		if err := writeJSON(c.Results, smokeresults.ComparisonFile, comparison); err != nil {
			return err
		}
	}
	if !comparison.IdenticalExceptPlatform {
		for _, d := range comparison.Differences {
			fmt.Fprintln(os.Stderr, "smoke: "+d)
		}
		return errors.New("the template's records of the two platforms differ in more than the platform field (SC-00045)")
	}
	fmt.Println("The template's records of linux/amd64 and linux/arm64 are identical except for the platform field.")
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var c cli
	k := kong.Parse(&c,
		kong.Name("smoke"),
		kong.Description("The release's smoke suite: run it against each platform's image, then compare the two platforms' records."),
		kong.UsageOnError(),
		kong.Vars{
			"results_file":    smokeresults.ResultsFile,
			"record_file":     smokeresults.RecordFile,
			"comparison_file": smokeresults.ComparisonFile,
		},
		kong.BindTo(ctx, (*context.Context)(nil)))
	k.FatalIfErrorf(k.Run())
}
