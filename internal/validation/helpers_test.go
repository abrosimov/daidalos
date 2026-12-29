package validation

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/protocolbuffers/txtpbfmt/parser"
	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	"github.com/abrosimov/daidalos/internal/registry"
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

// readSample reads a JWCC schema sample as WS-00029 states: standardised by
// hujson, then read by the protobuf JSON reader with unknown fields refused.
func readSample(t *testing.T, name string) (*modelv0.Manifest, error) {
	t.Helper()
	std, err := hujson.Standardize(readFile(t, schemaSample(t, name)))
	require.NoError(t, err)
	var m modelv0.Manifest
	return &m, protojson.Unmarshal(std, &m)
}

func conformanceManifest(t *testing.T) *modelv0.Manifest {
	t.Helper()
	m, err := readSample(t, "conformance.jsonc")
	require.NoError(t, err)
	return m
}

// manifestText is m as an author would commit it to daidalos.jsonc: laid out
// by hujson's formatter.
func manifestText(t *testing.T, m *modelv0.Manifest) []byte {
	t.Helper()
	body, err := protojson.Marshal(m)
	require.NoError(t, err)
	formatted, err := hujson.Format(body)
	require.NoError(t, err)
	return formatted
}

// laidOut is text laid out by hujson's formatter, comments and trailing
// commas kept, as a daidalos.jsonc must be.
func laidOut(t *testing.T, text string) string {
	t.Helper()
	formatted, err := hujson.Format([]byte(text))
	require.NoError(t, err)
	return string(formatted)
}

// where is the line and the column, both counted from 1 with a tab as one
// column, of the first occurrence of needle in text.
func where(t *testing.T, text, needle string) (int, int) {
	t.Helper()
	at := strings.Index(text, needle)
	require.GreaterOrEqual(t, at, 0, "%q is not in the text", needle)
	return positionIn(text, at)
}

// whereGroup is where, for the first group of the first match of pattern.
func whereGroup(t *testing.T, text, pattern string) (int, int) {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatchIndex(text)
	require.NotNil(t, m, "%q does not match the text", pattern)
	return positionIn(text, m[2])
}

func positionIn(text string, at int) (int, int) {
	lineStart := strings.LastIndex(text[:at], "\n") + 1
	return strings.Count(text[:at], "\n") + 1, utf8.RuneCountInString(text[lineStart:at]) + 1
}

// conformanceText is the conformance sample's manifest as laid out in
// daidalos.jsonc.
func conformanceText(t *testing.T) string {
	t.Helper()
	return string(manifestText(t, conformanceManifest(t)))
}

// legacyManifestText is m as an author would commit it to manifest.txtpb:
// the schema header, laid out by txtpbfmt.
func legacyManifestText(t *testing.T, m *modelv0.Manifest) []byte {
	t.Helper()
	body, err := prototext.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(m)
	require.NoError(t, err)
	// prototext writes `key: {`; an author writes `key {`, as txtpbfmt keeps it.
	body = regexp.MustCompile(`(?m)^(\s*[a-z_]+):\s*\{$`).ReplaceAll(body, []byte("$1 {"))
	text := append([]byte("# proto-file: proto/daidalos/model/v0/manifest.proto\n# proto-message: daidalos.model.v0.Manifest\n\n"), body...)
	formatted, err := parser.Format(text)
	require.NoError(t, err)
	return formatted
}

// templateFiles are the files of the conformance sample read from the
// template, which keeps them current: the module quint compile generated and
// its TLC configuration.
var templateFiles = []string{"counterLock.tla", "counterLock.cfg"}

// conformanceModel is the conformance sample's directory: the files of
// testdata/conformance and templateFiles, and the manifest m, or the sample
// itself when m is nil.
func conformanceModel(t *testing.T, m *modelv0.Manifest) fstest.MapFS {
	t.Helper()
	dir := filepath.Join("testdata", "conformance")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	fsys := fstest.MapFS{}
	for _, e := range entries {
		fsys[e.Name()] = &fstest.MapFile{Data: readFile(t, filepath.Join(dir, e.Name()))}
	}
	for _, name := range templateFiles {
		fsys[name] = &fstest.MapFile{Data: readFile(t, filepath.Join("..", "..", "template", name))}
	}
	if m == nil {
		m = conformanceManifest(t)
	}
	fsys[ManifestFile] = &fstest.MapFile{Data: manifestText(t, m)}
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
	for _, c := range m.GetChecks() {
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

// fakeParser stands in for SANY: every module parses except those given a
// report, and every call is recorded.
type fakeParser struct {
	reports    map[string]string
	parsed     []string
	searchPath []string
}

func (p *fakeParser) ParseModule(module string, searchPath []string) (string, error) {
	p.parsed = append(p.parsed, module)
	p.searchPath = searchPath
	return p.reports[module], nil
}

func imageRegistry(t *testing.T) *registryv0.LibraryRegistry {
	t.Helper()
	reg, err := registry.Load(filepath.Join("..", "..", "toolchain", "registry.txtpb"))
	require.NoError(t, err)
	return reg
}

const (
	mountedModelDir = "models/counter"
	// The source dependency of the conformance sample, ../shared/Locks.tla.
	sharedLocks = "models/shared/Locks.tla"
)

// mounted places the model directory fsys at mountedModelDir of a mount that
// also holds the sibling model the conformance sample depends on.
func mounted(fsys fstest.MapFS) fstest.MapFS {
	mount := fstest.MapFS{sharedLocks: &fstest.MapFile{Data: []byte("---- MODULE Locks ----\n====\n")}}
	for name, f := range fsys {
		mount[mountedModelDir+"/"+name] = f
	}
	return mount
}

func validateWith(t *testing.T, mount fs.FS, dir string, parser ModuleParser) []Finding {
	t.Helper()
	findings, err := Validate(Input{Mount: mount, Dir: dir, Registry: imageRegistry(t), Parser: parser})
	require.NoError(t, err)
	return findings
}

func validateFS(t *testing.T, fsys fstest.MapFS) []Finding {
	t.Helper()
	return validateWith(t, mounted(fsys), mountedModelDir, &fakeParser{})
}

func validateUnitFS(t *testing.T, fsys fstest.MapFS) Validated {
	t.Helper()
	v, err := ValidateUnit(Input{Mount: mounted(fsys), Dir: mountedModelDir, Registry: imageRegistry(t), Parser: &fakeParser{}})
	require.NoError(t, err)
	return v
}

// manifestOnly is a unit that holds the manifest text and nothing else, so
// that a manifest the reader refuses is the only finding.
func manifestOnly(text string) fstest.MapFS {
	return fstest.MapFS{ManifestFile: &fstest.MapFile{Data: []byte(text)}}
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
	// remove names files of the sample that the change leaves unnamed.
	remove []string
	want   []place
	// message, when set, is a part of the first finding's message.
	message string
}

func runRuleCases(t *testing.T, cases []ruleCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			fsys := conformanceWith(t, tt.change, tt.files)
			for _, name := range tt.remove {
				delete(fsys, name)
			}

			findings := validateFS(t, fsys)

			require.Equal(t, tt.want, placesOf(findings), "%v", findings)
			if tt.message != "" {
				require.Contains(t, findings[0].Message, tt.message)
			}
		})
	}
}
