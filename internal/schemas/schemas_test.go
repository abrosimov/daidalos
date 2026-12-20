package schemas

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	vectorv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/vector/v0"
)

func sample(t *testing.T, pkg, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", pkg, "v0", "testdata", name))
	require.NoError(t, err)
	return data
}

// readManifest reads a JWCC manifest sample as WS-00029 states: standardised
// by hujson, then read by the protobuf JSON reader with unknown fields
// refused.
func readManifest(t *testing.T, data []byte) (*modelv0.Manifest, error) {
	t.Helper()
	std, err := hujson.Standardize(data)
	require.NoError(t, err)
	m := &modelv0.Manifest{}
	return m, protojson.Unmarshal(std, m)
}

// unset lists the fields of m and of every message it holds that no instance
// sets, by their full names.
func unset(m protoreflect.Message) []string {
	set := map[protoreflect.FullName]bool{}
	var all []protoreflect.FieldDescriptor
	seen := map[protoreflect.FullName]bool{}
	var walkDescriptor func(md protoreflect.MessageDescriptor)
	walkDescriptor = func(md protoreflect.MessageDescriptor) {
		if seen[md.FullName()] || md.ParentFile().Package() != "daidalos.model.v0" {
			return
		}
		seen[md.FullName()] = true
		for i := range md.Fields().Len() {
			fd := md.Fields().Get(i)
			all = append(all, fd)
			if fd.Message() != nil {
				walkDescriptor(fd.Message())
			}
		}
	}
	walkDescriptor(m.Descriptor())
	var walk func(m protoreflect.Message)
	walk = func(m protoreflect.Message) {
		m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			set[fd.FullName()] = true
			switch {
			case fd.IsList() && fd.Message() != nil:
				for i := range v.List().Len() {
					walk(v.List().Get(i).Message())
				}
			case fd.Message() != nil && !fd.IsMap():
				walk(v.Message())
			}
			return true
		})
	}
	walk(m)
	var out []string
	for _, fd := range all {
		if !set[fd.FullName()] {
			out = append(out, string(fd.FullName()))
		}
	}
	return out
}

func TestTheConformanceManifestReadsAndSetsEveryDeclaredField(t *testing.T) {
	m, err := readManifest(t, sample(t, "model", "conformance.jsonc"))

	require.NoError(t, err)
	// Validation refuses apalache.temporal in every mode, so no valid
	// manifest sets it; the field stays so that one naming it is told why
	// (D-078).
	require.Equal(t, []string{"daidalos.model.v0.ApalacheOptions.temporal"}, unset(m.ProtoReflect()))
}

func TestAManifestCarryingARemovedFieldIsRefusedAsCarryingAnUnknownField(t *testing.T) {
	for key, value := range map[string]string{
		"model":         `"Counter"`,
		"qualification": `"A counter."`,
		"assumptions":   `["fair"]`,
		"libraries":     `["community-modules"]`,
		"module":        `[{"path": "Counter.tla"}]`,
	} {
		t.Run(key, func(t *testing.T) {
			text := strings.Replace(string(sample(t, "model", "conformance.jsonc")), "{\n", "{\n\t\""+key+"\": "+value+",\n", 1)

			_, err := readManifest(t, []byte(text))

			require.ErrorContains(t, err, `unknown field "`+key+`"`)
		})
	}
}

func TestTheRefusedManifestSamplesAreRefusedForTheirKey(t *testing.T) {
	for name, key := range map[string]string{
		"refused-misspelt-expect.jsonc":       "expected",
		"refused-counterexamples-field.jsonc": "counterexamples",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readManifest(t, sample(t, "model", name))

			require.ErrorContains(t, err, `unknown field "`+key+`"`)
		})
	}
}

type jsonSample struct {
	pkg, name string
	message   func() proto.Message
	// added are the keys of the fields WS-00029 adds, by their path of
	// object keys, so that the sample without them stands for a file written
	// before the change.
	added [][]string
}

var jsonSamples = []jsonSample{
	{pkg: "evidence", name: "counterexample.json", message: func() proto.Message { return &evidencev0.Counterexample{} },
		added: [][]string{{"revision"}, {"native"}}},
	{pkg: "evidence", name: "run-record.json", message: func() proto.Message { return &evidencev0.RunRecord{} },
		added: [][]string{{"manifestReading"}, {"source"}}},
	{pkg: "vector", name: "conformance.json", message: func() proto.Message { return &vectorv0.Vector{} },
		added: [][]string{{"counterexampleTraceSha256"}}},
}

func TestTheEvidenceAndVectorSamplesCarryTheNewFieldsInTheStableLayout(t *testing.T) {
	for _, s := range jsonSamples {
		t.Run(s.name, func(t *testing.T) {
			data := sample(t, s.pkg, s.name)
			m := s.message()
			require.NoError(t, protojson.Unmarshal(data, m))

			stable, err := jsonform.Stable(m)
			require.NoError(t, err)
			require.Equal(t, string(data), string(stable))
			var object map[string]any
			require.NoError(t, json.Unmarshal(data, &object))
			for _, key := range s.added {
				require.Contains(t, object, key[0])
			}
		})
	}
}

func TestASampleWrittenBeforeTheNewFieldsStillReads(t *testing.T) {
	for _, s := range jsonSamples {
		t.Run(s.name, func(t *testing.T) {
			var object map[string]any
			require.NoError(t, json.Unmarshal(sample(t, s.pkg, s.name), &object))
			for _, key := range s.added {
				delete(object, key[0])
			}
			before, err := json.Marshal(object)
			require.NoError(t, err)

			require.NoError(t, protojson.Unmarshal(before, s.message()))
		})
	}
}
