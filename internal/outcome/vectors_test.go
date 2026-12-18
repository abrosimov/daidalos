package outcome_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/outcome"
	conformancev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/conformance/v0"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	"github.com/abrosimov/daidalos/internal/traceconv"
)

var repositoryRoot = filepath.Join("..", "..")

const vectorCount = 72

func readVectorSet(t *testing.T, path string) *conformancev0.VectorSet {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var set conformancev0.VectorSet
	require.NoError(t, prototext.Unmarshal(data, &set), "a vector set is read strictly")
	return &set
}

// imageIDs are the ids of the images fixtures/image.json lists.
func imageIDs(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "fixtures", "image.json"))
	require.NoError(t, err)
	var images []struct {
		ImageID string `json:"image_id"`
	}
	require.NoError(t, json.Unmarshal(data, &images))
	ids := make([]string, len(images))
	for i, image := range images {
		ids[i] = image.ImageID
	}
	return ids
}

// ariadne-kadmou[converter-vectors-pass|tests|kadmos://oikos/scenarios/2026/11/SC-00016-a-trace-value-outside-int64-keeps-its-value.md]
func TestEveryConverterPassesEveryVectorOfItsSet(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repositoryRoot, "vectors", "*.txtpb"))
	require.NoError(t, err)
	require.Len(t, paths, 6, "one vector set per pinned converter (D-064)")
	images := imageIDs(t)

	total := 0
	for _, path := range paths {
		set := readVectorSet(t, path)
		total += len(set.GetVector())
		t.Run(filepath.Base(path), func(t *testing.T) {
			require.Equal(t, "daidalos.conformance.v0", set.GetSchemaVersion())
			require.Contains(t, images, set.GetImageId(), "the captures came from an image fixtures/image.json lists")
			seen := map[string]bool{}
			for _, v := range set.GetVector() {
				require.False(t, seen[v.GetName()], "vector %s is named twice", v.GetName())
				seen[v.GetName()] = true
				t.Run(v.GetName(), func(t *testing.T) { checkVector(t, set.GetConverter(), v) })
			}
		})
	}
	require.Equal(t, vectorCount, total)
}

type inputs struct {
	stdout, stderr, trace []byte
	modules               [][]byte
}

func readDocuments(t *testing.T, v *conformancev0.ConverterVector) inputs {
	t.Helper()
	require.NotEmpty(t, v.GetDocument())
	var in inputs
	for _, d := range v.GetDocument() {
		data, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(d.GetPath())))
		require.NoError(t, err)
		if d.GetOrigin() == conformancev0.Origin_ORIGIN_CONSTRUCTED && d.GetDerivedFrom() != "" {
			_, err := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(d.GetDerivedFrom())))
			require.NoError(t, err, "a constructed document names the capture it was derived from")
		}
		switch d.GetRole() {
		case conformancev0.DocumentRole_DOCUMENT_ROLE_STDOUT:
			in.stdout = data
		case conformancev0.DocumentRole_DOCUMENT_ROLE_STDERR:
			in.stderr = data
		case conformancev0.DocumentRole_DOCUMENT_ROLE_TRACE:
			in.trace = data
		case conformancev0.DocumentRole_DOCUMENT_ROLE_MODULE:
			in.modules = append(in.modules, data)
		case conformancev0.DocumentRole_DOCUMENT_ROLE_CAPTURE_RECORD:
		default:
			t.Fatalf("document %s has no role", d.GetPath())
		}
	}
	return in
}

func runOf(r *conformancev0.Run) outcome.Run {
	return outcome.Run{
		Entrypoint:       r.GetEntrypoint(),
		Arguments:        r.GetArgument(),
		WorkingDirectory: r.GetWorkingDirectory(),
		Exit:             r.GetExit(),
		DeadlineReached:  r.GetDeadlineReached(),
	}
}

func convert(converter conformancev0.Converter, in inputs, run outcome.Run) (*evidencev0.ObservedOutcome, *tracev0.Trace, error) {
	switch converter {
	case conformancev0.Converter_CONVERTER_TLC_TOOL_OUTPUT:
		return outcome.ReadTLC(in.stdout, in.modules, run)
	case conformancev0.Converter_CONVERTER_TLC_DUMP_TRACE_JSON:
		trace, err := traceconv.FromTLCDumpJSON(in.trace)
		return nil, trace, err
	case conformancev0.Converter_CONVERTER_TLC_TTRACE:
		trace, err := traceconv.FromTTrace(in.trace)
		return nil, trace, err
	case conformancev0.Converter_CONVERTER_APALACHE_ITF:
		trace, err := traceconv.FromITF(in.trace)
		return nil, trace, err
	case conformancev0.Converter_CONVERTER_APALACHE_REPORT:
		o, err := outcome.ReadApalache(in.stdout, run)
		return o, nil, err
	case conformancev0.Converter_CONVERTER_TLAPM_REPORT:
		o, err := outcome.ReadTLAPM(in.stdout, in.stderr, run)
		return o, nil, err
	default:
		panic("no converter for " + converter.String())
	}
}

func checkVector(t *testing.T, converter conformancev0.Converter, v *conformancev0.ConverterVector) {
	in := readDocuments(t, v)
	switch expectation := v.GetExpectation().(type) {
	case *conformancev0.ConverterVector_Absent:
		require.True(t, hasRole(v, conformancev0.DocumentRole_DOCUMENT_ROLE_CAPTURE_RECORD), "an absent document is evidenced by the capture's record")
	case *conformancev0.ConverterVector_Refused:
		o, trace, err := convert(converter, in, runOf(v.GetRun()))
		require.Error(t, err, "the converter must refuse: %s", expectation.Refused.GetReason())
		require.Nil(t, o)
		require.Nil(t, trace)
	case *conformancev0.ConverterVector_Converted:
		o, trace, err := convert(converter, in, runOf(v.GetRun()))
		require.NoError(t, err)
		equal(t, expectation.Converted.GetOutcome(), o)
		equal(t, expectation.Converted.GetTrace(), trace)
	default:
		t.Fatal("the vector has no expectation")
	}
}

func hasRole(v *conformancev0.ConverterVector, role conformancev0.DocumentRole) bool {
	for _, d := range v.GetDocument() {
		if d.GetRole() == role {
			return true
		}
	}
	return false
}

// equal compares with proto.Equal, as the vectors require, and shows the two
// messages in text form when they differ.
func equal[M proto.Message](t *testing.T, want, got M) {
	t.Helper()
	if proto.Equal(want, got) {
		return
	}
	assert.Equal(t, prototext.Format(want), prototext.Format(got))
	t.FailNow()
}
