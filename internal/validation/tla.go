package validation

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"
)

// tlaModule is what the rules read from a module's text without parsing it:
// the module names it extends and instantiates, its named assumptions, and
// the names of the modules nested inside it.
type tlaModule struct {
	references  []moduleReference
	assumptions []string
	inner       map[string]bool
}

type moduleReference struct {
	keyword string
	name    string
	line    int
}

var (
	moduleHeader  = regexp.MustCompile(`-{4,}\s*MODULE\s+([A-Za-z0-9_]+)\s*-{4,}`)
	extendsClause = regexp.MustCompile(`\bEXTENDS\s+([A-Za-z0-9_]+(?:\s*,\s*[A-Za-z0-9_]+)*)`)
	instanceOf    = regexp.MustCompile(`\bINSTANCE\s+([A-Za-z0-9_]+)`)
	namedAssume   = regexp.MustCompile(`\b(?:ASSUME|ASSUMPTION)\s+([A-Za-z0-9_]+)\s*==(?:[^=]|$)`)
	identifier    = regexp.MustCompile(`[A-Za-z0-9_]+`)
)

// scanModule reads the text from the first module header on, with comments
// and strings blanked out, so that a PlusCal algorithm or a word in a comment
// is not read as a reference.
func scanModule(text []byte) *tlaModule {
	code := blankCommentsAndStrings(text)
	m := &tlaModule{inner: map[string]bool{}}
	headers := moduleHeader.FindAllSubmatchIndex(code, -1)
	if len(headers) == 0 {
		return m
	}
	start := headers[0][0]
	for _, h := range headers[1:] {
		m.inner[string(code[h[2]:h[3]])] = true
	}
	body := code[start:]
	for _, match := range extendsClause.FindAllSubmatchIndex(body, -1) {
		names := body[match[2]:match[3]]
		for _, n := range identifier.FindAllIndex(names, -1) {
			m.references = append(m.references, moduleReference{keyword: "EXTENDS", name: string(names[n[0]:n[1]]), line: lineAt(code, start+match[2]+n[0])})
		}
	}
	for _, match := range instanceOf.FindAllSubmatchIndex(body, -1) {
		m.references = append(m.references, moduleReference{keyword: "INSTANCE", name: string(body[match[2]:match[3]]), line: lineAt(code, start+match[2])})
	}
	for _, match := range namedAssume.FindAllSubmatch(body, -1) {
		m.assumptions = append(m.assumptions, string(match[1]))
	}
	return m
}

func lineAt(text []byte, offset int) int {
	return bytes.Count(text[:offset], []byte("\n")) + 1
}

// NamedAssumption is a named ASSUME and the range of its expression as TLC
// prints a location: lines and columns from 1, the last character included.
type NamedAssumption struct {
	Name        string
	BeginLine   int
	BeginColumn int
	EndLine     int
	EndColumn   int
}

var assumeDefinition = regexp.MustCompile(`\b(?:ASSUME|ASSUMPTION)\s+([A-Za-z0-9_]+)\s*==`)

// NamedAssumptions reads the name of the module a text declares and the
// range of each named assumption's expression, which runs to the last
// character before the next line that starts in column 1.
func NamedAssumptions(text []byte) (string, []NamedAssumption) {
	code := blankCommentsAndStrings(text)
	content := blankComments(text)
	header := moduleHeader.FindSubmatchIndex(code)
	if header == nil {
		return "", nil
	}
	module := string(code[header[2]:header[3]])
	var found []NamedAssumption
	for _, m := range assumeDefinition.FindAllSubmatchIndex(code[header[1]:], -1) {
		after := header[1] + m[1]
		if after < len(code) && code[after] == '=' {
			continue
		}
		begin, end, ok := expressionRange(content, after)
		if !ok {
			continue
		}
		a := NamedAssumption{Name: string(code[header[1]+m[2] : header[1]+m[3]])}
		a.BeginLine, a.BeginColumn = position(text, begin)
		a.EndLine, a.EndColumn = position(text, end)
		found = append(found, a)
	}
	return module, found
}

func expressionRange(content []byte, from int) (int, int, bool) {
	begin := from
	for begin < len(content) && isBlank(content[begin]) {
		begin++
	}
	if begin == len(content) {
		return 0, 0, false
	}
	stop := len(content)
	for i := begin; i < len(content); i++ {
		if content[i] == '\n' && i+1 < len(content) && !isBlank(content[i+1]) {
			stop = i
			break
		}
	}
	end := stop - 1
	for end > begin && isBlank(content[end]) {
		end--
	}
	return begin, end, true
}

func isBlank(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func position(text []byte, offset int) (int, int) {
	lineStart := bytes.LastIndexByte(text[:offset], '\n') + 1
	return lineAt(text, offset), utf8.RuneCount(text[lineStart:offset]) + 1
}

// blankCommentsAndStrings replaces every character of a comment (`\*` to the
// end of the line, nested `(* *)`) and of a string literal by a space,
// keeping line breaks, so that offsets and line numbers stay those of the
// text.
func blankCommentsAndStrings(text []byte) []byte {
	return blank(text, true)
}

func blankComments(text []byte) []byte {
	return blank(text, false)
}

func blank(text []byte, stringsToo bool) []byte {
	out := bytes.Clone(text)
	erase := func(from, to int) {
		for i := from; i < to && i < len(out); i++ {
			if out[i] != '\n' {
				out[i] = ' '
			}
		}
	}
	next := func(i int) byte {
		if i+1 < len(out) {
			return out[i+1]
		}
		return 0
	}
	depth := 0
	for i := 0; i < len(out); i++ {
		c := out[i]
		switch {
		case depth > 0:
			switch {
			case c == '(' && next(i) == '*':
				depth++
				erase(i, i+2)
				i++
			case c == '*' && next(i) == ')':
				depth--
				erase(i, i+2)
				i++
			default:
				erase(i, i+1)
			}
		case c == '(' && next(i) == '*':
			depth = 1
			erase(i, i+2)
			i++
		case c == '\\' && next(i) == '*':
			end := bytes.IndexByte(out[i:], '\n')
			if end < 0 {
				end = len(out) - i
			}
			erase(i, i+end)
			i += end - 1
		case c == '"':
			end := closingQuote(out, i+1)
			if stringsToo {
				erase(i, end+1)
			}
			i = end
		}
	}
	return out
}

// closingQuote is the index of the quote that ends the string opened before
// from, or the end of its line when it is not closed.
func closingQuote(text []byte, from int) int {
	for i := from; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '"':
			return i
		case '\n':
			return i - 1
		}
	}
	return len(text) - 1
}

// sanyMessage is SANY's report on one line: the errors and where they are,
// without the banner, the progress lines, the parser's stack and the repeats.
func sanyMessage(report string) string {
	var kept []string
	seen := map[string]bool{}
	for _, line := range strings.Split(report, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || seen[line] || sanyNoise(line) {
			continue
		}
		seen[line] = true
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return "SANY reported no error and exited with a failure"
	}
	return strings.Join(kept, "; ")
}

var sanyNoisePrefixes = []string{
	"****** SANY2", "Parsing file ", "Semantic processing of module ", "Linting of module ",
	"Residual stack trace follows:", "Fatal errors while parsing TLA+ spec", "*** Errors:", "Semantic errors:",
}

var parserStackLine = regexp.MustCompile(`starting at line \d+, column \d+\.$`)

func sanyNoise(line string) bool {
	for _, p := range sanyNoisePrefixes {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return parserStackLine.MatchString(line)
}
