// Package jsonform writes a protobuf message in the two JSON forms
// daidalos.trace.v0 defines for every message of the daidalos packages: the
// canonical JSON a digest is taken over (RFC 8785 over the proto3 JSON
// mapping) and the stable layout of a file a program writes.
package jsonform

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Canonical is the RFC 8785 serialisation of the message's proto3 JSON
// mapping: lowerCamelCase names, default values omitted, 64-bit integers as
// decimal strings, enums by name, no whitespace, object keys sorted by their
// UTF-16 code units.
func Canonical(m proto.Message) ([]byte, error) {
	n, err := encodeMessage(m.ProtoReflect())
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	n.writeCanonical(&out)
	return out.Bytes(), nil
}

// Stable is the stable layout: the same mapping with fields in field-number
// order, map entries sorted by key, two-space indent, `": "` after each key
// and one final newline, so that two writes of one message give one byte
// sequence.
func Stable(m proto.Message) ([]byte, error) {
	return StableInline(m, "")
}

// StableInline is the stable layout, except that every message of the type
// inline is written as its canonical JSON on one line.
func StableInline(m proto.Message, inline protoreflect.FullName) ([]byte, error) {
	n, err := encodeMessage(m.ProtoReflect())
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	n.writeStable(&out, 0, inline)
	out.WriteByte('\n')
	return out.Bytes(), nil
}

func Write(w io.Writer, m proto.Message) error {
	data, err := Stable(m)
	if err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("writing %s: %w", m.ProtoReflect().Descriptor().FullName(), err)
	}
	return nil
}

type kind int

const (
	kindObject kind = iota
	kindArray
	kindString
	kindLiteral
)

// node is one JSON value; an object keeps its members in the order the
// stable layout writes them.
type node struct {
	kind    kind
	keys    []string
	members []*node
	text    string
	// message is the type of the message an object encodes, if any.
	message protoreflect.FullName
}

func encodeMessage(m protoreflect.Message) (*node, error) {
	desc := m.Descriptor()
	if strings.HasPrefix(string(desc.FullName()), "google.protobuf.") {
		return encodeWellKnown(m.Interface())
	}
	obj := &node{kind: kindObject, message: desc.FullName()}
	fields := desc.Fields()
	ordered := make([]protoreflect.FieldDescriptor, 0, fields.Len())
	for i := range fields.Len() {
		ordered = append(ordered, fields.Get(i))
	}
	slices.SortFunc(ordered, func(a, b protoreflect.FieldDescriptor) int { return cmp.Compare(a.Number(), b.Number()) })
	for _, fd := range ordered {
		if !m.Has(fd) {
			continue
		}
		value, err := encodeField(fd, m.Get(fd))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fd.FullName(), err)
		}
		obj.keys = append(obj.keys, fd.JSONName())
		obj.members = append(obj.members, value)
	}
	return obj, nil
}

func encodeField(fd protoreflect.FieldDescriptor, v protoreflect.Value) (*node, error) {
	switch {
	case fd.IsMap():
		return encodeMap(fd, v.Map())
	case fd.IsList():
		list := v.List()
		arr := &node{kind: kindArray}
		for i := range list.Len() {
			item, err := encodeSingular(fd, list.Get(i))
			if err != nil {
				return nil, err
			}
			arr.members = append(arr.members, item)
		}
		return arr, nil
	default:
		return encodeSingular(fd, v)
	}
}

func encodeMap(fd protoreflect.FieldDescriptor, m protoreflect.Map) (*node, error) {
	keys := make([]protoreflect.MapKey, 0, m.Len())
	m.Range(func(k protoreflect.MapKey, _ protoreflect.Value) bool {
		keys = append(keys, k)
		return true
	})
	slices.SortFunc(keys, compareMapKeys)
	obj := &node{kind: kindObject}
	for _, k := range keys {
		value, err := encodeSingular(fd.MapValue(), m.Get(k))
		if err != nil {
			return nil, err
		}
		obj.keys = append(obj.keys, k.String())
		obj.members = append(obj.members, value)
	}
	return obj, nil
}

func compareMapKeys(a, b protoreflect.MapKey) int {
	switch x := a.Interface().(type) {
	case string:
		return strings.Compare(x, b.String())
	case bool:
		return cmp.Compare(boolRank(x), boolRank(b.Bool()))
	case int32, int64:
		return cmp.Compare(a.Int(), b.Int())
	default:
		return cmp.Compare(a.Uint(), b.Uint())
	}
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func encodeSingular(fd protoreflect.FieldDescriptor, v protoreflect.Value) (*node, error) {
	switch fd.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return encodeMessage(v.Message())
	case protoreflect.BoolKind:
		return &node{kind: kindLiteral, text: strconv.FormatBool(v.Bool())}, nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return &node{kind: kindLiteral, text: strconv.FormatInt(v.Int(), 10)}, nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return &node{kind: kindLiteral, text: strconv.FormatUint(v.Uint(), 10)}, nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return &node{kind: kindString, text: strconv.FormatInt(v.Int(), 10)}, nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return &node{kind: kindString, text: strconv.FormatUint(v.Uint(), 10)}, nil
	case protoreflect.StringKind:
		if !utf8.ValidString(v.String()) {
			return nil, fmt.Errorf("string %q is not valid UTF-8", v.String())
		}
		return &node{kind: kindString, text: v.String()}, nil
	case protoreflect.BytesKind:
		return &node{kind: kindString, text: base64.StdEncoding.EncodeToString(v.Bytes())}, nil
	case protoreflect.EnumKind:
		if ev := fd.Enum().Values().ByNumber(v.Enum()); ev != nil {
			return &node{kind: kindString, text: string(ev.Name())}, nil
		}
		return &node{kind: kindLiteral, text: strconv.FormatInt(int64(v.Enum()), 10)}, nil
	default:
		return nil, fmt.Errorf("field kind %s has no canonical JSON: no daidalos schema holds a floating-point field", fd.Kind())
	}
}

// encodeWellKnown takes protojson's mapping of a well-known type, whose JSON
// form is not the generic one.
func encodeWellKnown(m proto.Message) (*node, error) {
	data, err := protojson.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encoding %s: %w", m.ProtoReflect().Descriptor().FullName(), err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return decodeNode(dec)
}

func decodeNode(dec *json.Decoder) (*node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		n := &node{kind: kindObject}
		if t == '[' {
			n.kind = kindArray
		}
		for dec.More() {
			if n.kind == kindObject {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("object key %v is not a string", keyTok)
				}
				n.keys = append(n.keys, key)
			}
			member, err := decodeNode(dec)
			if err != nil {
				return nil, err
			}
			n.members = append(n.members, member)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return n, nil
	case string:
		return &node{kind: kindString, text: t}, nil
	case json.Number:
		if strings.ContainsAny(t.String(), ".eE") {
			return nil, fmt.Errorf("number %s is not an integer", t)
		}
		return &node{kind: kindLiteral, text: t.String()}, nil
	case bool:
		return &node{kind: kindLiteral, text: strconv.FormatBool(t)}, nil
	default:
		return &node{kind: kindLiteral, text: "null"}, nil
	}
}

func (n *node) writeCanonical(out *bytes.Buffer) {
	switch n.kind {
	case kindObject:
		order := make([]int, len(n.keys))
		for i := range order {
			order[i] = i
		}
		slices.SortFunc(order, func(a, b int) int { return compareUTF16(n.keys[a], n.keys[b]) })
		out.WriteByte('{')
		for i, idx := range order {
			if i > 0 {
				out.WriteByte(',')
			}
			writeString(out, n.keys[idx])
			out.WriteByte(':')
			n.members[idx].writeCanonical(out)
		}
		out.WriteByte('}')
	case kindArray:
		out.WriteByte('[')
		for i, m := range n.members {
			if i > 0 {
				out.WriteByte(',')
			}
			m.writeCanonical(out)
		}
		out.WriteByte(']')
	case kindString:
		writeString(out, n.text)
	case kindLiteral:
		out.WriteString(n.text)
	}
}

func (n *node) writeStable(out *bytes.Buffer, depth int, inline protoreflect.FullName) {
	if inline != "" && n.message == inline {
		n.writeCanonical(out)
		return
	}
	switch n.kind {
	case kindObject, kindArray:
		open, closing := byte('{'), byte('}')
		if n.kind == kindArray {
			open, closing = '[', ']'
		}
		out.WriteByte(open)
		if len(n.members) == 0 {
			out.WriteByte(closing)
			return
		}
		for i, m := range n.members {
			if i > 0 {
				out.WriteByte(',')
			}
			out.WriteByte('\n')
			indent(out, depth+1)
			if n.kind == kindObject {
				writeString(out, n.keys[i])
				out.WriteString(": ")
			}
			m.writeStable(out, depth+1, inline)
		}
		out.WriteByte('\n')
		indent(out, depth)
		out.WriteByte(closing)
	case kindString:
		writeString(out, n.text)
	case kindLiteral:
		out.WriteString(n.text)
	}
}

func indent(out *bytes.Buffer, depth int) {
	for range depth {
		out.WriteString("  ")
	}
}

// writeString escapes as RFC 8785 requires: the quote, the backslash and the
// control characters only, with the two-character forms where JSON has them.
func writeString(out *bytes.Buffer, s string) {
	out.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\b':
			out.WriteString(`\b`)
		case '\t':
			out.WriteString(`\t`)
		case '\n':
			out.WriteString(`\n`)
		case '\f':
			out.WriteString(`\f`)
		case '\r':
			out.WriteString(`\r`)
		default:
			if r < 0x20 {
				fmt.Fprintf(out, `\u%04x`, r)
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
}

func compareUTF16(a, b string) int {
	return slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b)))
}
