package validation

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/protocolbuffers/txtpbfmt/parser"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protoreflect"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const (
	ManifestFile = "manifest.txtpb"

	manifestMessage   = "daidalos.model.v0.Manifest"
	manifestProtoFile = "daidalos/model/v0/manifest.proto"
)

// prototext's errors carry the position as `(line L:C): message` behind a
// prefix whose spacing the library varies on purpose.
var positionedParseError = regexp.MustCompile(`\(line (\d+):(\d+)\): (.*)$`)

// readManifest reads the manifest strictly into the generated type. A
// manifest that is absent or does not parse yields its one R1 finding and no
// manifest, since nothing else can be read (domain model, ValidateDirectory).
func readManifest(dir fs.FS) (*modelv0.Manifest, []byte, []Finding, error) {
	data, err := fs.ReadFile(dir, ManifestFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, []Finding{{Rule: "R1", File: ManifestFile,
			Message: "the directory has no manifest; every model directory has one named " + ManifestFile}}, nil
	}
	if err != nil {
		return nil, nil, nil, fmt.Errorf("reading %s: %w", ManifestFile, err)
	}
	var m modelv0.Manifest
	if err := (prototext.UnmarshalOptions{}).Unmarshal(data, &m); err != nil {
		return nil, nil, []Finding{parseFinding(err)}, nil
	}
	return &m, data, nil, nil
}

func parseFinding(err error) Finding {
	f := Finding{Rule: "R1", File: ManifestFile}
	message := strings.TrimSpace(err.Error())
	if match := positionedParseError.FindStringSubmatch(message); match != nil {
		f.Line, _ = strconv.Atoi(match[1])
		f.Column, _ = strconv.Atoi(match[2])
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
		out = append(out, Finding{Rule: "R1", File: ManifestFile, Line: 1, Message: fmt.Sprintf(
			"the header names proto-file %q; it names the schema, `# proto-file: proto/%s`", protoFile, manifestProtoFile)})
	}
	if protoMessage != manifestMessage {
		out = append(out, Finding{Rule: "R1", File: ManifestFile, Line: 1, Message: fmt.Sprintf(
			"the header names proto-message %q; it names `# proto-message: %s`", protoMessage, manifestMessage)})
	}
	return out
}

func layoutFinding(data []byte) []Finding {
	formatted, err := parser.Format(data)
	if err != nil {
		return []Finding{{Rule: "R1", File: ManifestFile, Message: "txtpbfmt cannot lay it out: " + err.Error()}}
	}
	if bytes.Equal(formatted, data) {
		return nil
	}
	got := strings.Split(string(data), "\n")
	want := strings.Split(string(formatted), "\n")
	line := 1
	for line <= len(got) && line <= len(want) && got[line-1] == want[line-1] {
		line++
	}
	return []Finding{{Rule: "R1", File: ManifestFile, Line: line,
		Message: "not laid out by txtpbfmt from this line on; format the manifest with txtpbfmt"}}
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
			return []Finding{{Rule: "R1", File: ManifestFile, Field: name,
				Message: fmt.Sprintf("%d is not a value of %s", v.Enum(), fd.Enum().FullName())}}
		}
	case protoreflect.MessageKind:
		return enumFindings(v.Message(), name+".")
	}
	return nil
}
