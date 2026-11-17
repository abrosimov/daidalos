package traceconv

import (
	"encoding/json"
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

type dumpDocument struct {
	Counterexample *struct {
		Action []json.RawMessage `json:"action"`
		State  []json.RawMessage `json:"state"`
	} `json:"counterexample"`
	Vars []string `json:"vars"`
}

type dumpAction struct {
	Name     string `json:"name"`
	Location *struct {
		BeginLine   uint32 `json:"beginLine"`
		BeginColumn uint32 `json:"beginColumn"`
		EndLine     uint32 `json:"endLine"`
		EndColumn   uint32 `json:"endColumn"`
		Module      string `json:"module"`
	} `json:"location"`
	Context    map[string]json.RawMessage `json:"context"`
	Parameters []string                   `json:"parameters"`
}

// FromTLCDumpJSON converts TLC's `-dumpTrace json` file. Values keep JSON's
// types: TLC writes model values as strings, sets as arrays and functions as
// objects, so the trace is a second source next to the `-tool` output, not
// the one a kept counterexample is converted from (D-064).
func FromTLCDumpJSON(data []byte) (*tracev0.Trace, error) {
	var doc dumpDocument
	if err := decodeStrict(data, &doc); err != nil {
		return nil, fmt.Errorf("reading the -dumpTrace json document: %w", err)
	}
	if doc.Counterexample == nil || len(doc.Counterexample.State) == 0 {
		return nil, fmt.Errorf("the -dumpTrace json document holds no state")
	}
	trace := &tracev0.Trace{
		Meta:     &tracev0.TraceMeta{Format: tracev0.NativeFormat_NATIVE_FORMAT_TLC_DUMP_TRACE_JSON},
		Variable: doc.Vars,
	}
	for i, raw := range doc.Counterexample.State {
		vars, err := dumpState(raw, i+1, doc.Vars)
		if err != nil {
			return nil, fmt.Errorf("state %d: %w", i+1, err)
		}
		trace.State = append(trace.State, &tracev0.State{Variable: vars})
	}
	n := len(trace.State)
	actions := doc.Counterexample.Action
	if len(actions) != n-1 && len(actions) != n {
		return nil, fmt.Errorf("%d action entries for %d states", len(actions), n)
	}
	for k, raw := range actions {
		from, action, to, err := dumpEdge(raw, trace, doc.Vars)
		if err != nil {
			return nil, fmt.Errorf("action entry %d: %w", k+1, err)
		}
		switch {
		case k < n-1 && from == k+1 && to == k+2:
			trace.State[k+1].Action = action
		case k == n-1 && from == n && to == n:
			trace.Stuttering = true
		case k == n-1 && from == n && to >= 1 && to < n:
			trace.LoopTo = proto.Uint32(uint32(to))
		default:
			return nil, fmt.Errorf("action entry %d goes from state %d to state %d, which is neither the next step nor the end of the trace", k+1, from, to)
		}
	}
	written, err := canon.Written(trace)
	if err != nil {
		return nil, fmt.Errorf("the -dumpTrace json trace: %w", err)
	}
	return written, nil
}

func dumpState(raw json.RawMessage, want int, vars []string) (map[string]*tracev0.Value, error) {
	var pair []json.RawMessage
	if err := decodeStrict(raw, &pair); err != nil || len(pair) != 2 {
		return nil, fmt.Errorf("is not a pair of a number and the variables")
	}
	var number int
	if err := decodeStrict(pair[0], &number); err != nil || number != want {
		return nil, fmt.Errorf("is numbered %s, not %d", pair[0], want)
	}
	var fields map[string]json.RawMessage
	if err := decodeStrict(pair[1], &fields); err != nil {
		return nil, fmt.Errorf("its variables are not an object: %w", err)
	}
	if len(fields) != len(vars) {
		return nil, fmt.Errorf("carries %d variables, not the %d of `vars`", len(fields), len(vars))
	}
	out := make(map[string]*tracev0.Value, len(fields))
	for _, name := range vars {
		rawValue, ok := fields[name]
		if !ok {
			return nil, fmt.Errorf("has no value for variable %q", name)
		}
		parsed, err := decodeAny(rawValue)
		if err != nil {
			return nil, fmt.Errorf("variable %q: %w", name, err)
		}
		if out[name], err = plainJSONValue(parsed); err != nil {
			return nil, fmt.Errorf("variable %q: %w", name, err)
		}
	}
	return out, nil
}

// dumpEdge reads one entry [[i, s_i], a, [j, s_j]] and checks that both
// embedded states are those of the state list.
func dumpEdge(raw json.RawMessage, trace *tracev0.Trace, vars []string) (int, *tracev0.Action, int, error) {
	var triple []json.RawMessage
	if err := decodeStrict(raw, &triple); err != nil || len(triple) != 3 {
		return 0, nil, 0, fmt.Errorf("is not a triple of a state, an action and a state")
	}
	from, err := embeddedState(triple[0], trace, vars)
	if err != nil {
		return 0, nil, 0, fmt.Errorf("source: %w", err)
	}
	to, err := embeddedState(triple[2], trace, vars)
	if err != nil {
		return 0, nil, 0, fmt.Errorf("target: %w", err)
	}
	var a dumpAction
	if err := decodeStrict(triple[1], &a); err != nil {
		return 0, nil, 0, fmt.Errorf("the action: %w", err)
	}
	action := &tracev0.Action{Name: a.Name}
	if l := a.Location; l != nil {
		action.Location = &tracev0.SourceLocation{Module: l.Module, BeginLine: l.BeginLine, BeginColumn: l.BeginColumn, EndLine: l.EndLine, EndColumn: l.EndColumn}
	}
	for name, rawValue := range a.Context {
		parsed, err := decodeAny(rawValue)
		if err != nil {
			return 0, nil, 0, fmt.Errorf("parameter %q: %w", name, err)
		}
		v, err := plainJSONValue(parsed)
		if err != nil {
			return 0, nil, 0, fmt.Errorf("parameter %q: %w", name, err)
		}
		if action.Param == nil {
			action.Param = map[string]*tracev0.Value{}
		}
		action.Param[name] = v
	}
	return from, action, to, nil
}

func embeddedState(raw json.RawMessage, trace *tracev0.Trace, vars []string) (int, error) {
	var pair []json.RawMessage
	if err := decodeStrict(raw, &pair); err != nil || len(pair) != 2 {
		return 0, fmt.Errorf("is not a pair of a number and the variables")
	}
	var number int
	if err := decodeStrict(pair[0], &number); err != nil || number < 1 || number > len(trace.GetState()) {
		return 0, fmt.Errorf("number %s names no state of the list", pair[0])
	}
	embedded, err := dumpState(raw, number, vars)
	if err != nil {
		return 0, err
	}
	listed := trace.GetState()[number-1].GetVariable()
	if !sameValues(embedded, listed) {
		return 0, fmt.Errorf("state %d differs from state %d of the state list", number, number)
	}
	return number, nil
}

func sameValues(a, b map[string]*tracev0.Value) bool {
	if len(a) != len(b) {
		return false
	}
	names := make([]string, 0, len(a))
	for name := range a {
		names = append(names, name)
	}
	return !slices.ContainsFunc(names, func(name string) bool {
		other, ok := b[name]
		return !ok || !equalValues(a[name], other)
	})
}

func equalValues(a, b *tracev0.Value) bool {
	ca, errA := canon.Value(a)
	cb, errB := canon.Value(b)
	return errA == nil && errB == nil && proto.Equal(ca, cb)
}
