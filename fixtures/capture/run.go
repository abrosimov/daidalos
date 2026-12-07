package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const (
	stdoutFile = "stdout.txt"
	stderrFile = "stderr.txt"
	recordFile = "run.json"
	filesDir   = "files"
	mountPoint = "/work"
	// A file a tool writes beyond this size is listed in the record, not copied.
	maxCopied = 4 << 20
	// stopGrace is what docker stop waits after SIGTERM before SIGKILL.
	stopGrace = 10
)

// notCopied are the scratch trees whose content no reader needs: the tools'
// homes and temporary files, TLC's fingerprint sets and tlapm's cache. They
// are still listed in the record.
var notCopied = []string{".build/home/", ".build/tmp/", ".build/states/", "states/", ".tlacache/"}

// apalacheRun matches Apalache's per-run output directory,
// <out-dir>/<Module>.tla/<timestamp>_<random>/, whose name changes on every run.
var apalacheRun = regexp.MustCompile(`^(.*apalache-out)/[^/]+\.tla/\d{4}-\d\d-\d\dT\d\d-\d\d-\d\d_\d+/(.+)$`)

type Image struct {
	Name     string `json:"image"`
	ID       string `json:"image_id"`
	Platform string `json:"platform"`
	// Revision is the image's org.opencontainers.image.revision label: the
	// commit it was built from.
	Revision string `json:"revision,omitempty"`
}

// Record is captured/<run>/run.json: how the run was started and what it
// left behind, beside its stdout.txt and stderr.txt.
type Record struct {
	Fixture             string       `json:"fixture"`
	Run                 string       `json:"run"`
	Image               Image        `json:"image"`
	Docker              []string     `json:"docker"`
	Started             string       `json:"started"`
	WallSeconds         float64      `json:"wall_seconds"`
	Exit                int          `json:"exit"`
	TimedOut            bool         `json:"timed_out"`
	StoppedAfterSeconds int          `json:"stopped_after_seconds,omitempty"`
	ChangedInputs       []string     `json:"changed_inputs"`
	RemovedInputs       []string     `json:"removed_inputs"`
	Copied              []FileRecord `json:"copied"`
	NotCopied           []FileRecord `json:"not_copied"`
}

// FileRecord is one file the run left in its working directory. Path is
// relative to the working directory; Copy, when set, is its path under the
// run's files/ directory.
type FileRecord struct {
	Path   string `json:"path"`
	Copy   string `json:"copy,omitempty"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type commandRunner func(ctx context.Context, name string, args ...string) *exec.Cmd

type Capturer struct {
	Image    Image
	WorkRoot string
	Command  commandRunner
	Now      func() time.Time
}

func dockerArgs(img Image, container, workDir string, r Run) []string {
	args := []string{"run", "--rm", "--name", container, "--platform", img.Platform, "--network", "none",
		"-v", workDir + ":" + mountPoint, "-w", mountPoint}
	if r.Entrypoint != "" {
		args = append(args, "--entrypoint", r.Entrypoint)
	}
	args = append(args, img.Name)
	return append(args, r.Args...)
}

// CaptureFixture runs every run of f on a fresh copy of its model and
// replaces f's captured/ directory with what they produced.
func (c Capturer) CaptureFixture(ctx context.Context, f Fixture) error {
	out := filepath.Join(f.Dir, capturedDir)
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for _, r := range f.Runs {
		if err := c.captureRun(ctx, f, r, filepath.Join(out, r.Name)); err != nil {
			return fmt.Errorf("fixture %s run %s: %w", f.ID, r.Name, err)
		}
	}
	return nil
}

func (c Capturer) captureRun(ctx context.Context, f Fixture, r Run, out string) error {
	work, err := os.MkdirTemp(c.WorkRoot, "daidalos-fixture-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()
	inputs, err := copyModel(f.Dir, work)
	if err != nil {
		return err
	}

	container := "daidalos-fixture-" + f.ID + "-" + r.Name + "-" + randomSuffix()
	args := dockerArgs(c.Image, container, work, r)
	var stdout, stderr bytes.Buffer
	cmd := c.Command(ctx, "docker", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	started := c.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	var timedOut atomic.Bool
	if r.TimeoutSeconds > 0 {
		timer := time.AfterFunc(time.Duration(r.TimeoutSeconds)*time.Second, func() {
			timedOut.Store(true)
			stop := c.Command(ctx, "docker", "stop", "--time", fmt.Sprint(stopGrace), container)
			_ = stop.Run()
		})
		defer timer.Stop()
	}
	exit := 0
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return err
		}
		exit = exitErr.ExitCode()
	}
	wall := c.Now().Sub(started)

	rec := Record{
		Fixture:       f.ID,
		Run:           r.Name,
		Image:         c.Image,
		Docker:        redactWorkDir(args, work),
		Started:       started.UTC().Format(time.RFC3339),
		WallSeconds:   math.Round(wall.Seconds()*10) / 10,
		Exit:          exit,
		TimedOut:      timedOut.Load(),
		ChangedInputs: []string{},
		RemovedInputs: []string{},
		Copied:        []FileRecord{},
		NotCopied:     []FileRecord{},
	}
	if rec.TimedOut {
		rec.StoppedAfterSeconds = r.TimeoutSeconds
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := collect(work, inputs, filepath.Join(out, filesDir), &rec); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, stdoutFile), stdout.Bytes(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, stderrFile), stderr.Bytes(), 0o644); err != nil {
		return err
	}
	return writeJSON(filepath.Join(out, recordFile), rec)
}

// redactWorkDir names the temporary working directory by a placeholder, so
// that the recorded command is the same on every capture.
func redactWorkDir(args []string, work string) []string {
	out := slices.Clone(args)
	for i, a := range out {
		out[i] = strings.ReplaceAll(a, work, "<fixture copy>")
	}
	return out
}

func randomSuffix() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// copyModel copies the fixture's model files into work and returns their
// digests by name.
func copyModel(dir, work string) (map[string]string, error) {
	names, err := modelFiles(dir)
	if err != nil {
		return nil, err
	}
	inputs := map[string]string{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(work, name), data, 0o644); err != nil {
			return nil, err
		}
		inputs[name] = digest(data)
	}
	return inputs, nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// collect copies into files every file the run created or changed in work,
// except the scratch trees of notCopied and files above maxCopied, which it
// only lists. Symbolic links are not followed.
func collect(work string, inputs map[string]string, files string, rec *Record) error {
	present := map[string]bool{}
	copies := map[string]string{}
	err := filepath.WalkDir(work, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(work, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := digest(data)
		present[rel] = true
		if inputSum, isInput := inputs[rel]; isInput {
			if inputSum == sum {
				return nil
			}
			rec.ChangedInputs = append(rec.ChangedInputs, rel)
		}
		fr := FileRecord{Path: rel, Size: int64(len(data)), SHA256: sum}
		if notCopiedPath(rel) || len(data) > maxCopied {
			rec.NotCopied = append(rec.NotCopied, fr)
			return nil
		}
		fr.Copy = copyPath(rel)
		if other, clash := copies[fr.Copy]; clash {
			return fmt.Errorf("%s and %s would both be copied to %s", other, rel, fr.Copy)
		}
		copies[fr.Copy] = rel
		dest := filepath.Join(files, filepath.FromSlash(fr.Copy))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
		rec.Copied = append(rec.Copied, fr)
		return nil
	})
	if err != nil {
		return err
	}
	for name := range inputs {
		if !present[name] {
			rec.RemovedInputs = append(rec.RemovedInputs, name)
		}
	}
	slices.Sort(rec.RemovedInputs)
	return nil
}

func notCopiedPath(rel string) bool {
	for _, prefix := range notCopied {
		if strings.HasPrefix(rel, prefix) {
			return true
		}
	}
	return false
}

// copyPath drops Apalache's per-run directory and the leading .build/, so
// that a capture's files keep their names from one capture to the next.
func copyPath(rel string) string {
	if m := apalacheRun.FindStringSubmatch(rel); m != nil {
		rel = m[1] + "/" + m[2]
	}
	return strings.TrimPrefix(rel, ".build/")
}

func writeJSON(file string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(file, buf.Bytes(), 0o644)
}

func readRecord(dir string) (Record, error) {
	var rec Record
	data, err := os.ReadFile(filepath.Join(dir, recordFile))
	if err != nil {
		return rec, err
	}
	return rec, decodeStrict(data, &rec)
}
