// Package traceconv converts the tools' native trace documents into
// daidalos.trace.v0.Trace in written form (D-057, D-064): TLC's
// `-dumpTrace json` file, TLC's trace-exploration module and Apalache's ITF,
// plus the reading of TLA+ values as TLC prints them, which the converter of
// TLC's `-tool` output shares.
package traceconv

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

// ModelValues decides whether an unquoted identifier other than TRUE and
// FALSE is a model value; an identifier it rejects is refused.
type ModelValues func(name string) bool

func AnyIdentifier(string) bool { return true }

// ParseValue reads one TLA+ value as TLC prints it: integers, strings,
// Booleans, model values, `{...}` sets, `<<...>>` sequences, `[f |-> v]`
// records and `(k :> v @@ ...)` functions. The value is not yet canonical.
func ParseValue(text string, modelValues ModelValues) (*tracev0.Value, error) {
	p := &valueParser{text: text, modelValues: modelValues}
	if err := p.advance(); err != nil {
		return nil, err
	}
	v, err := p.expression()
	if err != nil {
		return nil, err
	}
	if p.tok.kind != tokEnd {
		return nil, p.errorf("unexpected %q after the value", p.tok.text)
	}
	return v, nil
}

type tokenKind int

const (
	tokEnd tokenKind = iota
	tokInt
	tokString
	tokIdent
	tokPunct
)

type token struct {
	kind tokenKind
	text string
	at   int
}

type valueParser struct {
	text        string
	pos         int
	tok         token
	modelValues ModelValues
}

var punctuation = []string{"<<", ">>", "|->", ":>", "@@", "{", "}", "[", "]", "(", ")", ","}

func (p *valueParser) errorf(format string, a ...any) error {
	return fmt.Errorf("value at offset %d: %s", p.tok.at, fmt.Sprintf(format, a...))
}

func (p *valueParser) advance() error {
	for p.pos < len(p.text) && unicode.IsSpace(rune(p.text[p.pos])) {
		p.pos++
	}
	start := p.pos
	if p.pos == len(p.text) {
		p.tok = token{kind: tokEnd, at: start}
		return nil
	}
	rest := p.text[p.pos:]
	c := rest[0]
	switch {
	case c == '"':
		s, n, err := unquote(rest)
		if err != nil {
			p.tok = token{at: start}
			return p.errorf("%v", err)
		}
		p.pos += n
		p.tok = token{kind: tokString, text: s, at: start}
		return nil
	case isDigit(c) || (c == '-' && len(rest) > 1 && isDigit(rest[1])):
		n := 1
		for n < len(rest) && isDigit(rest[n]) {
			n++
		}
		p.pos += n
		p.tok = token{kind: tokInt, text: rest[:n], at: start}
		return nil
	case isIdentStart(c):
		n := 1
		for n < len(rest) && isIdentPart(rest[n]) {
			n++
		}
		p.pos += n
		p.tok = token{kind: tokIdent, text: rest[:n], at: start}
		return nil
	}
	for _, punct := range punctuation {
		if strings.HasPrefix(rest, punct) {
			p.pos += len(punct)
			p.tok = token{kind: tokPunct, text: punct, at: start}
			return nil
		}
	}
	p.tok = token{at: start}
	return p.errorf("unexpected character %q", c)
}

func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isIdentPart(c byte) bool  { return isIdentStart(c) || isDigit(c) }

// unquote reads a string literal at the start of s and returns its value and
// the number of bytes it spans.
func unquote(s string) (string, int, error) {
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '"':
			return b.String(), i + 1, nil
		case '\\':
			if i+1 == len(s) {
				return "", 0, fmt.Errorf("string ends inside an escape")
			}
			i++
			switch s[i] {
			case '"', '\\':
				b.WriteByte(s[i])
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'f':
				b.WriteByte('\f')
			default:
				return "", 0, fmt.Errorf("unknown escape \\%c in a string", s[i])
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return "", 0, fmt.Errorf("string is not closed")
}

func (p *valueParser) is(punct string) bool {
	return p.tok.kind == tokPunct && p.tok.text == punct
}

func (p *valueParser) expect(punct string) error {
	if !p.is(punct) {
		return p.errorf("expected %q, found %q", punct, p.tok.text)
	}
	return p.advance()
}

// expression is a value, or a function written as `k :> v @@ k :> v`.
func (p *valueParser) expression() (*tracev0.Value, error) {
	first, err := p.primary()
	if err != nil {
		return nil, err
	}
	if !p.is(":>") {
		return first, nil
	}
	f := &tracev0.FunctionValue{}
	key := first
	for {
		if err := p.expect(":>"); err != nil {
			return nil, err
		}
		result, err := p.primary()
		if err != nil {
			return nil, err
		}
		f.Entry = append(f.Entry, &tracev0.FunctionEntry{Key: key, Value: result})
		if !p.is("@@") {
			break
		}
		if err := p.advance(); err != nil {
			return nil, err
		}
		if key, err = p.primary(); err != nil {
			return nil, err
		}
	}
	return &tracev0.Value{Kind: &tracev0.Value_FunctionValue{FunctionValue: f}}, nil
}

func (p *valueParser) primary() (*tracev0.Value, error) {
	tok := p.tok
	switch tok.kind {
	case tokInt:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return canon.Integer(tok.text)
	case tokString:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: tok.text}}, nil
	case tokIdent:
		if err := p.advance(); err != nil {
			return nil, err
		}
		switch tok.text {
		case "TRUE", "FALSE":
			return &tracev0.Value{Kind: &tracev0.Value_BoolValue{BoolValue: tok.text == "TRUE"}}, nil
		}
		if !p.modelValues(tok.text) {
			return nil, fmt.Errorf("value at offset %d: identifier %q is not a declared model value", tok.at, tok.text)
		}
		return &tracev0.Value{Kind: &tracev0.Value_ModelValue{ModelValue: tok.text}}, nil
	case tokPunct:
		switch tok.text {
		case "{":
			elements, err := p.list("{", "}")
			if err != nil {
				return nil, err
			}
			return canon.Set(elements...), nil
		case "<<":
			elements, err := p.list("<<", ">>")
			if err != nil {
				return nil, err
			}
			return canon.Sequence(elements...), nil
		case "[":
			return p.record()
		case "(":
			if err := p.advance(); err != nil {
				return nil, err
			}
			v, err := p.expression()
			if err != nil {
				return nil, err
			}
			return v, p.expect(")")
		}
	}
	if tok.kind == tokEnd {
		return nil, p.errorf("the value ends early")
	}
	return nil, p.errorf("unexpected %q", tok.text)
}

func (p *valueParser) list(open, closing string) ([]*tracev0.Value, error) {
	if err := p.expect(open); err != nil {
		return nil, err
	}
	var elements []*tracev0.Value
	if p.is(closing) {
		return elements, p.advance()
	}
	for {
		v, err := p.expression()
		if err != nil {
			return nil, err
		}
		elements = append(elements, v)
		if !p.is(",") {
			break
		}
		if err := p.advance(); err != nil {
			return nil, err
		}
	}
	return elements, p.expect(closing)
}

func (p *valueParser) record() (*tracev0.Value, error) {
	if err := p.expect("["); err != nil {
		return nil, err
	}
	fields := map[string]*tracev0.Value{}
	for {
		if p.tok.kind != tokIdent {
			return nil, p.errorf("expected a field name, found %q", p.tok.text)
		}
		name := p.tok.text
		if _, dup := fields[name]; dup {
			return nil, p.errorf("field %q appears twice", name)
		}
		if err := p.advance(); err != nil {
			return nil, err
		}
		if err := p.expect("|->"); err != nil {
			return nil, err
		}
		v, err := p.expression()
		if err != nil {
			return nil, err
		}
		fields[name] = v
		if !p.is(",") {
			break
		}
		if err := p.advance(); err != nil {
			return nil, err
		}
	}
	return canon.Record(fields), p.expect("]")
}
