// Package selection selects a manifest's checks by id pattern, as the list
// and check commands accept them.
package selection

// ariadne-kadmou[select-checks-by-id-pattern|implements|kadmos://oikos/requirements/2026/10/REQ-00018-list-the-declared-checks.md]

import (
	"fmt"
	"regexp"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// wildcard matches any run of id characters, the empty run included.
const wildcard = "*"

// The characters of a check id (INV-00024): letters, digits, '.', '-' and '_'.
const idCharacters = `A-Za-z0-9._-`

var patternSyntax = regexp.MustCompile(`^[*` + idCharacters + `]+$`)

// Pattern is an exact check id, or a glob in which every wildcard (*) stands for
// any run of id characters: `counter.mutex*` matches `counter.mutex` and
// `counter.mutex.no-lock`.
type Pattern struct {
	text    string
	matcher *regexp.Regexp
}

func Parse(text string) (Pattern, error) {
	if !patternSyntax.MatchString(text) {
		return Pattern{}, fmt.Errorf("%q is not a check id pattern: an id of letters, digits, '.', '-' and '_', in which %s stands for any run of them, such as counter.mutex*", text, wildcard)
	}
	parts := strings.Split(text, wildcard)
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return Pattern{text: text, matcher: regexp.MustCompile(`^` + strings.Join(parts, `[`+idCharacters+`]*`) + `$`)}, nil
}

// UnmarshalText lets a command-line argument be a Pattern.
func (p *Pattern) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

func (p Pattern) String() string { return p.text }

func (p Pattern) Match(id string) bool {
	return p.matcher != nil && p.matcher.MatchString(id)
}

// UnmatchedError names the patterns that select no check.
type UnmatchedError struct {
	Patterns []string
}

func (e *UnmatchedError) Error() string {
	if len(e.Patterns) == 1 {
		return fmt.Sprintf("the pattern %s matches no check of the manifest", e.Patterns[0])
	}
	return fmt.Sprintf("the patterns %s match no check of the manifest", strings.Join(e.Patterns, ", "))
}

// Checks is every check that some pattern matches, each once and in manifest
// order; with no pattern, every check. A pattern that matches no check is an
// UnmatchedError, so that a misspelt id never selects nothing silently.
func Checks(checks []*modelv0.Check, patterns []Pattern) ([]*modelv0.Check, error) {
	if len(patterns) == 0 {
		return checks, nil
	}
	matched := make([]bool, len(patterns))
	var selected []*modelv0.Check
	for _, c := range checks {
		chosen := false
		for i, p := range patterns {
			if p.Match(c.GetId()) {
				matched[i] = true
				chosen = true
			}
		}
		if chosen {
			selected = append(selected, c)
		}
	}
	var unmatched []string
	for i, p := range patterns {
		if !matched[i] {
			unmatched = append(unmatched, p.String())
		}
	}
	if len(unmatched) > 0 {
		return nil, &UnmatchedError{Patterns: unmatched}
	}
	return selected, nil
}
