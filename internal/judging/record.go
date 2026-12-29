package judging

// ariadne-kadmou[write-the-run-record|implements|kadmos://oikos/requirements/2026/10/REQ-00020-write-the-record-of-a-run.md]
// ariadne-kadmou[record-carries-the-model-status|implements|kadmos://oikos/requirements/2026/10/REQ-00022-report-held-and-active-status.md]
// ariadne-kadmou[write-the-run-records-source-digests|implements|kadmos://oikos/decisions/2026/11/D-080-the-run-record-names-the-digest-of-every-source-of-its-snapshot-and-of-each-kept-counterexample-it-read.md]

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/abrosimov/daidalos/internal/jsonform"
	"github.com/abrosimov/daidalos/internal/listing"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/validation"
)

// pinOf is the pin of the tool each manifest tool runs.
var pinOf = map[modelv0.Tool]string{
	modelv0.Tool_TOOL_SANY:     "tla2tools",
	modelv0.Tool_TOOL_PLUSCAL:  "tla2tools",
	modelv0.Tool_TOOL_TLC:      "tla2tools",
	modelv0.Tool_TOOL_APALACHE: "apalache",
	modelv0.Tool_TOOL_TLAPS:    "tlapm",
	modelv0.Tool_TOOL_QUINT:    "quint",
}

func assemble(r Request, checks []*modelv0.Check, s *Snapshot, results []*evidencev0.CheckResult) (*evidencev0.RunRecord, error) {
	m := r.Model.Manifest
	tools, err := toolIdentities(r.Image, checks)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(results, func(a, b *evidencev0.CheckResult) int { return cmp.Compare(a.GetId(), b.GetId()) })
	record := &evidencev0.RunRecord{
		SchemaVersion: string(evidencev0.File_daidalos_evidence_v0_run_record_proto.Package()),
		ImageVersion:  r.Image.Version,
		Platform:      r.Image.Platform,
		Tool:          tools,
		Model:         r.Model.Name,
		ModelStatus:   m.GetStatus(),
		Selection: &evidencev0.Selection{
			Pattern:    patternTexts(r.Patterns),
			All:        len(checks) == len(m.GetChecks()),
			UpdateKept: r.UpdateKept,
		},
		Check:           results,
		ManifestReading: manifestReading(r.Model.Reading),
		Source:          runSources(r.Model.Reading.File, r.Model.ManifestText, s),
	}
	if record.GetSelection().GetAll() {
		record.UnestablishedConstruct = unestablished(m, results)
	}
	record.Succeeded = Succeeded(record)
	return record, nil
}

// runSources is every source the run read before it started a tool, sorted
// by path and distinct (D-080): the manifest as validation read it, and every
// file of the snapshot the checks executed on. A snapshot file at the
// manifest's path, which only a configuration named like it could be, is the
// one the tools read and keeps its own digest.
func runSources(manifestFile string, manifest []byte, s *Snapshot) []*evidencev0.SourceFile {
	files := maps.Clone(s.files)
	if _, ok := files[manifestFile]; !ok {
		files[manifestFile] = manifest
	}
	sources := make([]*evidencev0.SourceFile, 0, len(files))
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		sources = append(sources, sourceFile(rel, files[rel]))
	}
	return sources
}

// manifestReading is the record's account of how the manifest was read:
// both revisions, every warning and every ignored key (D-072).
func manifestReading(r validation.Reading) *evidencev0.ManifestReading {
	warnings := make([]*evidencev0.ReadingWarning, 0, len(r.Warnings))
	for _, w := range r.Warnings {
		warnings = append(warnings, &evidencev0.ReadingWarning{File: w.File, Line: uint32(w.Line), Column: uint32(w.Column), Message: w.Message})
	}
	return &evidencev0.ManifestReading{
		ManifestRevision: r.ManifestRevision,
		ReaderRevision:   r.ReaderRevision,
		Warning:          warnings,
		IgnoredKey:       r.IgnoredKeys,
	}
}

// sourceFile is a file by its path relative to the model directory, with the
// lowercase hex sha256 of its bytes.
func sourceFile(rel string, data []byte) *evidencev0.SourceFile {
	return &evidencev0.SourceFile{Path: rel, Sha256: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func toolIdentities(image Image, checks []*modelv0.Check) ([]*evidencev0.ToolIdentity, error) {
	var names []string
	for _, c := range checks {
		if name, ok := pinOf[c.GetTool()]; ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	tools := make([]*evidencev0.ToolIdentity, 0, len(names))
	for _, name := range names {
		tool, err := pinIdentity(image, name)
		if err != nil {
			return nil, fmt.Errorf("naming the tools of the record: %w", err)
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

func toolIdentity(image Image, tool modelv0.Tool) (*evidencev0.ToolIdentity, error) {
	name, ok := pinOf[tool]
	if !ok {
		return nil, fmt.Errorf("the tool %s has no pin", tool)
	}
	return pinIdentity(image, name)
}

func pinIdentity(image Image, name string) (*evidencev0.ToolIdentity, error) {
	pin, err := pins.Find(image.Pins, name)
	if err != nil {
		return nil, err
	}
	a, err := pins.ArtefactFor(pin, pins.Platform(image.Platform))
	if err != nil {
		return nil, err
	}
	return &evidencev0.ToolIdentity{Name: name, Version: pin.Version, Sha256: a.SHA256, Banner: pin.Banner}, nil
}

// unestablished is every declared construct that no holding check of the
// run names with the verdict pass (INV-00023, run half), sorted.
func unestablished(m *modelv0.Manifest, results []*evidencev0.CheckResult) []string {
	passed := map[string]bool{}
	for _, r := range results {
		passed[r.GetId()] = r.GetVerdict() == evidencev0.Verdict_VERDICT_PASS
	}
	established := map[string]bool{}
	for _, c := range m.GetChecks() {
		if c.GetExpect().GetViolation() != nil || !passed[c.GetId()] {
			continue
		}
		for _, name := range c.GetConstructs() {
			established[name] = true
		}
	}
	var missing []string
	for _, k := range m.GetConstructs() {
		if !established[k.GetName()] {
			missing = append(missing, k.GetName())
		}
	}
	slices.Sort(missing)
	return missing
}

// Succeeded is the run's success (INV-00002): at least one check, every
// verdict pass, and with every check selected no unestablished construct.
func Succeeded(r *evidencev0.RunRecord) bool {
	if len(r.GetCheck()) == 0 || len(r.GetUnestablishedConstruct()) > 0 {
		return false
	}
	for _, c := range r.GetCheck() {
		if c.GetVerdict() != evidencev0.Verdict_VERDICT_PASS {
			return false
		}
	}
	return true
}

// WriteRecord writes the record at path in the stable layout every file a
// program writes has (D-057), creating its directory.
func WriteRecord(path string, r *evidencev0.RunRecord) error {
	data, err := jsonform.Stable(r)
	if err != nil {
		return fmt.Errorf("laying out the run record: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating the directory of the run record %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing the run record %s: %w", path, err)
	}
	return nil
}

// summaryMessageLength is the most of a tool's message a summary line shows.
const summaryMessageLength = 160

// reasonText is the summary's REASON column: the reason, and for a check that
// did not pass, the first line of the tool's message, so that an error or a
// stale translation says why. The record keeps the whole message.
func reasonText(c *evidencev0.CheckResult) string {
	reason := c.GetReason()
	if c.GetVerdict() == evidencev0.Verdict_VERDICT_PASS {
		return reason
	}
	message := strings.TrimSpace(c.GetObserved().GetMessage())
	if message == "" {
		return reason
	}
	first, _, more := strings.Cut(message, "\n")
	first = strings.TrimSpace(first)
	if r := []rune(first); len(r) > summaryMessageLength {
		first, more = string(r[:summaryMessageLength]), true
	}
	if more {
		first += " …"
	}
	return reason + ": " + first
}

// WriteSummary renders the record for people: the model's status, one line
// per check, and a line counting the verdicts and naming the record. Every
// verdict of a held model reads as held (REQ-00022).
func WriteSummary(w io.Writer, r *evidencev0.RunRecord, recordPath string) error {
	var out bytes.Buffer
	out.WriteString(listing.StatusLine(r.GetModel(), r.GetModelStatus()) + "\n\n")
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "ID\tVERDICT\tREASON")
	counts := map[evidencev0.Verdict]int{}
	held := r.GetModelStatus() == modelv0.ModelStatus_MODEL_STATUS_HELD
	for _, c := range r.GetCheck() {
		counts[c.GetVerdict()]++
		verdict := strings.TrimPrefix(c.GetVerdict().String(), "VERDICT_")
		if held {
			verdict += " (held)"
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\n", c.GetId(), verdict, reasonText(c))
	}
	if err := table.Flush(); err != nil {
		return fmt.Errorf("laying out the summary: %w", err)
	}
	noun := "checks"
	if len(r.GetCheck()) == 1 {
		noun = "check"
	}
	fmt.Fprintf(&out, "\n%d %s: %d pass, %d fail, %d inconclusive", len(r.GetCheck()), noun,
		counts[evidencev0.Verdict_VERDICT_PASS], counts[evidencev0.Verdict_VERDICT_FAIL], counts[evidencev0.Verdict_VERDICT_INCONCLUSIVE])
	if held {
		out.WriteString(", for a held model")
	}
	if missing := r.GetUnestablishedConstruct(); len(missing) > 0 {
		fmt.Fprintf(&out, "; no passing holding check establishes %s", strings.Join(missing, ", "))
	}
	fmt.Fprintf(&out, ". The record is %s.\n", recordPath)
	if _, err := w.Write(out.Bytes()); err != nil {
		return fmt.Errorf("writing the summary: %w", err)
	}
	return nil
}
