package outcome

import (
	"bytes"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

const (
	pcalCompleted = "Translation completed."
	pcalBanner    = "pcal.trans Version"
	pcalStale     = "The retranslated module differs from the committed one: the translation is stale."
)

// ReadPlusCal reads a translation check: the translator's report, and the
// committed module against the module as the pinned translator rewrote it
// (INV-00019). The pinned translator writes no checksum, so staleness is read
// only by comparing the two byte for byte; a stale translation has no class
// of its own and is read as an ERROR, a failure of the CURRENT outcome
// (D-063).
func ReadPlusCal(stdout, stderr, committed, retranslated []byte, run Run) (*evidencev0.ObservedOutcome, error) {
	if err := run.check(); err != nil {
		return nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil
	}
	report := slices.Concat(lines(stdout), lines(stderr))
	completed := slices.Contains(report, pcalCompleted)
	code, _ := run.code()
	switch {
	case code == 0 && completed && bytes.Equal(committed, retranslated):
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT), nil
	case code == 0 && completed:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
		o.Message = pcalStale
		return o, nil
	case code != 0:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
		o.Message = run.relative(joinTrimmed(slices.DeleteFunc(report, func(l string) bool { return strings.HasPrefix(l, pcalBanner) })))
		return o, nil
	default:
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD), nil
	}
}
