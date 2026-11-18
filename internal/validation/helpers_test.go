package validation

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/protocolbuffers/txtpbfmt/parser"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func schemaSample(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "proto", "daidalos", "model", "v0", "testdata", name)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

func conformanceManifest(t *testing.T) *modelv0.Manifest {
	t.Helper()
	var m modelv0.Manifest
	require.NoError(t, prototext.Unmarshal(readFile(t, schemaSample(t, "conformance.txtpb")), &m))
	return &m
}

// manifestText is m as an author would commit it: the schema header, laid
// out by txtpbfmt.
func manifestText(t *testing.T, m *modelv0.Manifest) []byte {
	t.Helper()
	body, err := prototext.Marshal(m)
	require.NoError(t, err)
	text := append([]byte("# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\n"), body...)
	formatted, err := parser.Format(text)
	require.NoError(t, err)
	return formatted
}

// conformanceModel is the conformance sample's directory: the files of
// testdata/conformance and the manifest m, or the sample itself when m is nil.
func conformanceModel(t *testing.T, m *modelv0.Manifest) fstest.MapFS {
	t.Helper()
	dir := filepath.Join("testdata", "conformance")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	fsys := fstest.MapFS{}
	for _, e := range entries {
		fsys[e.Name()] = &fstest.MapFile{Data: readFile(t, filepath.Join(dir, e.Name()))}
	}
	if m == nil {
		fsys[ManifestFile] = &fstest.MapFile{Data: readFile(t, schemaSample(t, "conformance.txtpb"))}
	} else {
		fsys[ManifestFile] = &fstest.MapFile{Data: manifestText(t, m)}
	}
	return fsys
}

func conformanceWith(t *testing.T, change func(*modelv0.Manifest), files map[string]string) fstest.MapFS {
	t.Helper()
	m := proto.CloneOf(conformanceManifest(t))
	if change != nil {
		change(m)
	}
	fsys := conformanceModel(t, m)
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func checkOf(t *testing.T, m *modelv0.Manifest, id string) *modelv0.Check {
	t.Helper()
	for _, c := range m.GetCheck() {
		if c.GetId() == id {
			return c
		}
	}
	require.FailNow(t, "no check "+id)
	return nil
}

type place struct {
	Rule  string
	File  string
	Field string
}

func validateFS(t *testing.T, fsys fstest.MapFS) []Finding {
	t.Helper()
	findings, err := Validate(fsys)
	require.NoError(t, err)
	return findings
}

func placesOf(findings []Finding) []place {
	var out []place
	for _, f := range findings {
		out = append(out, place{Rule: f.Rule, File: f.File, Field: f.Field})
	}
	return out
}

func inManifest(rule, field string) place {
	return place{Rule: rule, File: ManifestFile, Field: field}
}

type ruleCase struct {
	name   string
	change func(*modelv0.Manifest)
	files  map[string]string
	want   []place
	// message, when set, is a part of the first finding's message.
	message string
}

func runRuleCases(t *testing.T, cases []ruleCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			findings := validateFS(t, conformanceWith(t, tt.change, tt.files))

			require.Equal(t, tt.want, placesOf(findings), "%v", findings)
			if tt.message != "" {
				require.Contains(t, findings[0].Message, tt.message)
			}
		})
	}
}
