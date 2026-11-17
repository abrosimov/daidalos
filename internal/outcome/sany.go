package outcome

import (
	"bytes"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

var sanyErrorMarkers = []string{"***Parse Error***", "Semantic errors:", "Fatal errors while parsing"}

const sanyBanner = "****** SANY2 Version"

// ReadSANY reads SANY's report. SANY exits 255 on a syntax error and 4 on a
// semantic error under `-error-codes`, but 0 on a semantic error without it,
// so an error is read from the report's markers whatever the exit status
// (D-063); a report that parsed is read only with exit 0.
func ReadSANY(stdout, stderr []byte, run Run) (*evidencev0.ObservedOutcome, error) {
	if err := run.check(); err != nil {
		return nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil
	}
	report := slices.Concat(lines(stdout), lines(stderr))
	at := slices.IndexFunc(report, func(l string) bool {
		return slices.ContainsFunc(sanyErrorMarkers, func(m string) bool { return strings.HasPrefix(strings.TrimSpace(l), m) })
	})
	code, _ := run.code()
	switch {
	case at >= 0:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
		o.Message = run.relative(joinTrimmed(report[at:]))
		return o, nil
	case code == 0 && bytes.Contains(stdout, []byte(sanyBanner)):
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_PARSES), nil
	case code != 0:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
		o.Message = run.relative(joinTrimmed(report))
		return o, nil
	default:
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD), nil
	}
}
