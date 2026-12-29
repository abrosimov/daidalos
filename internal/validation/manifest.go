package validation

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/protocolbuffers/txtpbfmt/parser"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protoreflect"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const (
	ManifestFile = "daidalos.jsonc"
	// LegacyManifestFile is the text-format manifest, read only when the unit
	// holds no ManifestFile, until the template is recast to daidalos.jsonc.
	LegacyManifestFile = "manifest.txtpb"

	manifestMessage   = "daidalos.model.v0.Manifest"
	manifestProtoFile = "daidalos/model/v0/manifest.proto"
)

// The protobuf readers' errors carry the position as `(line L:C): message`
// behind a prefix whose spacing the libraries vary on purpose.
var positionedParseError = regexp.MustCompile(`\(line (\d+):(\d+)\): (.*)$`)

// readManifest reads ManifestFile, or LegacyManifestFile when the unit holds
// no ManifestFile, strictly into the generated type. It returns the manifest
// with the findings of its form, or no manifest with the findings that
// stopped the reading, since nothing else can be read without it.
func readManifest(dir fs.FS) (Validated, error) {
	data, err := fs.ReadFile(dir, ManifestFile)
	switch {
	case err == nil:
		m, reading, findings := readJWCC(data)
		if m == nil {
			return Validated{Text: data, Reading: reading, Findings: findings}, nil
		}
		return Validated{Manifest: m, Text: data, Reading: reading, Findings: jwccLayoutFinding(data)}, nil
	case !errors.Is(err, fs.ErrNotExist):
		return Validated{}, fmt.Errorf("reading %s: %w", ManifestFile, err)
	}
	reading := Reading{File: LegacyManifestFile, ReaderRevision: ManifestRevision}
	data, err = fs.ReadFile(dir, LegacyManifestFile)
	if errors.Is(err, fs.ErrNotExist) {
		reading.File = ManifestFile
		return Validated{Reading: reading, Findings: []Finding{{Rule: "R1", File: ManifestFile,
			Message: "the directory has no manifest; every unit has one named " + ManifestFile}}}, nil
	}
	if err != nil {
		return Validated{}, fmt.Errorf("reading %s: %w", LegacyManifestFile, err)
	}
	var m modelv0.Manifest
	if err := (prototext.UnmarshalOptions{}).Unmarshal(data, &m); err != nil {
		return Validated{Text: data, Reading: reading, Findings: []Finding{parseFinding(LegacyManifestFile, err)}}, nil
	}
	reading.ManifestRevision = m.GetRevision()
	findings := slices.Concat(headerFindings(data), layoutFinding(data), enumFindings(m.ProtoReflect(), ""))
	return Validated{Manifest: &m, Text: data, Reading: reading, Findings: findings}, nil
}

func parseFinding(file string, err error) Finding {
	f := Finding{Rule: "R1", File: file}
	message := strings.TrimSpace(err.Error())
	if match := positionedParseError.FindStringSubmatch(message); match != nil {
		line, lineErr := strconv.Atoi(match[1])
		column, columnErr := strconv.Atoi(match[2])
		if lineErr == nil && columnErr == nil {
			f.Line, f.Column = line, column
		}
		message = match[3]
	}
	f.Message = "not a " + manifestMessage + ": " + message
	return f
}

// headerFindings checks the `proto-file` and `proto-message` comments that
// name the manifest's schema and version (REQ-00029).
func headerFindings(data []byte) []Finding {
	var protoFile, protoMessage string
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "#") {
			break
		}
		comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
		if v, ok := strings.CutPrefix(comment, "proto-file:"); ok && protoFile == "" {
			protoFile = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(comment, "proto-message:"); ok && protoMessage == "" {
			protoMessage = strings.TrimSpace(v)
		}
	}
	var out []Finding
	if protoFile != manifestProtoFile && !strings.HasSuffix(protoFile, "/"+manifestProtoFile) {
		out = append(out, Finding{Rule: "R1", File: LegacyManifestFile, Line: 1, Message: fmt.Sprintf(
			"the header names proto-file %q; it names the schema, `# proto-file: proto/%s`", protoFile, manifestProtoFile)})
	}
	if protoMessage != manifestMessage {
		out = append(out, Finding{Rule: "R1", File: LegacyManifestFile, Line: 1, Message: fmt.Sprintf(
			"the header names proto-message %q; it names `# proto-message: %s`", protoMessage, manifestMessage)})
	}
	return out
}

func layoutFinding(data []byte) []Finding {
	formatted, err := parser.Format(data)
	if err != nil {
		return []Finding{{Rule: "R1", File: LegacyManifestFile, Message: "txtpbfmt cannot lay it out: " + err.Error()}}
	}
	if bytes.Equal(formatted, data) {
		return nil
	}
	return []Finding{{Rule: "R1", File: LegacyManifestFile, Line: firstDifferingLine(data, formatted),
		Message: "not laid out by txtpbfmt from this line on; format the manifest with txtpbfmt"}}
}

func firstDifferingLine(text, formatted []byte) int {
	got := strings.Split(string(text), "\n")
	want := strings.Split(string(formatted), "\n")
	line := 1
	for line <= len(got) && line <= len(want) && got[line-1] == want[line-1] {
		line++
	}
	// Every line of the text matched: only the final newline differs.
	return min(line, len(got))
}

// enumFindings reports enum numbers the schema does not declare, which the
// text reader accepts because proto3 enums are open.
func enumFindings(m protoreflect.Message, prefix string) []Finding {
	var out []Finding
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		name := prefix + fd.TextName()
		if fd.IsList() {
			list := v.List()
			for i := range list.Len() {
				out = append(out, enumValueFindings(fd, list.Get(i), name+"[#"+strconv.Itoa(i+1)+"]")...)
			}
			return true
		}
		out = append(out, enumValueFindings(fd, v, name)...)
		return true
	})
	return out
}

func enumValueFindings(fd protoreflect.FieldDescriptor, v protoreflect.Value, name string) []Finding {
	switch fd.Kind() {
	case protoreflect.EnumKind:
		if fd.Enum().Values().ByNumber(v.Enum()) == nil {
			return []Finding{{Rule: "R1", File: LegacyManifestFile, Field: name,
				Message: fmt.Sprintf("%d is not a value of %s", v.Enum(), fd.Enum().FullName())}}
		}
	case protoreflect.MessageKind:
		return enumFindings(v.Message(), name+".")
	}
	return nil
}
