// Command checkpins refuses a pins.env that does not parse. With -online it
// also holds every value a publisher states for the pins Renovate moves — the
// artefacts' sha256, the release commits, the base image's platform
// manifests — to that publisher; with -online -write it first rewrites them
// to what the publisher states, which is how a Renovate update is completed.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/abrosimov/daidalos/internal/checkpins"
	"github.com/abrosimov/daidalos/internal/pins"
)

// runTimeout bounds every request to the publishers together.
const runTimeout = 5 * time.Minute

var errStale = errors.New(pins.FileName + " differs from what the publishers state")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "checkpins: "+err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, errOut io.Writer) error {
	flags := flag.NewFlagSet("checkpins", flag.ContinueOnError)
	flags.SetOutput(errOut)
	root := flags.String("root", ".", "the repository root, which holds "+pins.FileName)
	online := flags.Bool("online", false, "also hold the values a publisher states to that publisher; needs the network")
	write := flags.Bool("write", false, "first rewrite those values to what the publishers state; requires -online")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *write && !*online {
		return errors.New("-write requires -online")
	}
	cfg := checkpins.Config{Root: *root, Online: *online, Write: *write, Today: time.Now().UTC().Format(time.DateOnly)}
	if *online {
		cfg.Source = checkpins.NewHTTPSource(os.Getenv("GITHUB_TOKEN"))
	}
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	result, err := checkpins.Run(ctx, cfg)
	if err != nil {
		return err
	}
	return report(out, errOut, result, *online)
}

func report(out, errOut io.Writer, result *checkpins.Result, online bool) error {
	for _, key := range result.Rewritten {
		if _, err := fmt.Fprintf(out, "checkpins: rewrote %s\n", key); err != nil {
			return fmt.Errorf("writing the report: %w", err)
		}
	}
	for _, finding := range result.Findings {
		if _, err := fmt.Fprintf(errOut, "checkpins: %s\n", finding); err != nil {
			return fmt.Errorf("writing the report: %w", err)
		}
	}
	summary := fmt.Sprintf("checkpins: %s names %d pins", pins.FileName, result.Pins)
	if online {
		summary += fmt.Sprintf("; %d values held to their publishers", result.Held)
	}
	if len(result.ByHand) > 0 {
		summary += "; moved by hand: " + strings.Join(result.ByHand, ", ")
	}
	if _, err := fmt.Fprintln(out, summary); err != nil {
		return fmt.Errorf("writing the report: %w", err)
	}
	if len(result.Findings) > 0 {
		return fmt.Errorf("%w: %d finding(s) above", errStale, len(result.Findings))
	}
	return nil
}
