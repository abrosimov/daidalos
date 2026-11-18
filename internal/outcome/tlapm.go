package outcome

import (
	"regexp"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

const (
	tlapmErrorPrefix  = "[ERROR]: "
	tlapmFatalPrefix  = "Error: "
	tlapmUnproved     = "Could not prove or check:"
	tlapmLocationLine = `File "`
)

var tlapmAllProved = regexp.MustCompile(`^\[INFO\]: All ([0-9]+) obligations? proved\.$`)

// ReadTLAPM reads tlapm's report on stdout and stderr (INV-00022): a proof is
// proved only when tlapm exits 0, reports every one of at least one
// obligation proved and reports no error, so a failed, missing or omitted
// obligation is never read as proved whatever the exit status.
func ReadTLAPM(stdout, stderr []byte, run Run) (*evidencev0.ObservedOutcome, error) {
	if err := run.check(); err != nil {
		return nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil
	}
	report := slices.Concat(lines(stderr), lines(stdout))
	errorAt := slices.IndexFunc(report, func(l string) bool { return strings.HasPrefix(l, tlapmErrorPrefix) })
	code, _ := run.code()
	if code == 0 {
		if errorAt < 0 && allProved(report) {
			return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_PROVED), nil
		}
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD), nil
	}
	o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
	o.Message = run.relative(tlapmMessage(report, errorAt))
	return o, nil
}

func allProved(report []string) bool {
	for _, l := range report {
		if m := tlapmAllProved.FindStringSubmatch(strings.TrimSpace(l)); m != nil && m[1] != "0" {
			return true
		}
	}
	return false
}

// tlapmMessage is the first `[ERROR]:` entry, the text after the prefix and
// its continuation lines up to the next location line. An obligation no back
// end proved keeps the location tlapm printed before it, so the record names
// where the unproved step is (SC-00032). With no entry, it is the first
// `Error: ` line.
func tlapmMessage(report []string, errorAt int) string {
	if errorAt < 0 {
		for _, l := range report {
			if strings.HasPrefix(l, tlapmFatalPrefix) {
				return strings.TrimSpace(strings.TrimPrefix(l, tlapmFatalPrefix))
			}
		}
		return ""
	}
	entry := []string{strings.TrimPrefix(report[errorAt], tlapmErrorPrefix)}
	for _, l := range report[errorAt+1:] {
		if strings.HasPrefix(l, tlapmLocationLine) || strings.HasPrefix(l, "[") {
			break
		}
		entry = append(entry, l)
	}
	if strings.TrimSpace(entry[0]) == tlapmUnproved && errorAt > 0 && strings.HasPrefix(report[errorAt-1], tlapmLocationLine) {
		entry = append([]string{report[errorAt-1]}, entry...)
	}
	return joinTrimmed(entry)
}
