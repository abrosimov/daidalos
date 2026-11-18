// Package canon is the canonical form of daidalos.trace.v0 values and traces,
// the order on values and the trace digest, exactly as the header of
// proto/daidalos/trace/v0/trace.proto defines them.
package canon

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/jsonform"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

var numeral = regexp.MustCompile(`^-?[0-9]+$`)

// Value is canon(v). It refuses a value with no kind set, a big integer that
// is not a decimal numeral, and a function with two equal keys.
func Value(v *tracev0.Value) (*tracev0.Value, error) {
	switch k := v.GetKind().(type) {
	case *tracev0.Value_BoolValue, *tracev0.Value_IntValue, *tracev0.Value_StringValue,
		*tracev0.Value_ModelValue, *tracev0.Value_UnserializableValue:
		return proto.CloneOf(v), nil
	case *tracev0.Value_BigIntValue:
		return Integer(k.BigIntValue)
	case *tracev0.Value_SequenceValue:
		elements, err := values(k.SequenceValue.GetElement())
		if err != nil {
			return nil, err
		}
		return Sequence(elements...), nil
	case *tracev0.Value_SetValue:
		elements, err := values(k.SetValue.GetElement())
		if err != nil {
			return nil, err
		}
		slices.SortFunc(elements, Compare)
		elements = slices.CompactFunc(elements, func(a, b *tracev0.Value) bool { return Compare(a, b) == 0 })
		return Set(elements...), nil
	case *tracev0.Value_RecordValue:
		if len(k.RecordValue.GetField()) == 0 {
			return Sequence(), nil
		}
		fields := make(map[string]*tracev0.Value, len(k.RecordValue.GetField()))
		for name, fv := range k.RecordValue.GetField() {
			c, err := Value(fv)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", name, err)
			}
			fields[name] = c
		}
		return Record(fields), nil
	case *tracev0.Value_FunctionValue:
		return function(k.FunctionValue.GetEntry())
	default:
		return nil, fmt.Errorf("a value has no kind set")
	}
}

func Int(i int64) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_IntValue{IntValue: i}}
}

func Sequence(elements ...*tracev0.Value) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_SequenceValue{SequenceValue: &tracev0.SequenceValue{Element: elements}}}
}

func Set(elements ...*tracev0.Value) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_SetValue{SetValue: &tracev0.SetValue{Element: elements}}}
}

func Record(fields map[string]*tracev0.Value) *tracev0.Value {
	return &tracev0.Value{Kind: &tracev0.Value_RecordValue{RecordValue: &tracev0.RecordValue{Field: fields}}}
}

// Integer is an integer from its decimal numeral, in canonical form.
func Integer(text string) (*tracev0.Value, error) {
	if !numeral.MatchString(text) {
		return nil, fmt.Errorf("%q is not a decimal numeral", text)
	}
	n, _ := new(big.Int).SetString(text, 10)
	if n.IsInt64() {
		return Int(n.Int64()), nil
	}
	return &tracev0.Value{Kind: &tracev0.Value_BigIntValue{BigIntValue: n.String()}}, nil
}

func values(in []*tracev0.Value) ([]*tracev0.Value, error) {
	out := make([]*tracev0.Value, 0, len(in))
	for i, v := range in {
		c, err := Value(v)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i+1, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func function(entries []*tracev0.FunctionEntry) (*tracev0.Value, error) {
	canonical := make([]*tracev0.FunctionEntry, 0, len(entries))
	for i, e := range entries {
		key, err := Value(e.GetKey())
		if err != nil {
			return nil, fmt.Errorf("key of entry %d: %w", i+1, err)
		}
		result, err := Value(e.GetValue())
		if err != nil {
			return nil, fmt.Errorf("result of entry %d: %w", i+1, err)
		}
		canonical = append(canonical, &tracev0.FunctionEntry{Key: key, Value: result})
	}
	slices.SortFunc(canonical, func(a, b *tracev0.FunctionEntry) int { return Compare(a.GetKey(), b.GetKey()) })
	for i := 1; i < len(canonical); i++ {
		if Compare(canonical[i-1].GetKey(), canonical[i].GetKey()) == 0 {
			return nil, fmt.Errorf("two entries have the key %s, so the value is not a function", canonical[i].GetKey())
		}
	}
	if overOneToN(canonical) {
		results := make([]*tracev0.Value, 0, len(canonical))
		for _, e := range canonical {
			results = append(results, e.GetValue())
		}
		return Sequence(results...), nil
	}
	if overStrings(canonical) {
		fields := make(map[string]*tracev0.Value, len(canonical))
		for _, e := range canonical {
			fields[e.GetKey().GetStringValue()] = e.GetValue()
		}
		return Record(fields), nil
	}
	return &tracev0.Value{Kind: &tracev0.Value_FunctionValue{FunctionValue: &tracev0.FunctionValue{Entry: canonical}}}, nil
}

// overOneToN holds for sorted, distinct keys exactly 1, ..., n, and for no
// key at all.
func overOneToN(sorted []*tracev0.FunctionEntry) bool {
	for i, e := range sorted {
		k, ok := e.GetKey().GetKind().(*tracev0.Value_IntValue)
		if !ok || k.IntValue != int64(i+1) {
			return false
		}
	}
	return true
}

func overStrings(entries []*tracev0.FunctionEntry) bool {
	for _, e := range entries {
		if _, ok := e.GetKey().GetKind().(*tracev0.Value_StringValue); !ok {
			return false
		}
	}
	return true
}

func rank(v *tracev0.Value) int {
	switch v.GetKind().(type) {
	case *tracev0.Value_BoolValue:
		return 0
	case *tracev0.Value_IntValue, *tracev0.Value_BigIntValue:
		return 1
	case *tracev0.Value_StringValue:
		return 2
	case *tracev0.Value_ModelValue:
		return 3
	case *tracev0.Value_SequenceValue:
		return 4
	case *tracev0.Value_SetValue:
		return 5
	case *tracev0.Value_RecordValue:
		return 6
	case *tracev0.Value_FunctionValue:
		return 7
	default:
		return 8
	}
}

// Compare is the order on canonical values: by kind, then within the kind.
func Compare(a, b *tracev0.Value) int {
	if c := cmp.Compare(rank(a), rank(b)); c != 0 {
		return c
	}
	switch x := a.GetKind().(type) {
	case *tracev0.Value_BoolValue:
		return cmp.Compare(boolRank(x.BoolValue), boolRank(b.GetBoolValue()))
	case *tracev0.Value_IntValue, *tracev0.Value_BigIntValue:
		return integerOf(a).Cmp(integerOf(b))
	case *tracev0.Value_StringValue:
		return strings.Compare(x.StringValue, b.GetStringValue())
	case *tracev0.Value_ModelValue:
		return strings.Compare(x.ModelValue, b.GetModelValue())
	case *tracev0.Value_SequenceValue:
		return slices.CompareFunc(x.SequenceValue.GetElement(), b.GetSequenceValue().GetElement(), Compare)
	case *tracev0.Value_SetValue:
		return slices.CompareFunc(x.SetValue.GetElement(), b.GetSetValue().GetElement(), Compare)
	case *tracev0.Value_RecordValue:
		return slices.CompareFunc(recordPairs(x.RecordValue), recordPairs(b.GetRecordValue()), comparePairs)
	case *tracev0.Value_FunctionValue:
		return slices.CompareFunc(x.FunctionValue.GetEntry(), b.GetFunctionValue().GetEntry(), compareEntries)
	default:
		return strings.Compare(a.GetUnserializableValue().GetText(), b.GetUnserializableValue().GetText())
	}
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func integerOf(v *tracev0.Value) *big.Int {
	if b, ok := v.GetKind().(*tracev0.Value_BigIntValue); ok {
		n, ok := new(big.Int).SetString(b.BigIntValue, 10)
		if ok {
			return n
		}
	}
	return big.NewInt(v.GetIntValue())
}

type pair struct {
	name  string
	value *tracev0.Value
}

func recordPairs(r *tracev0.RecordValue) []pair {
	pairs := make([]pair, 0, len(r.GetField()))
	for name, v := range r.GetField() {
		pairs = append(pairs, pair{name, v})
	}
	slices.SortFunc(pairs, func(a, b pair) int { return strings.Compare(a.name, b.name) })
	return pairs
}

func comparePairs(a, b pair) int {
	if c := strings.Compare(a.name, b.name); c != 0 {
		return c
	}
	return Compare(a.value, b.value)
}

func compareEntries(a, b *tracev0.FunctionEntry) int {
	if c := Compare(a.GetKey(), b.GetKey()); c != 0 {
		return c
	}
	return Compare(a.GetValue(), b.GetValue())
}

// Written is the trace as a writer writes it: canon(t) with its meta and
// action locations kept. It refuses a state whose variables are not exactly
// the trace's.
func Written(t *tracev0.Trace) (*tracev0.Trace, error) {
	out := &tracev0.Trace{
		Meta:       proto.CloneOf(t.GetMeta()),
		Variable:   slices.Sorted(slices.Values(t.GetVariable())),
		Stuttering: t.GetStuttering(),
	}
	if t.LoopTo != nil {
		out.LoopTo = proto.Uint32(t.GetLoopTo())
	}
	if len(slices.Compact(slices.Clone(out.Variable))) != len(out.Variable) {
		return nil, fmt.Errorf("a variable is listed twice")
	}
	var err error
	if out.Param, err = valueMap(t.GetParam()); err != nil {
		return nil, fmt.Errorf("parameter %w", err)
	}
	for i, s := range t.GetState() {
		state, err := writtenState(s, out.Variable)
		if err != nil {
			return nil, fmt.Errorf("state %d: %w", i+1, err)
		}
		state.Index = uint32(i + 1)
		out.State = append(out.State, state)
	}
	if out.LoopTo != nil && (*out.LoopTo < 1 || int(*out.LoopTo) > len(out.State)) {
		return nil, fmt.Errorf("loop_to %d names no state of the %d", *out.LoopTo, len(out.State))
	}
	return out, nil
}

// Trace is canon(t): the written form with meta and every action location
// cleared, the form two traces are compared in.
func Trace(t *tracev0.Trace) (*tracev0.Trace, error) {
	out, err := Written(t)
	if err != nil {
		return nil, err
	}
	out.Meta = nil
	for _, s := range out.GetState() {
		if s.GetAction() != nil {
			s.Action.Location = nil
		}
	}
	return out, nil
}

func writtenState(s *tracev0.State, variables []string) (*tracev0.State, error) {
	if len(s.GetVariable()) != len(variables) {
		return nil, fmt.Errorf("carries %d variables, not the trace's %d", len(s.GetVariable()), len(variables))
	}
	vars, err := valueMap(s.GetVariable())
	if err != nil {
		return nil, fmt.Errorf("variable %w", err)
	}
	for _, name := range variables {
		if _, ok := vars[name]; !ok {
			return nil, fmt.Errorf("has no value for variable %q", name)
		}
	}
	out := &tracev0.State{Variable: vars}
	if a := s.GetAction(); a != nil {
		params, err := valueMap(a.GetParam())
		if err != nil {
			return nil, fmt.Errorf("action parameter %w", err)
		}
		out.Action = &tracev0.Action{Name: a.GetName(), Location: proto.CloneOf(a.GetLocation()), Param: params}
	}
	return out, nil
}

func valueMap(in map[string]*tracev0.Value) (map[string]*tracev0.Value, error) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make(map[string]*tracev0.Value, len(in))
	for name, v := range in {
		c, err := Value(v)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", name, err)
		}
		out[name] = c
	}
	return out, nil
}

// TraceSHA256 is the `trace_sha256` of a trace: the lowercase hex SHA-256 of
// the canonical JSON of canon(t).
func TraceSHA256(t *tracev0.Trace) (string, error) {
	c, err := Trace(t)
	if err != nil {
		return "", err
	}
	data, err := jsonform.Canonical(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
