package outcome

import (
	"regexp"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

const exitApalacheCounterexample = 12

var (
	apalacheMarker      = regexp.MustCompile(`\s*([IWE])@\d{2}:\d{2}:\d{2}\.\d{3}$`)
	apalacheOutcome     = regexp.MustCompile(`^The outcome is: (\S+)$`)
	apalacheInvariant   = regexp.MustCompile(`^State \d+: (state|action|trace) invariant \d+ violated\.$`)
	apalacheTemporalSet = regexp.MustCompile(`^> Found [1-9]\d* temporal properties$`)
)

type apalacheEntry struct {
	level byte
	lines []string
}

// ReadApalache reads Apalache's report on stdout (D-063, REQ-00031). Apalache
// numbers an invariant instead of naming it, so a property is named only when
// the option the report's number refers to lists exactly one.
func ReadApalache(stdout []byte, run Run) (*evidencev0.ObservedOutcome, error) {
	if err := run.check(); err != nil {
		return nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil
	}
	entries := apalacheEntries(stdout)
	code, _ := run.code()

	var outcome, violated string
	var deadlock, postcondition, typechecked, temporalSet bool
	for _, e := range entries {
		text := e.last()
		switch {
		case apalacheOutcome.MatchString(text):
			outcome = apalacheOutcome.FindStringSubmatch(text)[1]
		case text == "Found a deadlock.":
			deadlock = true
		case strings.HasPrefix(text, "Found a violation of the postcondition."):
			postcondition = true
		case text == "Type checker [OK]":
			typechecked = true
		case apalacheTemporalSet.MatchString(text):
			temporalSet = true
		case apalacheInvariant.MatchString(text) && violated == "":
			violated = apalacheInvariant.FindStringSubmatch(text)[1]
		}
	}
	errorMessage := run.relative(firstError(entries))

	violation := func(class evidencev0.OutcomeClass, named []string) *evidencev0.ObservedOutcome {
		if code != exitApalacheCounterexample {
			o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD)
			o.Named, o.Message = named, errorMessage
			return o
		}
		o := run.observed(class)
		o.Named = named
		return o
	}
	holding := func(class evidencev0.OutcomeClass, message string) *evidencev0.ObservedOutcome {
		if code != 0 || errorMessage != "" {
			o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD)
			o.Message = errorMessage
			return o
		}
		o := run.observed(class)
		o.Message = message
		return o
	}

	switch {
	case postcondition:
		return violation(evidencev0.OutcomeClass_OUTCOME_CLASS_ASSERTION_VIOLATED, single(testAssertion(run))), nil
	case deadlock:
		return violation(evidencev0.OutcomeClass_OUTCOME_CLASS_DEADLOCK, nil), nil
	case violated == "state" && temporalSet && len(run.option("--temporal")) > 0:
		return violation(evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, single(listed(run, "--temporal"))), nil
	case violated == "state":
		return violation(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, single(listed(run, "--inv"))), nil
	case violated != "":
		return violation(evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, single(listed(run, "--inv"))), nil
	case typechecked:
		return holding(evidencev0.OutcomeClass_OUTCOME_CLASS_TYPECHECKS, ""), nil
	case outcome == "NoError":
		return holding(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS, ""), nil
	case outcome == "ExecutionsTooShort":
		return holding(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS, outcome), nil
	}
	class := evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR
	if code == 0 {
		class = evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD
	}
	o := run.observed(class)
	o.Message = errorMessage
	return o, nil
}

// apalacheEntries groups the report into log entries: a line ending in a
// level marker, with the unmarked lines before it back to the previous
// marked line. Lines after the last marker belong to no entry.
func apalacheEntries(stdout []byte) []apalacheEntry {
	var entries []apalacheEntry
	var pending []string
	for _, line := range lines(stdout) {
		m := apalacheMarker.FindStringSubmatchIndex(line)
		if m == nil {
			pending = append(pending, line)
			continue
		}
		pending = append(pending, line[:m[0]])
		entries = append(entries, apalacheEntry{level: line[m[2]], lines: pending})
		pending = nil
	}
	return entries
}

func (e apalacheEntry) last() string {
	return strings.TrimSpace(e.lines[len(e.lines)-1])
}

func firstError(entries []apalacheEntry) string {
	for _, e := range entries {
		if e.level == 'E' {
			return joinTrimmed(e.lines)
		}
	}
	return ""
}

// listed is every name the option lists, across its occurrences.
func listed(run Run, option string) []string {
	var names []string
	for _, value := range run.option(option) {
		for _, name := range strings.Split(value, ",") {
			if name = strings.TrimSpace(name); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

// testAssertion is the assertion operator of `apalache test`: the fourth
// positional argument after the subcommand, the module first. The arguments
// start with the verifier's name only through the image's entrypoint.
func testAssertion(run Run) []string {
	skip := 2
	if run.Entrypoint != "" {
		skip = 1
	}
	var positional []string
	for i, arg := range run.Arguments {
		if i < skip || strings.HasPrefix(arg, "-") {
			continue
		}
		positional = append(positional, arg)
	}
	if len(positional) < 4 {
		return nil
	}
	return strings.Split(positional[3], ",")
}

// single names the one listed property, or none when the list has another
// length.
func single(names []string) []string {
	if len(names) != 1 {
		return nil
	}
	return names
}
