// Command capture runs the fixtures under fixtures/ through the image's
// pass-through and writes what each tool printed, exited with and left
// behind, then the fixture index. Run it from the repository root:
//
//	go run ./fixtures/capture run [fixture ...]   capture all fixtures or the ones named, then write the index
//	go run ./fixtures/capture index               write the index from the captures already present
//
// Either exits 1 when a capture does not match its fixture.json or the
// comparison's evidence, after writing the index that lists the problems.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "capture:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "fixtures", "the fixtures directory")
	image := fs.String("image", "daidalos:dev", "the image to capture from")
	platform := fs.String("platform", "linux/amd64", "the image's platform")
	workRoot := fs.String("work-root", os.TempDir(), "where each run's copy of its model is made; Docker must be able to mount it")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch fs.Arg(0) {
	case "run":
		img, err := inspectImage(ctx, *image, *platform)
		if err != nil {
			return err
		}
		if err := captureAll(ctx, *root, img, *workRoot, fs.Args()[1:], stdout); err != nil {
			return err
		}
	case "index":
	default:
		return errors.New("usage: capture [flags] run [fixture ...] | index")
	}
	return writeIndex(*root, stdout)
}

func inspectImage(ctx context.Context, name, platform string) (Image, error) {
	out, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format",
		`{{.Id}} {{index .Config.Labels "org.opencontainers.image.revision"}}`, name).Output()
	if err != nil {
		return Image{}, fmt.Errorf("docker image inspect %s: %w", name, err)
	}
	id, revision, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	return Image{Name: name, ID: id, Platform: platform, Revision: strings.TrimSpace(revision)}, nil
}

func captureAll(ctx context.Context, root string, img Image, workRoot string, only []string, stdout io.Writer) error {
	fixtures, err := loadFixtures(root)
	if err != nil {
		return err
	}
	for _, id := range only {
		if !slices.ContainsFunc(fixtures, func(f Fixture) bool { return f.ID == id }) {
			return fmt.Errorf("no fixture %q under %s", id, root)
		}
	}
	tools, err := exec.CommandContext(ctx, "docker", "run", "--rm", "--platform", img.Platform, "--network", "none",
		img.Name, "tools", "--json").Output()
	if err != nil {
		return fmt.Errorf("tools --json: %w", err)
	}
	if err := os.WriteFile(filepath.Join(root, toolsFileOf(img.ID)), tools, 0o644); err != nil {
		return err
	}
	if err := listImage(root, img); err != nil {
		return err
	}
	workRoot, err = filepath.EvalSymlinks(workRoot)
	if err != nil {
		return err
	}
	c := Capturer{Image: img, WorkRoot: workRoot, Command: exec.CommandContext, Now: time.Now}
	for _, f := range fixtures {
		if len(only) > 0 && !slices.Contains(only, f.ID) {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "capturing %s (%d runs)\n", f.ID, len(f.Runs))
		if err := c.CaptureFixture(ctx, f); err != nil {
			return err
		}
	}
	return nil
}

// listImage adds the image to image.json, or replaces its entry there. An
// image no capture comes from any more stays listed until it is removed by
// hand, with its tools report; the index names it as a problem.
func listImage(root string, img Image) error {
	file := filepath.Join(root, imageFile)
	var entries []ImageEntry
	data, err := os.ReadFile(file)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := decodeStrict(data, &entries); err != nil {
			return fmt.Errorf("%s: %w", imageFile, err)
		}
	}
	entry := ImageEntry{Image: img, Tools: toolsFileOf(img.ID)}
	if i := slices.IndexFunc(entries, func(e ImageEntry) bool { return e.ID == img.ID }); i >= 0 {
		entries[i] = entry
	} else {
		entries = append(entries, entry)
	}
	return writeJSON(file, entries)
}

func writeIndex(root string, stdout io.Writer) error {
	ix, err := buildIndex(root)
	if err != nil {
		return err
	}
	file := filepath.Join(root, indexFile)
	if err := os.WriteFile(file, []byte(ix.render()), 0o644); err != nil {
		return err
	}
	for _, p := range ix.problems {
		_, _ = fmt.Fprintln(stdout, "problem:", p)
	}
	if len(ix.problems) > 0 {
		return fmt.Errorf("%d problems; see %s", len(ix.problems), file)
	}
	return nil
}
