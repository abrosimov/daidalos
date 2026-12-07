package outcome

// ariadne-kadmou[quint-outcome-reader|implements|kadmos://oikos/decisions/2026/11/D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module.md]

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
)

// What the pinned Quint prints at verbosity 1, as the fixtures captured it.
// Quint exits 1 on a violation and on an error alike (D-078), so the class is
// read from these lines and the exit status only confirms it.
var (
	quintOK         = regexp.MustCompile(`^\[ok\] No violation found \(`)
	quintViolation  = regexp.MustCompile(`^\[violation\] Found an issue \(`)
	quintViolated   = regexp.MustCompile(`^\s*❌ (\S+)$`)
	quintPassed     = regexp.MustCompile(`^\s*ok (\S+) passed \d+ test\(s\)$`)
	quintFailed     = regexp.MustCompile(`^\s*\d+\) (\S+) failed after \d+ test\(s\)$`)
	quintPassing    = regexp.MustCompile(`^\s*\d+ passing \(`)
	quintFailing    = regexp.MustCompile(`^\s*\d+ failed$`)
	quintEscape     = regexp.MustCompile("\x1b\\[[0-9;]*m")
	quintDeadlock   = "error: reached a deadlock"
	quintStale      = "The generated module differs from the committed one: the translation is stale."
	quintTestFailed = "error: Tests failed"
)

// ReadQuint reads Quint's typecheck, test, run and verify. committed is the
// generated module a compile is compared with; it is read only for compile.
func ReadQuint(stdout, stderr, committed []byte, run Run) (*evidencev0.ObservedOutcome, error) {
	if err := run.check(); err != nil {
		return nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil
	}
	code, _ := run.code()
	out := quintLines(stdout)
	errs := quintLines(stderr)
	failure := func() *evidencev0.ObservedOutcome {
		class := evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR
		if code == 0 {
			class = evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD
		}
		o := run.observed(class)
		o.Message = run.relative(joinTrimmed(slices.Concat(errs, out)))
		return o
	}
	switch quintSubcommand(run) {
	case "typecheck":
		if code == 0 && joinTrimmed(errs) == "" {
			return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_TYPECHECKS), nil
		}
		return failure(), nil
	case "test":
		return readQuintTest(out, errs, code, run, failure), nil
	case "run", "verify":
		return readQuintSearch(out, errs, code, run, failure), nil
	case "compile":
		switch {
		case code == 0 && bytes.Equal(stdout, committed):
			return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_CURRENT), nil
		case code == 0 && joinTrimmed(errs) == "" && len(stdout) > 0:
			o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR)
			o.Message = quintStale
			return o, nil
		}
		o := failure()
		o.Message = run.relative(joinTrimmed(errs))
		return o, nil
	}
	return failure(), nil
}

func readQuintTest(out, errs []string, code uint32, run Run, failure func() *evidencev0.ObservedOutcome) *evidencev0.ObservedOutcome {
	var passed, failed []string
	var passing, failing bool
	for _, l := range out {
		switch {
		case quintPassed.MatchString(l):
			passed = append(passed, quintPassed.FindStringSubmatch(l)[1])
		case quintFailed.MatchString(l):
			failed = append(failed, quintFailed.FindStringSubmatch(l)[1])
		case quintPassing.MatchString(l):
			passing = true
		case quintFailing.MatchString(l):
			failing = true
		}
	}
	switch {
	case code == 0 && passing && !failing && len(passed) > 0 && len(failed) == 0:
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS)
	case code == 1 && failing && len(failed) > 0 && slices.Contains(errs, quintTestFailed):
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_ASSERTION_VIOLATED)
		o.Named = sortedDistinct(failed)
		return o
	}
	return failure()
}

func readQuintSearch(out, errs []string, code uint32, run Run, failure func() *evidencev0.ObservedOutcome) *evidencev0.ObservedOutcome {
	var ok, violation bool
	var violated []string
	for _, l := range out {
		switch {
		case quintOK.MatchString(l):
			ok = true
		case quintViolation.MatchString(l):
			violation = true
		case quintViolated.MatchString(l):
			violated = append(violated, quintViolated.FindStringSubmatch(l)[1])
		}
	}
	switch {
	case ok && !violation && code == 0:
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS)
	case violation && code == 1 && slices.Contains(errs, quintDeadlock):
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_DEADLOCK)
	case violation && code == 1 && len(violated) > 0:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED)
		o.Named = sortedDistinct(violated)
		return o
	case ok || violation:
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD)
		o.Message = run.relative(joinTrimmed(slices.Concat(errs, out)))
		return o
	}
	return failure()
}

// quintSubcommand is the first argument after the verifier's name through
// the image's entrypoint, the first argument otherwise.
func quintSubcommand(run Run) string {
	args := run.Arguments
	if run.Entrypoint == "" && len(args) > 0 {
		args = args[1:]
	}
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// quintLines are the lines of a stream without the colour Quint writes even
// to a file.
func quintLines(text []byte) []string {
	out := lines(text)
	for i, l := range out {
		out[i] = strings.TrimRight(quintEscape.ReplaceAllString(l, ""), " ")
	}
	return out
}
