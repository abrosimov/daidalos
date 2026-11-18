package validation

import (
	"fmt"
	"unicode"
)

// Configuration holds the facts of a TLC configuration file that validation
// reads; every other keyword is recognised only so that its values are not
// taken for these.
type Configuration struct {
	Invariants []string
	Properties []string
	Symmetry   string
	// CheckDeadlock is nil when the file does not set CHECK_DEADLOCK, which
	// leaves TLC's default: deadlock is checked.
	CheckDeadlock *bool
}

type ConfigurationError struct {
	Line    int
	Message string
}

func (e *ConfigurationError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

type section int

const (
	sectionNone section = iota
	sectionSkipped
	sectionNames
	sectionInvariants
	sectionProperties
	sectionOneName
	sectionSymmetry
	sectionCheckDeadlock
)

// The keywords of tlc2.tool.impl.ModelConfig in the 1.8.0 line. A constant's
// value is TLA+ syntax that validation does not need, so it is skipped.
var configurationKeywords = map[string]section{
	"CONSTANT":           sectionSkipped,
	"CONSTANTS":          sectionSkipped,
	"CONSTRAINT":         sectionNames,
	"CONSTRAINTS":        sectionNames,
	"ACTION_CONSTRAINT":  sectionNames,
	"ACTION_CONSTRAINTS": sectionNames,
	"INVARIANT":          sectionInvariants,
	"INVARIANTS":         sectionInvariants,
	"PROPERTY":           sectionProperties,
	"PROPERTIES":         sectionProperties,
	"POSTCONDITION":      sectionNames,
	"POSTCONDITIONS":     sectionNames,
	"_PERIODIC":          sectionNames,
	"_RL_REWARD":         sectionNames,
	"_POSSIBLE":          sectionNames,
	"INIT":               sectionOneName,
	"NEXT":               sectionOneName,
	"SPECIFICATION":      sectionOneName,
	"VIEW":               sectionOneName,
	"ALIAS":              sectionOneName,
	"SYMMETRY":           sectionSymmetry,
	"CHECK_DEADLOCK":     sectionCheckDeadlock,
}

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenString
	tokenSymbol
)

type token struct {
	kind tokenKind
	text string
	line int
}

// ParseConfiguration refuses what TLC's ModelConfig refuses in the keywords
// validation needs, so that a refused file is never read for its facts.
func ParseConfiguration(data []byte) (*Configuration, error) {
	tokens, err := tokenize(string(data))
	if err != nil {
		return nil, err
	}
	var (
		cfg     Configuration
		current section
		keyword string
		values  int
		given   = map[string]bool{}
	)
	closeSection := func(line int) error {
		if (current == sectionOneName || current == sectionSymmetry || current == sectionCheckDeadlock) && values == 0 {
			return &ConfigurationError{Line: line, Message: keyword + " is given no value"}
		}
		return nil
	}
	for _, t := range tokens {
		if s, ok := configurationKeywords[t.text]; ok && t.kind == tokenWord {
			if err := closeSection(t.line); err != nil {
				return nil, err
			}
			if s == sectionOneName || s == sectionSymmetry || s == sectionCheckDeadlock {
				if given[t.text] {
					return nil, &ConfigurationError{Line: t.line, Message: t.text + " is given twice"}
				}
				given[t.text] = true
			}
			current, keyword, values = s, t.text, 0
			continue
		}
		if current == sectionNone {
			return nil, &ConfigurationError{Line: t.line, Message: fmt.Sprintf("%q comes before any keyword", t.text)}
		}
		if current == sectionSkipped {
			continue
		}
		if t.kind != tokenWord {
			return nil, &ConfigurationError{Line: t.line, Message: fmt.Sprintf("%s takes names, not %q", keyword, t.text)}
		}
		if values > 0 && (current == sectionOneName || current == sectionSymmetry || current == sectionCheckDeadlock) {
			return nil, &ConfigurationError{Line: t.line, Message: fmt.Sprintf("%s takes one value, and %q is a second", keyword, t.text)}
		}
		values++
		switch current {
		case sectionInvariants:
			cfg.Invariants = append(cfg.Invariants, t.text)
		case sectionProperties:
			cfg.Properties = append(cfg.Properties, t.text)
		case sectionSymmetry:
			cfg.Symmetry = t.text
		case sectionCheckDeadlock:
			switch t.text {
			case "TRUE":
				on := true
				cfg.CheckDeadlock = &on
			case "FALSE":
				off := false
				cfg.CheckDeadlock = &off
			default:
				return nil, &ConfigurationError{Line: t.line, Message: fmt.Sprintf("CHECK_DEADLOCK takes TRUE or FALSE, not %q", t.text)}
			}
		}
	}
	lastLine := 1
	if len(tokens) > 0 {
		lastLine = tokens[len(tokens)-1].line
	}
	if err := closeSection(lastLine); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// tokenize splits a configuration into words, strings and single symbols,
// dropping TLA+ comments: `\*` to the end of the line and nested `(* *)`.
func tokenize(src string) ([]token, error) {
	runes := []rune(src)
	var tokens []token
	line := 1
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case r == '\n':
			line++
			i++
		case unicode.IsSpace(r):
			i++
		case r == '\\' && i+1 < len(runes) && runes[i+1] == '*':
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
		case r == '(' && i+1 < len(runes) && runes[i+1] == '*':
			start := line
			depth := 0
			for {
				if i+1 >= len(runes) {
					return nil, &ConfigurationError{Line: start, Message: "a comment opened here is never closed"}
				}
				switch {
				case runes[i] == '(' && runes[i+1] == '*':
					depth++
					i += 2
				case runes[i] == '*' && runes[i+1] == ')':
					depth--
					i += 2
				default:
					if runes[i] == '\n' {
						line++
					}
					i++
				}
				if depth == 0 {
					break
				}
			}
		case r == '"':
			start := line
			j := i + 1
			for ; j < len(runes) && runes[j] != '"'; j++ {
				if runes[j] == '\\' {
					j++
				}
				if j < len(runes) && runes[j] == '\n' {
					return nil, &ConfigurationError{Line: start, Message: "a string opened here is not closed on its line"}
				}
			}
			if j >= len(runes) {
				return nil, &ConfigurationError{Line: start, Message: "a string opened here is never closed"}
			}
			tokens = append(tokens, token{kind: tokenString, text: string(runes[i : j+1]), line: line})
			i = j + 1
		case isWordRune(r):
			j := i
			for j < len(runes) && isWordRune(runes[j]) {
				j++
			}
			tokens = append(tokens, token{kind: tokenWord, text: string(runes[i:j]), line: line})
			i = j
		default:
			tokens = append(tokens, token{kind: tokenSymbol, text: string(r), line: line})
			i++
		}
	}
	return tokens, nil
}

func isWordRune(r rune) bool {
	return r == '_' || r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r))
}
