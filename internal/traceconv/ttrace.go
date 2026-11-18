package traceconv

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

var (
	sectionHeader  = regexp.MustCompile(`^-{4,}\s*(MODULE|CONFIG)\s+([A-Za-z0-9_]+)\s*-{4,}\s*$`)
	sectionEnd     = regexp.MustCompile(`^={4,}\s*$`)
	traceDef       = regexp.MustCompile(`(?m)^trace\s*==`)
	propDef        = regexp.MustCompile(`(?m)^_prop\s*==`)
	constantsDecl  = regexp.MustCompile(`\bCONSTANTS?\s+([A-Za-z_][A-Za-z0-9_]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_]*)*)`)
	identifierList = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	configKeyword  = regexp.MustCompile(`^([A-Z_]+)\b(.*)$`)
	separatorLine  = regexp.MustCompile(`(?m)^-{4,}\s*$`)
)

type section struct {
	keyword, name string
	body          string
}

// FromTTrace converts TLC's trace-exploration module `*_TTrace_*.tla`
// (`-generateSpecTE`): the records of `trace` in module <M>_TETrace are the
// states, the CONFIG section's constants the parameters, and the identifiers
// <M>_TEConstants declares are model values. The module names no action.
func FromTTrace(data []byte) (*tracev0.Trace, error) {
	sections := splitSections(string(data))
	if len(sections) == 0 || sections[0].keyword != "MODULE" {
		return nil, fmt.Errorf("the document starts with no module")
	}
	main := sections[0].name
	spec, _, ok := strings.Cut(main, "_TTrace_")
	if !ok {
		return nil, fmt.Errorf("module %q is not a trace-exploration module", main)
	}
	modelValues := map[string]bool{}
	if constants, ok := find(sections, "MODULE", spec+"_TEConstants"); ok {
		for _, decl := range constantsDecl.FindAllStringSubmatch(constants.body, -1) {
			for _, name := range identifierList.FindAllString(decl[1], -1) {
				modelValues[name] = true
			}
		}
	}
	isModelValue := func(name string) bool { return modelValues[name] }

	traceModule, ok := find(sections, "MODULE", spec+"_TETrace")
	if !ok {
		return nil, fmt.Errorf("the trace is not written in the module: no module %s_TETrace", spec)
	}
	trace := &tracev0.Trace{Meta: &tracev0.TraceMeta{Format: tracev0.NativeFormat_NATIVE_FORMAT_TLC_TTRACE}}
	if err := readStates(trace, traceModule.body, isModelValue); err != nil {
		return nil, err
	}
	if config, ok := find(sections, "CONFIG", main); ok {
		params, err := configConstants(config.body, isModelValue)
		if err != nil {
			return nil, err
		}
		trace.Param = params
	}
	if loc := propDef.FindStringIndex(sections[0].body); loc != nil {
		if !strings.HasPrefix(strings.TrimSpace(sections[0].body[loc[1]:]), "~<>[]") {
			return nil, fmt.Errorf("_prop is not the stuttering form ~<>[](...); a lasso back to an earlier state has no reading yet")
		}
		trace.Stuttering = true
	}
	written, err := canon.Written(trace)
	if err != nil {
		return nil, fmt.Errorf("the TTrace trace: %w", err)
	}
	return written, nil
}

func readStates(trace *tracev0.Trace, body string, isModelValue ModelValues) error {
	loc := traceDef.FindStringIndex(body)
	if loc == nil {
		return fmt.Errorf("module _TETrace defines no trace")
	}
	text := body[loc[1]:]
	if end := separatorLine.FindStringIndex(text); end != nil {
		text = text[:end[0]]
	}
	if strings.HasPrefix(strings.TrimSpace(text), "IODeserialize") {
		return fmt.Errorf("the trace is not written in the module: it is read from a binary file by IODeserialize")
	}
	value, err := ParseValue(text, isModelValue)
	if err != nil {
		return fmt.Errorf("reading trace: %w", err)
	}
	records := value.GetSequenceValue().GetElement()
	if value.GetSequenceValue() == nil || len(records) == 0 {
		return fmt.Errorf("trace is not a non-empty sequence of records")
	}
	for i, r := range records {
		fields := r.GetRecordValue().GetField()
		if r.GetRecordValue() == nil {
			return fmt.Errorf("element %d of trace is not a record", i+1)
		}
		names := slices.Sorted(maps.Keys(fields))
		if i == 0 {
			trace.Variable = names
		} else if !slices.Equal(names, trace.Variable) {
			return fmt.Errorf("record %d of trace has the fields %v, not %v", i+1, names, trace.Variable)
		}
		trace.State = append(trace.State, &tracev0.State{Variable: fields})
	}
	return nil
}

// configConstants reads the assignments under CONSTANT and CONSTANTS, leaving
// out substitutions and the model values' `p = p` declarations.
func configConstants(body string, isModelValue ModelValues) (map[string]*tracev0.Value, error) {
	params := map[string]*tracev0.Value{}
	inConstants := false
	for _, line := range strings.Split(body, "\n") {
		entry := line
		if m := configKeyword.FindStringSubmatch(line); m != nil {
			inConstants = m[1] == "CONSTANT" || m[1] == "CONSTANTS"
			entry = m[2]
		}
		entry = strings.TrimSpace(entry)
		if !inConstants || entry == "" || strings.Contains(entry, "<-") {
			continue
		}
		name, valueText, ok := strings.Cut(entry, "=")
		if !ok {
			return nil, fmt.Errorf("CONFIG: %q is not an assignment", entry)
		}
		name, valueText = strings.TrimSpace(name), strings.TrimSpace(valueText)
		if valueText == name && isModelValue(name) {
			continue
		}
		v, err := ParseValue(valueText, isModelValue)
		if err != nil {
			return nil, fmt.Errorf("CONFIG: constant %s: %w", name, err)
		}
		params[name] = v
	}
	return params, nil
}

func find(sections []section, keyword, name string) (section, bool) {
	i := slices.IndexFunc(sections, func(s section) bool { return s.keyword == keyword && s.name == name })
	if i < 0 {
		return section{}, false
	}
	return sections[i], true
}

// splitSections returns the modules and configurations from their header
// line to their `====` line, with comments removed; the text between them is
// free prose and is not read.
func splitSections(text string) []section {
	var sections []section
	var current *section
	var body []string
	for _, line := range strings.Split(text, "\n") {
		if current == nil {
			if m := sectionHeader.FindStringSubmatch(line); m != nil {
				current = &section{keyword: m[1], name: m[2]}
				body = nil
			}
			continue
		}
		if sectionEnd.MatchString(line) {
			current.body = stripComments(strings.Join(body, "\n"))
			sections = append(sections, *current)
			current = nil
			continue
		}
		body = append(body, line)
	}
	return sections
}

// stripComments removes `\*` line comments and nested `(* *)` comments
// outside string literals, keeping line breaks.
func stripComments(text string) string {
	var b strings.Builder
	depth := 0
	inString := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		next := byte(0)
		if i+1 < len(text) {
			next = text[i+1]
		}
		switch {
		case inString:
			b.WriteByte(c)
			if c == '\\' && next != 0 {
				b.WriteByte(next)
				i++
			} else if c == '"' {
				inString = false
			}
		case depth > 0:
			switch {
			case c == '(' && next == '*':
				depth++
				i++
			case c == '*' && next == ')':
				depth--
				i++
			case c == '\n':
				b.WriteByte(c)
			}
		case c == '(' && next == '*':
			depth = 1
			i++
		case c == '\\' && next == '*':
			for i < len(text) && text[i] != '\n' {
				i++
			}
			if i < len(text) {
				b.WriteByte('\n')
			}
		case c == '"':
			inString = true
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
