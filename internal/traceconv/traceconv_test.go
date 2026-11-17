package traceconv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

func str(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: s}}
}
func mv(s string) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_ModelValue{ModelValue: s}}
}

func parsed(t *testing.T, text string) *tracev0.Value {
	t.Helper()
	v, err := ParseValue(text, AnyIdentifier)
	require.NoError(t, err)
	c, err := canon.Value(v)
	require.NoError(t, err)
	return c
}

func TestTLCsPrintingOfEachKindOfValueIsRead(t *testing.T) {
	cases := map[string]*tracev0.Value{
		`-3`:                       canon.Int(-3),
		`TRUE`:                     {Kind: &tracev0.Value_BoolValue{BoolValue: true}},
		`"a \"quoted\" \\ word\n"`: str("a \"quoted\" \\ word\n"),
		`p1`:                       mv("p1"),
		`{}`:                       canon.Set(),
		`<<>>`:                     canon.Sequence(),
		`{2, 1, 2}`:                canon.Set(canon.Int(1), canon.Int(2)),
		`<<"a", <<1>>>>`:           canon.Sequence(str("a"), canon.Sequence(canon.Int(1))),
		`[b |-> 1, a |-> {p1}]`:    canon.Record(map[string]*tracev0.Value{"a": canon.Set(mv("p1")), "b": canon.Int(1)}),
		`(p1 :> 0)`: {Kind: &tracev0.Value_FunctionValue{FunctionValue: &tracev0.FunctionValue{Entry: []*tracev0.FunctionEntry{
			{Key: mv("p1"), Value: canon.Int(0)},
		}}}},
		`(1 :> "a" @@ 2 :> "b")`: canon.Sequence(str("a"), str("b")),
		"(p1 :> <<1,\n   2>>)": {Kind: &tracev0.Value_FunctionValue{FunctionValue: &tracev0.FunctionValue{Entry: []*tracev0.FunctionEntry{
			{Key: mv("p1"), Value: canon.Sequence(canon.Int(1), canon.Int(2))},
		}}}},
	}
	for text, want := range cases {
		t.Run(text, func(t *testing.T) {
			require.True(t, proto.Equal(want, parsed(t, text)), "got %v", parsed(t, text))
		})
	}
}

func TestTextThatIsNotAValueIsRefused(t *testing.T) {
	for _, text := range []string{``, `{1,`, `<<1>> 2`, `[a |-> 1, a |-> 2]`, `"open`, `1..3`, `(p1 :> 0 @@ p2)`, `"bad \q"`} {
		_, err := ParseValue(text, AnyIdentifier)
		require.Error(t, err, text)
	}
}

func TestAnUndeclaredIdentifierIsRefusedWhenOnlyDeclaredModelValuesAreAllowed(t *testing.T) {
	_, err := ParseValue(`{p1, p3}`, func(name string) bool { return name == "p1" })

	require.ErrorContains(t, err, `"p3"`)
}

func fixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", filepath.FromSlash(path)))
	require.NoError(t, err)
	return data
}

func TestAnITFLoopOutsideTheStatesIsRefused(t *testing.T) {
	doc := strings.Replace(string(fixture(t, "apalache-deadlock/captured/plain/files/apalache-out/violation0.itf.json")), `"states"`, `"loop": 3, "states"`, 1)

	_, err := FromITF([]byte(doc))

	require.Error(t, err)
}

func TestAnITFStateKeyThatIsNeitherVariableNorParameterIsRefused(t *testing.T) {
	doc := strings.Replace(string(fixture(t, "apalache-deadlock/captured/plain/files/apalache-out/violation0.itf.json")), `"x": {`, `"y": 1, "x": {`, 1)

	_, err := FromITF([]byte(doc))

	require.Error(t, err)
}

func TestAnITFParameterThatChangesBetweenStatesIsRefused(t *testing.T) {
	doc := `{"params": ["N"], "vars": ["x"], "states": [{"N": 1, "x": 0}, {"N": 2, "x": 1}]}`

	_, err := FromITF([]byte(doc))

	require.ErrorContains(t, err, `parameter "N" changes`)
}

func TestITFParametersAreValuedFromTheFirstState(t *testing.T) {
	doc := `{"params": ["N"], "vars": ["x"], "states": [{"N": {"#bigint": "2"}, "x": 0}, {"N": 2, "x": 1}], "loop": 0}`

	trace, err := FromITF([]byte(doc))

	require.NoError(t, err)
	require.True(t, proto.Equal(canon.Int(2), trace.GetParam()["N"]))
	require.Equal(t, uint32(1), trace.GetLoopTo())
}

func TestADumpTraceEdgeThatSkipsAStateIsRefused(t *testing.T) {
	doc := `{"counterexample":{"action":[[[1,{"x":0}],{"name":"Next"},[3,{"x":2}]],[[2,{"x":1}],{"name":"Next"},[3,{"x":2}]]],"state":[[1,{"x":0}],[2,{"x":1}],[3,{"x":2}]]},"vars":["x"]}`

	_, err := FromTLCDumpJSON([]byte(doc))

	require.Error(t, err)
}

func TestADumpTraceNumberThatIsNotAnIntegerIsRefused(t *testing.T) {
	doc := `{"counterexample":{"action":[],"state":[[1,{"x":0.5}]]},"vars":["x"]}`

	_, err := FromTLCDumpJSON([]byte(doc))

	require.ErrorContains(t, err, "not an integer")
}

const ttracePath = "tlc-invariant-violated/captured/spec-te/files/Counter_TTrace_1794895724.tla"

func TestATTraceValueNamingAnUndeclaredIdentifierIsRefused(t *testing.T) {
	doc := strings.Replace(string(fixture(t, ttracePath)), "CONSTANTS p1, p2", "CONSTANTS p1", 1)

	_, err := FromTTrace([]byte(doc))

	require.ErrorContains(t, err, `"p2"`)
}

func TestATTraceWithAPropertyOtherThanStutteringIsRefused(t *testing.T) {
	doc := strings.Replace(string(fixture(t, ttracePath)), "_trace ==", "_prop ==\n    ~([]<>(x = 1))\n----\n\n_trace ==", 1)

	_, err := FromTTrace([]byte(doc))

	require.ErrorContains(t, err, "_prop")
}

func TestATTraceKeepsAStringThatLooksLikeAComment(t *testing.T) {
	doc := strings.Replace(string(fixture(t, ttracePath)), `pc |-> (p1 :> "Loop" @@ p2 :> "Loop")`, `pc |-> (p1 :> "\\* (* not a comment" @@ p2 :> "Loop")`, 1)

	trace, err := FromTTrace([]byte(doc))

	require.NoError(t, err)
	pc := trace.GetState()[0].GetVariable()["pc"].GetFunctionValue().GetEntry()
	require.True(t, proto.Equal(str(`\* (* not a comment`), pc[0].GetValue()))
}
