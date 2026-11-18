package canon

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

func read(t *testing.T, pkg, name string, m proto.Message) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", pkg, "v0", "testdata", name))
	require.NoError(t, err)
	require.NoError(t, protojson.Unmarshal(data, m))
}

func str(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: s}}
}
func mv(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_ModelValue{ModelValue: s}}
}
func boolean(b bool) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_BoolValue{BoolValue: b}}
}
func bigint(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_BigIntValue{BigIntValue: s}}
}
func fn(pairs ...*tracev0.Value) *tracev0.Value {
	f := &tracev0.FunctionValue{}
	for i := 0; i < len(pairs); i += 2 {
		f.Entry = append(f.Entry, &tracev0.FunctionEntry{Key: pairs[i], Value: pairs[i+1]})
	}
	return &tracev0.Value{Kind: &tracev0.Value_FunctionValue{FunctionValue: f}}
}

func canonical(t *testing.T, v *tracev0.Value) *tracev0.Value {
	t.Helper()
	c, err := Value(v)
	require.NoError(t, err)
	return c
}

func TestTheDigestOfTheKeptExampleIsTheOneItRecords(t *testing.T) {
	var kept evidencev0.Counterexample
	read(t, "evidence", "counterexample.json", &kept)

	digest, err := TraceSHA256(kept.GetTrace())

	require.NoError(t, err)
	require.Equal(t, kept.GetTraceSha256(), digest)
}

func TestAReserialisedCounterexampleReadsAsTheSameMessage(t *testing.T) {
	var kept, reserialised evidencev0.Counterexample
	read(t, "evidence", "counterexample.json", &kept)
	read(t, "evidence", "counterexample-reserialised.json", &reserialised)

	require.True(t, proto.Equal(&kept, &reserialised))
	a, err := Trace(kept.GetTrace())
	require.NoError(t, err)
	b, err := Trace(reserialised.GetTrace())
	require.NoError(t, err)
	require.True(t, proto.Equal(a, b))
}

func TestTheHandWrittenTraceIsAlreadyInWrittenForm(t *testing.T) {
	var example tracev0.Trace
	read(t, "trace", "conformance.json", &example)

	written, err := Written(&example)

	require.NoError(t, err)
	require.True(t, proto.Equal(&example, written))
}

func TestCanonIsIdempotent(t *testing.T) {
	var example tracev0.Trace
	read(t, "trace", "conformance.json", &example)
	once, err := Trace(&example)
	require.NoError(t, err)

	twice, err := Trace(once)

	require.NoError(t, err)
	require.True(t, proto.Equal(once, twice))
}

func TestCanonOfATraceClearsMetaAndLocationsSortsVariablesAndRenumbers(t *testing.T) {
	trace := &tracev0.Trace{
		Meta:     &tracev0.TraceMeta{Format: tracev0.NativeFormat_NATIVE_FORMAT_ITF},
		Variable: []string{"y", "x"},
		State: []*tracev0.State{
			{Index: 7, Variable: map[string]*tracev0.Value{"x": Int(0), "y": Int(1)}},
			{Index: 9, Action: &tracev0.Action{Name: "Next", Location: &tracev0.SourceLocation{Module: "M", BeginLine: 3}}, Variable: map[string]*tracev0.Value{"x": Int(1), "y": Int(1)}},
		},
	}

	c, err := Trace(trace)

	require.NoError(t, err)
	require.Nil(t, c.GetMeta())
	require.Equal(t, []string{"x", "y"}, c.GetVariable())
	require.Equal(t, uint32(1), c.GetState()[0].GetIndex())
	require.Equal(t, uint32(2), c.GetState()[1].GetIndex())
	require.Equal(t, "Next", c.GetState()[1].GetAction().GetName())
	require.Nil(t, c.GetState()[1].GetAction().GetLocation())
}

func TestATraceWhoseStateMissesAVariableIsRefused(t *testing.T) {
	_, err := Written(&tracev0.Trace{Variable: []string{"x", "y"}, State: []*tracev0.State{{Variable: map[string]*tracev0.Value{"x": Int(0)}}}})

	require.Error(t, err)
}

func TestAnIntegerOutsideInt64KeepsItsNumeralAndOneInsideIsAnInt64(t *testing.T) {
	cases := map[string]*tracev0.Value{
		"18446744073709551616":   bigint("18446744073709551616"),
		"-9223372036854775809":   bigint("-9223372036854775809"),
		"9223372036854775807":    Int(9223372036854775807),
		"-9223372036854775808":   Int(-9223372036854775808),
		"0009223372036854775808": bigint("9223372036854775808"),
		"-0":                     Int(0),
	}
	for numeral, want := range cases {
		t.Run(numeral, func(t *testing.T) {
			require.True(t, proto.Equal(want, canonical(t, bigint(numeral))))
		})
	}
}

func TestAMalformedBigIntegerIsRefused(t *testing.T) {
	for _, numeral := range []string{"", "1e3", "+1", "12a", " 1"} {
		_, err := Value(bigint(numeral))
		require.Error(t, err, numeral)
	}
}

func TestIntegersOrderByValueAcrossBothForms(t *testing.T) {
	values := []*tracev0.Value{
		bigint("18446744073709551616"), Int(5), bigint("-9223372036854775809"), Int(-9223372036854775808),
	}

	c := canonical(t, Set(values...))

	require.True(t, proto.Equal(Set(
		bigint("-9223372036854775809"), Int(-9223372036854775808), Int(5), bigint("18446744073709551616"),
	), c))
}

func TestASetIsSortedByKindThenWithinItAndLosesDuplicates(t *testing.T) {
	c := canonical(t, Set(
		Set(Int(2)), Sequence(Int(1)), mv("p1"), str("b"), str("a"), Int(3), boolean(true), boolean(false), Int(3),
		&tracev0.Value{Kind: &tracev0.Value_UnserializableValue{UnserializableValue: &tracev0.UnserializableValue{Text: "Nat"}}},
		fn(mv("p1"), Int(1)), Record(map[string]*tracev0.Value{"a": Int(1)}),
	))

	require.True(t, proto.Equal(Set(
		boolean(false), boolean(true), Int(3), str("a"), str("b"), mv("p1"), Sequence(Int(1)), Set(Int(2)),
		Record(map[string]*tracev0.Value{"a": Int(1)}), fn(mv("p1"), Int(1)),
		&tracev0.Value{Kind: &tracev0.Value_UnserializableValue{UnserializableValue: &tracev0.UnserializableValue{Text: "Nat"}}},
	), c))
}

func TestSequencesAndSetsCompareLexicographicallyWithAPrefixFirst(t *testing.T) {
	require.Negative(t, Compare(Sequence(Int(1)), Sequence(Int(1), Int(0))))
	require.Negative(t, Compare(Sequence(Int(1), Int(9)), Sequence(Int(2))))
	require.Negative(t, Compare(Set(Int(1)), Set(Int(1), Int(2))))
	require.Zero(t, Compare(Sequence(), Sequence()))
}

func TestRecordsCompareByTheirSortedFieldPairs(t *testing.T) {
	a := Record(map[string]*tracev0.Value{"a": Int(2)})
	b := Record(map[string]*tracev0.Value{"a": Int(1), "b": Int(0)})
	c := Record(map[string]*tracev0.Value{"b": Int(0)})

	require.Positive(t, Compare(a, b), "the pair (a, 2) is after (a, 1)")
	require.Negative(t, Compare(b, c), "the pair (a, 1) is before (b, 0)")
}

func TestStringsCompareByCodePointWithoutNormalisation(t *testing.T) {
	composed, decomposed := str("\u00e9"), str("e\u0301")

	require.Positive(t, Compare(composed, decomposed))
}

func TestAFunctionOverOneToNIsASequenceAndTheEmptyFunctionTheEmptySequence(t *testing.T) {
	require.True(t, proto.Equal(Sequence(str("a"), str("b")), canonical(t, fn(Int(2), str("b"), Int(1), str("a")))))
	require.True(t, proto.Equal(Sequence(), canonical(t, fn())))
}

func TestAFunctionOverAnotherDomainOfIntegersStaysAFunction(t *testing.T) {
	c := canonical(t, fn(Int(3), str("c"), Int(1), str("a")))

	require.True(t, proto.Equal(fn(Int(1), str("a"), Int(3), str("c")), c))
}

func TestAFunctionOverStringsIsARecordAndTheEmptyRecordTheEmptySequence(t *testing.T) {
	require.True(t, proto.Equal(Record(map[string]*tracev0.Value{"x": Int(1), "y": Int(2)}), canonical(t, fn(str("y"), Int(2), str("x"), Int(1)))))
	require.True(t, proto.Equal(Sequence(), canonical(t, Record(nil))))
}

func TestAFunctionOverModelValuesIsSortedByKey(t *testing.T) {
	c := canonical(t, fn(mv("p2"), Int(0), mv("p1"), Int(1)))

	require.True(t, proto.Equal(fn(mv("p1"), Int(1), mv("p2"), Int(0)), c))
}

func TestTwoEntriesWithEqualKeysAreNotAFunction(t *testing.T) {
	_, err := Value(fn(mv("p1"), Int(0), mv("p1"), Int(1)))

	require.Error(t, err)
}

func TestNestedValuesAreCanonicalAtEveryLevel(t *testing.T) {
	c := canonical(t, Sequence(Set(Int(2), Int(1), Int(2)), fn(Int(1), Record(nil))))

	require.True(t, proto.Equal(Sequence(Set(Int(1), Int(2)), Sequence(Sequence())), c))
}

func TestAValueWithNoKindIsRefused(t *testing.T) {
	_, err := Value(&tracev0.Value{})

	require.Error(t, err)
}
