// Package outcome holds one reader per tool, the anti-corruption layer of
// judging: each maps what the tool printed and exited with, and the facts of
// the run, to a daidalos.evidence.v0.ObservedOutcome. A reader never sees the
// check's declaration, so it cannot name a property the tool did not print
// (INV-00006); where the pinned builds differ from the domain analysis, the
// readers follow the captures (D-063).
package outcome

import (
	"errors"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

// Run is what a reader is given besides the report.
type Run struct {
	// The entrypoint the run replaced the image's with; empty for a run
	// through the image's entrypoint, which injects the documented defaults.
	Entrypoint string
	// The arguments given to the entrypoint: the verifier's name first through
	// the image's entrypoint, the tool's own arguments otherwise.
	Arguments []string
	// The directory the tool ran in; an absolute path under it in a message
	// is made relative to it.
	WorkingDirectory string
	// How the process ended; absent only when the deadline stopped it.
	Exit *evidencev0.ExitStatus
	// True when the caller's deadline stopped the tool: the outcome is then a
	// timeout whatever the exit status and the report say.
	DeadlineReached bool
}

var errNoExit = errors.New("the run has no exit status and its deadline was not reached")

func (r Run) timedOut() *evidencev0.ObservedOutcome {
	return &evidencev0.ObservedOutcome{TimedOut: true}
}

// observed starts the outcome of a run that ended by itself.
func (r Run) observed(class evidencev0.OutcomeClass) *evidencev0.ObservedOutcome {
	return &evidencev0.ObservedOutcome{Exit: r.Exit, OutcomeClass: class}
}

// code is the exit code, false when a signal ended the process.
func (r Run) code() (uint32, bool) {
	c, ok := r.Exit.GetStatus().(*evidencev0.ExitStatus_Code)
	if !ok {
		return 0, false
	}
	return c.Code, true
}

func (r Run) check() error {
	if r.Exit == nil && !r.DeadlineReached {
		return errNoExit
	}
	return nil
}

// ended is the outcome every reader gives without reading the report: a
// timeout when the deadline stopped the tool, and an error when a signal
// ended it otherwise, an outcome outside the vocabulary.
func (r Run) ended() (*evidencev0.ObservedOutcome, bool) {
	if r.DeadlineReached {
		return r.timedOut(), true
	}
	if _, ok := r.code(); !ok {
		return r.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR), true
	}
	return nil, false
}

func (r Run) relative(message string) string {
	if r.WorkingDirectory == "" || r.WorkingDirectory == "/" {
		return message
	}
	return strings.ReplaceAll(message, strings.TrimSuffix(r.WorkingDirectory, "/")+"/", "")
}

// option is the value of `--name=value` or `--name value` among the
// arguments, every occurrence in order.
func (r Run) option(name string) []string {
	var values []string
	for i, arg := range r.Arguments {
		switch {
		case strings.HasPrefix(arg, name+"="):
			values = append(values, strings.TrimPrefix(arg, name+"="))
		case arg == name && i+1 < len(r.Arguments):
			values = append(values, r.Arguments[i+1])
		}
	}
	return values
}

func sortedDistinct(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	return slices.Compact(slices.Sorted(slices.Values(names)))
}

func lines(text []byte) []string {
	return strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
}

// joinTrimmed trims every line, drops the blank ones and joins the rest with
// a newline.
func joinTrimmed(in []string) string {
	var kept []string
	for _, l := range in {
		if l = strings.TrimSpace(l); l != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}
