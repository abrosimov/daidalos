package validation

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// Reading is how a manifest was read: the file, both revisions, and every
// warning and ignored key of a manifest newer than the reader (D-072).
type Reading struct {
	File             string
	ManifestRevision uint32
	ReaderRevision   uint32
	// Warnings are in the order of the file; each is an unknown key the
	// reader ignored.
	Warnings []Finding
	// IgnoredKeys are the warned keys by their path in the file, such as
	// checks[2].fooBar, in the order of the file.
	IgnoredKeys []string
}

var (
	hujsonPosition = regexp.MustCompile(`^hujson: line (\d+), column (\d+): (.*)$`)
	modelMajor     = regexp.MustCompile(`^daidalos\.model\.v[0-9]+$`)
	plainKey       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// oneLine keeps a finding on its line whatever text it quotes (D-059).
	oneLine = strings.NewReplacer("\n", `\n`, "\r", `\r`)
)

// jwccReader reads daidalos.jsonc as D-074 states: a walk over hujson's
// syntax tree against the descriptor of the generated type finds unknown
// keys, proto field names, enum numbers, unknown enum names, nulls and
// duplicate keys with their positions; the protobuf JSON reader then reads
// the standardised text with unknown fields refused.
type jwccReader struct {
	text     []byte
	newer    bool
	reading  Reading
	findings []Finding
	// blanks are the byte ranges of the warned keys and of the commas their
	// removal leaves without a neighbour, cleared from the standardised text.
	blanks [][2]int
}

// readJWCC returns the manifest, or nil with the findings that stopped the
// reading. The reading is returned either way.
func readJWCC(data []byte) (*modelv0.Manifest, Reading, []Finding) {
	r := &jwccReader{text: data, reading: Reading{File: ManifestFile, ReaderRevision: ManifestRevision}}
	// hujson's tree aliases the bytes it parses, and standardising blanks
	// them in place.
	tree, err := hujson.Parse(bytes.Clone(data))
	if err != nil {
		return nil, r.reading, []Finding{syntaxFinding(data, err)}
	}
	root, ok := tree.Value.(*hujson.Object)
	if !ok {
		return nil, r.reading, []Finding{r.at(tree.StartOffset, "", "the manifest is one JSON object, {…}")}
	}
	revision, ok := r.header(root)
	if !ok {
		return nil, r.reading, r.findings
	}
	r.reading.ManifestRevision = revision
	r.newer = revision > ManifestRevision
	r.object(root, (&modelv0.Manifest{}).ProtoReflect().Descriptor(), "")
	if len(r.findings) > 0 {
		return nil, r.reading, r.findings
	}
	tree.Standardize()
	std := tree.Pack()
	for _, b := range r.blanks {
		spaceOut(std[b[0]:b[1]])
	}
	var m modelv0.Manifest
	if err := (protojson.UnmarshalOptions{}).Unmarshal(std, &m); err != nil {
		f := parseFinding(ManifestFile, err)
		f.Message = oneLine.Replace(f.Message)
		// The reader counts characters of the standardised text, in which a
		// blanked character of several bytes became as many spaces.
		if f.Line > 0 {
			f.Line, f.Column = position(data, runeOffset(std, f.Line, f.Column))
		}
		return nil, r.reading, []Finding{f}
	}
	return &m, r.reading, nil
}

// syntaxFinding is hujson's error at the author's line and column, which
// hujson counts in bytes and every other finding in characters.
func syntaxFinding(data []byte, err error) Finding {
	f := Finding{Rule: "R1", File: ManifestFile, Message: "not JWCC: " + oneLine.Replace(err.Error())}
	match := hujsonPosition.FindStringSubmatch(err.Error())
	if match == nil {
		return f
	}
	line, lineErr := strconv.Atoi(match[1])
	byteColumn, columnErr := strconv.Atoi(match[2])
	f.Message = "not JWCC: " + oneLine.Replace(match[3])
	if start := lineStart(data, line); lineErr == nil && columnErr == nil && start >= 0 && byteColumn > 0 {
		f.Line, f.Column = position(data, min(start+byteColumn-1, len(data)))
	}
	return f
}

// lineStart is the byte offset at which the line, counted from 1, starts, or
// -1 when the text has fewer lines.
func lineStart(text []byte, line int) int {
	if line < 1 {
		return -1
	}
	offset := 0
	for range line - 1 {
		i := bytes.IndexByte(text[offset:], '\n')
		if i < 0 {
			return -1
		}
		offset += i + 1
	}
	return offset
}

// runeOffset is the byte offset of the column, counted in characters from 1,
// of the line of text; the end of the text when it has no such place.
func runeOffset(text []byte, line, column int) int {
	offset := lineStart(text, line)
	if offset < 0 {
		return len(text)
	}
	for range column - 1 {
		if offset >= len(text) || text[offset] == '\n' {
			break
		}
		_, size := utf8.DecodeRune(text[offset:])
		offset += size
	}
	return offset
}

// at is a finding at the byte offset of the author's file.
func (r *jwccReader) at(offset int, field, message string) Finding {
	line, column := position(r.text, offset)
	return Finding{Rule: "R1", File: ManifestFile, Line: line, Column: column, Field: field, Message: message}
}

func (r *jwccReader) refuse(offset int, field, format string, args ...any) {
	r.findings = append(r.findings, r.at(offset, field, fmt.Sprintf(format, args...)))
}

// header reads `schema` and `revision`; a manifest that is not of this
// package and major version, or names no positive whole revision, yields one
// finding and is read no further (D-072).
func (r *jwccReader) header(root *hujson.Object) (uint32, bool) {
	schema := member(root, "schema")
	if schema == nil {
		r.findings = append(r.findings, Finding{Rule: "R1", File: ManifestFile, Field: "schema",
			Message: fmt.Sprintf("required: the package the manifest is written in, \"schema\": %q", ManifestSchema)})
		return 0, false
	}
	name, isString := stringLiteral(*schema)
	switch {
	case !isString:
		r.refuse(schema.StartOffset, "schema", "the package is a string, %q", ManifestSchema)
		return 0, false
	case name == ManifestSchema:
	case modelMajor.MatchString(name):
		r.refuse(schema.StartOffset, "schema", "%q is another major version of daidalos.model; this reader reads %s only", name, ManifestSchema)
		return 0, false
	default:
		r.refuse(schema.StartOffset, "schema", "%q is not a package this reader knows; it reads %s", name, ManifestSchema)
		return 0, false
	}
	revision := member(root, "revision")
	if revision == nil {
		r.findings = append(r.findings, Finding{Rule: "R1", File: ManifestFile, Field: "revision",
			Message: fmt.Sprintf("required: the revision of %s the manifest was written for, a positive whole number", ManifestSchema)})
		return 0, false
	}
	// ParseUint in base 10 admits digits only: no sign, fraction or exponent.
	lit, isLiteral := revision.Value.(hujson.Literal)
	n, err := strconv.ParseUint(string(lit), 10, 32)
	if !isLiteral || err != nil || n == 0 {
		r.refuse(revision.StartOffset, "revision", "%s is not a revision of %s; a revision is a positive whole number, such as %d", valueText(*revision), ManifestSchema, ManifestRevision)
		return 0, false
	}
	return uint32(n), true
}

// member is the value of the object's first member named key, or nil.
func member(obj *hujson.Object, key string) *hujson.Value {
	for i := range obj.Members {
		if name, _ := stringLiteral(obj.Members[i].Name); name == key {
			return &obj.Members[i].Value
		}
	}
	return nil
}

func stringLiteral(v hujson.Value) (string, bool) {
	lit, ok := v.Value.(hujson.Literal)
	if !ok || lit.Kind() != '"' {
		return "", false
	}
	return lit.String(), true
}

// valueText is a literal as written, or the kind of a composite value, on
// one line.
func valueText(v hujson.Value) string {
	switch v.Value.(type) {
	case *hujson.Object:
		return "an object"
	case *hujson.Array:
		return "an array"
	}
	return oneLine.Replace(string(hujson.Value{Value: v.Value}.Pack()))
}

func isNull(v hujson.Value) bool {
	lit, ok := v.Value.(hujson.Literal)
	return ok && lit.Kind() == 'n'
}

// shownKey is the key as a finding names it: as written when it is a plain
// name, quoted otherwise, so that no key can break a finding's line.
func shownKey(key string) string {
	if plainKey.MatchString(key) {
		return key
	}
	return strconv.Quote(key)
}

func keyPath(parent, key string) string {
	switch {
	case !plainKey.MatchString(key):
		return parent + "[" + strconv.Quote(key) + "]"
	case parent == "":
		return key
	}
	return parent + "." + key
}

func (r *jwccReader) object(obj *hujson.Object, md protoreflect.MessageDescriptor, path string) {
	fields := md.Fields()
	seen := map[string]int{}
	var ignored []int
	for i := range obj.Members {
		m := &obj.Members[i]
		key, _ := stringLiteral(m.Name)
		at := keyPath(path, key)
		if first, ok := seen[key]; ok {
			line, _ := position(r.text, first)
			r.refuse(m.Name.StartOffset, at, "%s is already a key of this object, at line %d; a key appears once", shownKey(key), line)
			continue
		}
		seen[key] = m.Name.StartOffset
		fd := fields.ByJSONName(key)
		if fd == nil {
			if proto := fields.ByTextName(key); proto != nil {
				r.refuse(m.Name.StartOffset, at, "%s is the proto field name; the key is its lowerCamelCase JSON name, %s", key, proto.JSONName())
				continue
			}
			if r.unknown(m.Name.StartOffset, key, at, md) {
				ignored = append(ignored, i)
			}
			continue
		}
		r.field(m.Value, fd, at)
	}
	r.blankMembers(obj, ignored)
}

// unknown judges an unknown key by the manifest's revision (D-072) and
// reports whether it is ignored.
func (r *jwccReader) unknown(offset int, key, at string, md protoreflect.MessageDescriptor) bool {
	message := fmt.Sprintf("%s is not a key of %s", shownKey(key), md.FullName())
	if hint := nearestKey(key, md); hint != "" {
		message += "; did you mean " + hint + "?"
	}
	if !r.newer {
		r.refuse(offset, at, "%s; the reader knows the manifest's revision %d, so the key cannot come from a newer schema", message, r.reading.ManifestRevision)
		return false
	}
	r.reading.Warnings = append(r.reading.Warnings, r.at(offset, at, fmt.Sprintf(
		"%s; the manifest's revision %d is newer than the reader's %d, so the key is ignored", message, r.reading.ManifestRevision, ManifestRevision)))
	r.reading.IgnoredKeys = append(r.reading.IgnoredKeys, at)
	return true
}

func (r *jwccReader) field(v hujson.Value, fd protoreflect.FieldDescriptor, at string) {
	if isNull(v) {
		r.refuse(v.StartOffset, at, "null is admitted for no key; omit %s to leave it unset", fd.JSONName())
		return
	}
	switch {
	case fd.IsMap():
		if obj, ok := v.Value.(*hujson.Object); ok {
			for i := range obj.Members {
				key, _ := stringLiteral(obj.Members[i].Name)
				r.element(obj.Members[i].Value, fd.MapValue(), at+"["+strconv.Quote(key)+"]")
			}
		}
	case fd.IsList():
		if arr, ok := v.Value.(*hujson.Array); ok {
			for i := range arr.Elements {
				r.element(arr.Elements[i], fd, at+"["+strconv.Itoa(i)+"]")
			}
		}
	default:
		r.element(v, fd, at)
	}
}

// element checks one value of the field's type; a value of another type is
// left to the protobuf JSON reader, which reports it with its position.
func (r *jwccReader) element(v hujson.Value, fd protoreflect.FieldDescriptor, at string) {
	if isNull(v) {
		r.refuse(v.StartOffset, at, "null is admitted for no value; leave the element out")
		return
	}
	switch fd.Kind() {
	case protoreflect.EnumKind:
		r.enum(v, fd.Enum(), at)
	case protoreflect.MessageKind, protoreflect.GroupKind:
		if obj, ok := v.Value.(*hujson.Object); ok {
			r.object(obj, fd.Message(), at)
		}
	}
}

// enum admits only a value's name, written as a string (D-074).
func (r *jwccReader) enum(v hujson.Value, ed protoreflect.EnumDescriptor, at string) {
	name, isString := stringLiteral(v)
	if isString && ed.Values().ByName(protoreflect.Name(name)) != nil {
		return
	}
	admissible := listNames(enumNames(ed))
	if isString {
		r.refuse(v.StartOffset, at, "%q is not a value of %s; the admissible values are %s", name, ed.FullName(), admissible)
		return
	}
	r.refuse(v.StartOffset, at, "%s is not a value of %s; a value is written as its name, a string: %s", valueText(v), ed.FullName(), admissible)
}

// enumNames are the names an author may write: every value but the zero one.
func enumNames(ed protoreflect.EnumDescriptor) []string {
	var names []string
	for i := range ed.Values().Len() {
		if v := ed.Values().Get(i); v.Number() != 0 {
			names = append(names, string(v.Name()))
		}
	}
	return names
}

// nearestKey is the known key of the message closest to key by edit
// distance, or "" when none is close enough to be the key meant.
func nearestKey(key string, md protoreflect.MessageDescriptor) string {
	best, bestDistance := "", 0
	limit := max(2, utf8.RuneCountInString(key)/3)
	for i := range md.Fields().Len() {
		name := md.Fields().Get(i).JSONName()
		d := editDistance(key, name)
		if d > limit || d >= utf8.RuneCountInString(key) {
			continue
		}
		if best == "" || d < bestDistance {
			best, bestDistance = name, d
		}
	}
	return best
}

func editDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	previous := make([]int, len(y)+1)
	current := make([]int, len(y)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := range x {
		current[0] = i + 1
		for j := range y {
			cost := 1
			if x[i] == y[j] {
				cost = 0
			}
			current[j+1] = min(previous[j+1]+1, current[j]+1, previous[j]+cost)
		}
		previous, current = current, previous
	}
	return previous[len(y)]
}

// blankMembers records the ranges that remove the ignored members from the
// standardised text with every offset kept: each member, and every comma
// that no longer stands between two kept members.
func (r *jwccReader) blankMembers(obj *hujson.Object, ignored []int) {
	if len(ignored) == 0 {
		return
	}
	lastKept := -1
	for j := range obj.Members {
		if !slices.Contains(ignored, j) {
			lastKept = j
		}
	}
	for j := range len(obj.Members) - 1 {
		if slices.Contains(ignored, j) || j >= lastKept {
			comma := obj.Members[j].Value.EndOffset + len(obj.Members[j].Value.AfterExtra)
			r.blanks = append(r.blanks, [2]int{comma, comma + 1})
		}
	}
	for _, j := range ignored {
		r.blanks = append(r.blanks, [2]int{obj.Members[j].Name.StartOffset, obj.Members[j].Value.EndOffset})
	}
}

// spaceOut turns every byte but a newline into a space, so that every line
// and column after it stays the author's.
func spaceOut(b []byte) {
	for i, c := range b {
		if c != '\n' {
			b[i] = ' '
		}
	}
}

func jwccLayoutFinding(data []byte) []Finding {
	formatted, err := hujson.Format(bytes.Clone(data))
	if err != nil {
		return []Finding{syntaxFinding(data, err)}
	}
	if bytes.Equal(formatted, data) {
		return nil
	}
	line := firstDifferingLine(data, formatted)
	if bytes.Equal(formatted, append(bytes.Clone(data), '\n')) {
		return []Finding{{Rule: "R1", File: ManifestFile, Line: line,
			Message: "the file does not end with a newline, as hujson's formatter lays it out"}}
	}
	return []Finding{{Rule: "R1", File: ManifestFile, Line: line,
		Message: "not laid out by hujson's formatter from this line on; lay the manifest out with hujson.Format of github.com/tailscale/hujson"}}
}
