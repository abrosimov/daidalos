package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

// The files a smoke run writes into its results directory, for the release
// to attach: the results, and the record of the template's first judged run,
// which the merge job compares across the platforms (SC-00045).
const (
	ResultsFile    = "smoke.json"
	RecordFile     = "run-record.json"
	ComparisonFile = "platform-comparison.json"
)

// Results is what one platform's smoke run found. It is plain JSON, not a
// protobuf message: no schema declares it, and its key order is the field
// order below.
type Results struct {
	Image          string         `json:"image"`
	ImageID        string         `json:"image_id"`
	Platform       string         `json:"platform"`
	Succeeded      bool           `json:"succeeded"`
	Problems       []string       `json:"problems"`
	Verifiers      []VerifierCall `json:"verifiers"`
	Template       TemplateRuns   `json:"template"`
	OwnedDirectory OwnedDirectory `json:"owned_directory"`
	Mutations      []Mutation     `json:"mutations"`
}

type VerifierCall struct {
	Verifier  string   `json:"verifier"`
	Arguments []string `json:"arguments"`
	Exit      int      `json:"exit"`
	Seconds   float64  `json:"seconds"`
	KeyLine   string   `json:"key_line"`
	Passed    bool     `json:"passed"`
}

// TemplateRuns are the template's validation and its two full judged runs,
// each in a fresh copy and limited to two CPUs.
type TemplateRuns struct {
	CPUs                   int     `json:"cpus"`
	BudgetSeconds          int     `json:"budget_seconds"`
	ValidationSeconds      float64 `json:"validation_seconds"`
	JudgedRunSeconds       float64 `json:"judged_run_seconds"`
	TotalSeconds           float64 `json:"total_seconds"`
	WithinBudget           bool    `json:"within_budget"`
	Checks                 int     `json:"checks"`
	RunSucceeded           bool    `json:"run_succeeded"`
	RecordBytes            int     `json:"record_bytes"`
	RecordSHA256           string  `json:"record_sha256"`
	SecondJudgedRunSeconds float64 `json:"second_judged_run_seconds"`
	SecondRecordSHA256     string  `json:"second_record_sha256"`
	RecordsIdentical       bool    `json:"records_identical"`
}

// OwnedDirectory is the template in a directory owned by a non-root user
// after every verifier and the full judged run ran in it (SC-00047).
type OwnedDirectory struct {
	Mode                  string         `json:"mode"`
	Owner                 string         `json:"owner"`
	Entries               int            `json:"entries"`
	EntriesByOwner        map[string]int `json:"entries_by_owner"`
	NotOwnedByOwner       []string       `json:"not_owned_by_owner"`
	ChangesOutsideScratch []string       `json:"changes_outside_scratch"`
	PassThroughExceptions []string       `json:"pass_through_exceptions"`
	JudgedRunSucceeded    bool           `json:"judged_run_succeeded"`
}

type Mutation struct {
	Fixture         string   `json:"fixture"`
	Check           string   `json:"check"`
	DeclaredVerdict string   `json:"declared_verdict"`
	Exit            int      `json:"exit"`
	Outcome         string   `json:"outcome"`
	Verdict         string   `json:"verdict"`
	Reason          string   `json:"reason"`
	Findings        []string `json:"findings"`
	Passed          bool     `json:"passed"`
}

// PlatformComparison is the merge job's comparison of the two platforms'
// records of the template (SC-00045).
type PlatformComparison struct {
	AMD64RecordSHA256       string   `json:"amd64_record_sha256"`
	ARM64RecordSHA256       string   `json:"arm64_record_sha256"`
	IdenticalExceptPlatform bool     `json:"identical_except_platform"`
	Differences             []string `json:"differences"`
}

func seconds(d time.Duration) float64 {
	return math.Round(d.Seconds()*10) / 10
}

// stableJSON lays a value out as every file this repository's programs write
// is laid out: two-space indent, map keys sorted, one final newline.
func stableJSON(v any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func writeJSON(dir, name string, v any) error {
	data, err := stableJSON(v)
	if err != nil {
		return fmt.Errorf("laying out %s: %w", name, err)
	}
	return writeFile(dir, name, data)
}

func writeFile(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating the results directory %s: %w", dir, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
