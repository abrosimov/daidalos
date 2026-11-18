package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	comparisonFile = "comparison.json"
	indexFile      = "index.md"
	imageFile      = "image.json"
	toolsFile      = "tools.json"
)

var comparisonStatuses = []string{"CONFIRMED", "DIFFERS", "NOT_CAPTURED", "OBSERVED"}

// Comparison is one message or claim the verifier-behaviour note quotes,
// with what the captures show about it.
type Comparison struct {
	ID       string     `json:"id"`
	Tool     string     `json:"tool"`
	Quoted   string     `json:"quoted"`
	Source   string     `json:"source"`
	Status   string     `json:"status"`
	Finding  string     `json:"finding"`
	Evidence []Evidence `json:"evidence"`
}

// Evidence points into one capture and says exactly one thing about it: a
// text in its output (or in one of its copied files), its exit status, or a
// path it left in the working directory.
type Evidence struct {
	Fixture string `json:"fixture"`
	Run     string `json:"run"`
	Text    string `json:"text,omitempty"`
	File    string `json:"file,omitempty"`
	Exit    *int   `json:"exit,omitempty"`
	Listed  string `json:"listed,omitempty"`
}

func loadComparisons(root string) ([]Comparison, error) {
	data, err := os.ReadFile(filepath.Join(root, comparisonFile))
	if err != nil {
		return nil, err
	}
	var rows []Comparison
	if err := decodeStrict(data, &rows); err != nil {
		return nil, fmt.Errorf("%s: %w", comparisonFile, err)
	}
	seen := map[string]bool{}
	for _, c := range rows {
		if c.ID == "" || seen[c.ID] {
			return nil, fmt.Errorf("%s: comparison id %q is empty or repeated", comparisonFile, c.ID)
		}
		seen[c.ID] = true
		if !slices.Contains(comparisonStatuses, c.Status) {
			return nil, fmt.Errorf("%s: %s: status %q", comparisonFile, c.ID, c.Status)
		}
		if (c.Status == "NOT_CAPTURED") != (len(c.Evidence) == 0) {
			return nil, fmt.Errorf("%s: %s: only a row not captured has no evidence", comparisonFile, c.ID)
		}
		for _, e := range c.Evidence {
			kinds := 0
			for _, set := range []bool{e.Text != "", e.Exit != nil, e.Listed != ""} {
				if set {
					kinds++
				}
			}
			if kinds != 1 || (e.File != "" && e.Text == "") {
				return nil, fmt.Errorf("%s: %s: evidence must give exactly one of text, exit or listed", comparisonFile, c.ID)
			}
		}
	}
	return rows, nil
}

// capture is what one run left under captured/<run>/.
type capture struct {
	dir    string
	record Record
	output string
}

func loadCapture(f Fixture, r Run) (capture, error) {
	dir := filepath.Join(f.Dir, capturedDir, r.Name)
	rec, err := readRecord(dir)
	if err != nil {
		return capture{}, err
	}
	var output strings.Builder
	for _, name := range []string{stdoutFile, stderrFile} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return capture{}, err
		}
		output.Write(data)
		output.WriteByte('\n')
	}
	return capture{dir: dir, record: rec, output: output.String()}, nil
}

func (c capture) check(e Evidence) error {
	switch {
	case e.Exit != nil:
		if c.record.Exit != *e.Exit {
			return fmt.Errorf("exit %d, not %d", c.record.Exit, *e.Exit)
		}
	case e.Listed != "":
		for _, fr := range slices.Concat(c.record.Copied, c.record.NotCopied) {
			if strings.HasPrefix(fr.Path, e.Listed) {
				return nil
			}
		}
		return fmt.Errorf("no file under %q", e.Listed)
	case e.File != "":
		data, err := os.ReadFile(filepath.Join(c.dir, filesDir, filepath.FromSlash(e.File)))
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), e.Text) {
			return fmt.Errorf("%s does not contain %q", e.File, e.Text)
		}
	default:
		if !strings.Contains(c.output, e.Text) {
			return fmt.Errorf("output does not contain %q", e.Text)
		}
	}
	return nil
}

type index struct {
	image       Image
	fixtures    []Fixture
	captures    map[string]capture
	comparisons []Comparison
	problems    []string
}

func captureKey(fixture, run string) string { return fixture + "/" + run }

// buildIndex reads every capture and checks it against its fixture and the
// comparison's evidence; what does not hold becomes a problem of the index.
// ariadne-kadmou[fixture-captures-checked-against-the-pinned-build|tests|kadmos://oikos/scenarios/2026/11/SC-00030-every-tool-and-outcome-has-a-fixture-captured-from-the-pinned-build.md]
func buildIndex(root string) (*index, error) {
	fixtures, err := loadFixtures(root)
	if err != nil {
		return nil, err
	}
	comparisons, err := loadComparisons(root)
	if err != nil {
		return nil, err
	}
	ix := &index{fixtures: fixtures, captures: map[string]capture{}, comparisons: comparisons}
	if data, err := os.ReadFile(filepath.Join(root, imageFile)); err != nil {
		ix.problem("%s: %v", imageFile, err)
	} else if err := decodeStrict(data, &ix.image); err != nil {
		ix.problem("%s: %v", imageFile, err)
	}
	for _, f := range fixtures {
		for _, r := range f.Runs {
			c, err := loadCapture(f, r)
			if err != nil {
				ix.problem("%s/%s: not captured: %v", f.ID, r.Name, err)
				continue
			}
			ix.captures[captureKey(f.ID, r.Name)] = c
			if c.record.Image.ID != ix.image.ID {
				ix.problem("%s/%s: captured from image %s, not %s", f.ID, r.Name, c.record.Image.ID, ix.image.ID)
			}
			if c.record.Exit != r.Exit {
				ix.problem("%s/%s: exit %d, fixture.json expects %d", f.ID, r.Name, c.record.Exit, r.Exit)
			}
			if c.record.TimedOut != (r.TimeoutSeconds > 0) {
				ix.problem("%s/%s: timed out %t, timeout %d s", f.ID, r.Name, c.record.TimedOut, r.TimeoutSeconds)
			}
			for _, line := range r.KeyLines {
				if !strings.Contains(c.output, line) {
					ix.problem("%s/%s: key line missing: %q", f.ID, r.Name, line)
				}
			}
		}
	}
	for _, cmp := range comparisons {
		for _, e := range cmp.Evidence {
			c, ok := ix.captures[captureKey(e.Fixture, e.Run)]
			if !ok {
				ix.problem("comparison %s: no capture %s/%s", cmp.ID, e.Fixture, e.Run)
				continue
			}
			if err := c.check(e); err != nil {
				ix.problem("comparison %s: %s/%s: %v", cmp.ID, e.Fixture, e.Run, err)
			}
		}
	}
	return ix, nil
}

func (ix *index) problem(format string, a ...any) {
	ix.problems = append(ix.problems, fmt.Sprintf(format, a...))
}

func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
}

func code(s string) string {
	if s == "" {
		return ""
	}
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	pad := ""
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		pad = " "
	}
	return cell(fence + pad + s + pad + fence)
}

func shellQuote(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		if a != "" && strings.Trim(a, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_=./,:") == "" {
			quoted[i] = a
		} else {
			quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(quoted, " ")
}

func (ix *index) render() string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# Fixture index\n\n")
	w("Written by `go run ./fixtures/capture index` from every `fixture.json`, the captures under `captured/` and `comparison.json`; edit those, not this file. The capture procedure is in [README.md](README.md).\n\n")
	w("- Image: %s, id %s, platform %s; its tools report is [%s](%s).\n", code(ix.image.Name), code(ix.image.ID), code(ix.image.Platform), toolsFile, toolsFile)
	w("- Pass-through form of every run: `docker run --rm --platform %s --network none -v <fixture copy>:/work -w /work %s <arguments>`, on a fresh copy of the fixture's model files. A run marked *raw* replaces the entrypoint with the tool itself, to show the tool without the injected defaults; it is evidence for the comparison, not a pass-through capture.\n", ix.image.Platform, ix.image.Name)
	w("- Class is the observed class a reader must produce: a value of D-028's vocabulary, `UNREAD` where exit status and report disagree, `ERROR` for an outcome outside the vocabulary, or `TIMED_OUT` for a run stopped at its deadline (`e.timedOut`).\n\n")

	w("## Checks of the captures\n\n")
	if len(ix.problems) == 0 {
		w("Every run is captured from the image above, exits as its `fixture.json` expects and prints every key line; every piece of evidence of the comparison is found in its capture.\n\n")
	} else {
		w("%d problems:\n\n", len(ix.problems))
		for _, p := range ix.problems {
			w("- %s\n", p)
		}
		w("\n")
	}

	w("## Fixtures\n\n")
	w("| Fixture | Suite | Tool | Mode | Class | Run | Arguments | Exit | Wall (s) | Key report line | Files beside stdout and stderr |\n")
	w("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, f := range ix.fixtures {
		class := f.Class
		if len(f.Violates) > 0 {
			class += " " + strings.Join(f.Violates, ", ")
		}
		for i, r := range f.Runs {
			name, suite, tool, mode, cls := "", "", "", "", ""
			if i == 0 {
				name, suite, tool, mode, cls = "["+f.ID+"]("+f.ID+"/)", f.Suite, f.Tool, f.Mode, class
			}
			args := shellQuote(r.Args)
			if !r.PassThrough() {
				args = "raw: --entrypoint " + r.Entrypoint + " " + args
			}
			exit, wall, files := "not captured", "", ""
			if c, ok := ix.captures[captureKey(f.ID, r.Name)]; ok {
				exit = fmt.Sprint(c.record.Exit)
				if c.record.TimedOut {
					exit += fmt.Sprintf(" (stopped after %d s)", c.record.StoppedAfterSeconds)
				}
				wall = fmt.Sprintf("%.1f", c.record.WallSeconds)
				files = fileList(c.record.Copied)
			}
			w("| %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
				name, suite, tool, mode, cell(cls), r.Name, code(args), exit, wall, code(r.KeyLines[0]), files)
		}
	}
	w("\n")

	w("## Mutation suite\n\n")
	w("Each mutation changes a check's model so that the declared outcome no longer occurs; a judge must not pass it.\n\n")
	w("| Fixture | Declared | Observed class | Verdict a judge must give | What changed |\n")
	w("|---|---|---|---|---|\n")
	for _, f := range ix.fixtures {
		if f.Suite != suiteMutation {
			continue
		}
		declared := f.Declared.Class
		if f.Declared.Violates != "" {
			declared += " " + f.Declared.Violates
		}
		observed := f.Class
		if len(f.Violates) > 0 {
			observed += " " + strings.Join(f.Violates, ", ")
		}
		w("| [%s](%s/) | %s | %s | %s | %s |\n", f.ID, f.ID, cell(declared), cell(observed), f.Verdict, cell(f.Purpose))
	}
	w("\n")

	w("## Messages of the verifier-behaviour note against the captures\n\n")
	w("Every message and exit code `domain-analysis-verifier-behaviour` quotes from source, with what the pinned build printed. CONFIRMED: a capture shows it verbatim; DIFFERS: the capture shows something else, quoted; NOT_CAPTURED: no fixture produces it, with the reason; OBSERVED: a behaviour the note does not quote that a reader must handle, shown by a capture. Every piece of evidence is checked against its capture when the index is written.\n\n")
	w("| Id | Tool | Quoted in the note | Status | Finding | Evidence |\n")
	w("|---|---|---|---|---|---|\n")
	for _, c := range ix.comparisons {
		var ev []string
		for _, e := range c.Evidence {
			ev = append(ev, evidenceText(e))
		}
		w("| %s | %s | %s | %s | %s | %s |\n", c.ID, c.Tool, cell(c.Quoted), c.Status, cell(c.Finding), strings.Join(ev, "; "))
	}
	return b.String()
}

// listedFiles is how many copied files a row of the index names; run.json
// lists them all.
const listedFiles = 8

func fileList(copied []FileRecord) string {
	var names []string
	for i, fr := range copied {
		if i == listedFiles {
			names = append(names, fmt.Sprintf("and %d more in run.json", len(copied)-listedFiles))
			break
		}
		names = append(names, code(fr.Copy))
	}
	return strings.Join(names, ", ")
}

func evidenceText(e Evidence) string {
	where := e.Fixture + "/" + e.Run
	switch {
	case e.Exit != nil:
		return fmt.Sprintf("%s: exit %d", where, *e.Exit)
	case e.Listed != "":
		return fmt.Sprintf("%s: left %s", where, code(e.Listed))
	case e.File != "":
		return fmt.Sprintf("%s, %s: %s", where, code(e.File), code(e.Text))
	default:
		return fmt.Sprintf("%s: %s", where, code(e.Text))
	}
}
