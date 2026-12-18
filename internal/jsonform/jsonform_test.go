package jsonform

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	journalv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/journal/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

func testdata(t *testing.T, pkg, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", pkg, "v0", "testdata", name))
	require.NoError(t, err)
	return data
}

func TestTheStableLayoutRewritesEachHandWrittenExampleByteForByte(t *testing.T) {
	cases := []struct {
		pkg, file string
		message   proto.Message
	}{
		{"trace", "conformance.json", &tracev0.Trace{}},
		{"evidence", "counterexample.json", &evidencev0.Counterexample{}},
		{"evidence", "run-record.json", &evidencev0.RunRecord{}},
	}
	for _, c := range cases {
		t.Run(c.pkg+"/"+c.file, func(t *testing.T) {
			example := testdata(t, c.pkg, c.file)
			require.NoError(t, protojson.Unmarshal(example, c.message))

			out, err := Stable(c.message)

			require.NoError(t, err)
			require.Equal(t, string(example), string(out))
		})
	}
}

func TestTheStableLayoutOfAReserialisedFileIsTheOriginalFile(t *testing.T) {
	var reserialised evidencev0.Counterexample
	require.NoError(t, protojson.Unmarshal(testdata(t, "evidence", "counterexample-reserialised.json"), &reserialised))

	out, err := Stable(&reserialised)

	require.NoError(t, err)
	require.Equal(t, string(testdata(t, "evidence", "counterexample.json")), string(out))
}

func TestCanonicalJSONSortsKeysByUTF16AndHasNoWhitespace(t *testing.T) {
	v := &tracev0.Value{Kind: &tracev0.Value_RecordValue{RecordValue: &tracev0.RecordValue{Field: map[string]*tracev0.Value{
		"\U0001F600": {Kind: &tracev0.Value_IntValue{IntValue: 1}},
		"ﬁ":          {Kind: &tracev0.Value_StringValue{StringValue: "tab\there \"q\" \u0001 é"}},
		"b":          {Kind: &tracev0.Value_BoolValue{BoolValue: false}},
	}}}}

	out, err := Canonical(v)

	require.NoError(t, err)
	// U+1F600 is the surrogate pair D83D DE00, which sorts before U+FB01 in UTF-16 although not in UTF-8.
	require.Equal(t, `{"recordValue":{"field":{"b":{"boolValue":false},"`+"\U0001F600"+`":{"intValue":"1"},"`+"ﬁ"+`":{"stringValue":"tab\there \"q\" \u0001 é"}}}}`, string(out))
}

func TestAnOptionalFieldSetToZeroIsWrittenAndAnUnsetOneIsNot(t *testing.T) {
	zero := uint32(0)
	withZero, err := Canonical(&evidencev0.StateCounts{Depth: &zero})
	require.NoError(t, err)
	unset, err := Canonical(&evidencev0.StateCounts{})
	require.NoError(t, err)

	require.Equal(t, `{"depth":0}`, string(withZero))
	require.Equal(t, `{}`, string(unset))
}

func TestAWellKnownTypeTakesItsOwnJSONMapping(t *testing.T) {
	clock := &journalv0.Clock{Wall: timestamppb.New(time.Date(2026, 11, 17, 6, 8, 42, 0, time.UTC))}

	out, err := Canonical(clock)

	require.NoError(t, err)
	require.Equal(t, `{"wall":"2026-11-17T06:08:42Z"}`, string(out))
}

func TestTheInlineLayoutWritesEachMessageOfTheTypeAsItsCanonicalJSONOnOneLine(t *testing.T) {
	var trace tracev0.Trace
	require.NoError(t, protojson.Unmarshal(testdata(t, "trace", "conformance.json"), &trace))
	require.NotEmpty(t, trace.GetState())

	out, err := StableInline(&trace, (&tracev0.State{}).ProtoReflect().Descriptor().FullName())

	require.NoError(t, err)
	for _, state := range trace.GetState() {
		line, err := Canonical(state)
		require.NoError(t, err)
		require.Contains(t, string(out), "\n    "+string(line))
	}
	var back tracev0.Trace
	require.NoError(t, protojson.Unmarshal(out, &back))
	require.True(t, proto.Equal(&trace, &back))
}
