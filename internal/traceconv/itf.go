package traceconv

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

type itfDocument struct {
	Meta   map[string]json.RawMessage   `json:"#meta"`
	Params []string                     `json:"params"`
	Vars   []string                     `json:"vars"`
	States []map[string]json.RawMessage `json:"states"`
	Loop   *int                         `json:"loop"`
}

const itfMetaKey = "#meta"

// FromITF converts Apalache's Informal Trace Format (ADR-015) literally:
// every variable it lists is kept, auxiliaries of the temporal encoding
// included, and `loop_to` comes only from `loop`.
func FromITF(data []byte) (*tracev0.Trace, error) {
	var doc itfDocument
	if err := decodeStrict(data, &doc); err != nil {
		return nil, fmt.Errorf("reading the ITF document: %w", err)
	}
	if len(doc.States) == 0 {
		return nil, fmt.Errorf("the ITF document holds no state")
	}
	meta, err := itfMeta(doc.Meta)
	if err != nil {
		return nil, err
	}
	trace := &tracev0.Trace{Meta: meta, Variable: doc.Vars}
	known := map[string]bool{itfMetaKey: true}
	for _, name := range slices.Concat(doc.Vars, doc.Params) {
		if known[name] {
			return nil, fmt.Errorf("%q is listed twice among the variables and parameters", name)
		}
		known[name] = true
	}
	for i, raw := range doc.States {
		for key := range raw {
			if !known[key] {
				return nil, fmt.Errorf("state %d: key %q is neither a variable nor a parameter", i+1, key)
			}
		}
		vars, err := itfValues(raw, doc.Vars)
		if err != nil {
			return nil, fmt.Errorf("state %d: %w", i+1, err)
		}
		trace.State = append(trace.State, &tracev0.State{Variable: vars})
		params, err := itfValues(raw, doc.Params)
		if err != nil {
			return nil, fmt.Errorf("state %d: %w", i+1, err)
		}
		if i == 0 && len(params) > 0 {
			trace.Param = params
			continue
		}
		for name, v := range params {
			if !equalValues(v, trace.Param[name]) {
				return nil, fmt.Errorf("state %d: parameter %q changes its value", i+1, name)
			}
		}
	}
	if doc.Loop != nil {
		if *doc.Loop < 0 || *doc.Loop >= len(trace.State) {
			return nil, fmt.Errorf("loop %d names no state of the %d", *doc.Loop, len(trace.State))
		}
		trace.LoopTo = proto.Uint32(uint32(*doc.Loop + 1))
	}
	written, err := canon.Written(trace)
	if err != nil {
		return nil, fmt.Errorf("the ITF trace: %w", err)
	}
	return written, nil
}

func itfMeta(raw map[string]json.RawMessage) (*tracev0.TraceMeta, error) {
	meta := &tracev0.TraceMeta{Format: tracev0.NativeFormat_NATIVE_FORMAT_ITF}
	if types, ok := raw["varTypes"]; ok {
		if err := decodeStrict(types, &meta.VariableType); err != nil {
			return nil, fmt.Errorf("reading #meta.varTypes: %w", err)
		}
	}
	if description, ok := raw["description"]; ok {
		if err := decodeStrict(description, &meta.Description); err != nil {
			return nil, fmt.Errorf("reading #meta.description: %w", err)
		}
	}
	return meta, nil
}

func itfValues(raw map[string]json.RawMessage, names []string) (map[string]*tracev0.Value, error) {
	if len(names) == 0 {
		return nil, nil
	}
	out := make(map[string]*tracev0.Value, len(names))
	for _, name := range names {
		rawValue, ok := raw[name]
		if !ok {
			return nil, fmt.Errorf("has no value for %q", name)
		}
		parsed, err := decodeAny(rawValue)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", name, err)
		}
		if out[name], err = itfValue(parsed); err != nil {
			return nil, fmt.Errorf("%q: %w", name, err)
		}
	}
	return out, nil
}

// itfValue reads one ITF expression: a JSON number, string, Boolean or array,
// one of ADR-015's `#` objects, or a plain object as a record.
func itfValue(v any) (*tracev0.Value, error) {
	switch x := v.(type) {
	case json.Number:
		return integerOf(x)
	case string:
		return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: x}}, nil
	case bool:
		return &tracev0.Value{Kind: &tracev0.Value_BoolValue{BoolValue: x}}, nil
	case []any:
		elements, err := itfList(x)
		if err != nil {
			return nil, err
		}
		return canon.Sequence(elements...), nil
	case map[string]any:
		return itfObject(x)
	default:
		return nil, fmt.Errorf("JSON null is not an ITF expression")
	}
}

func itfList(items []any) ([]*tracev0.Value, error) {
	out := make([]*tracev0.Value, 0, len(items))
	for i, item := range items {
		v, err := itfValue(item)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

func itfObject(obj map[string]any) (*tracev0.Value, error) {
	for key, inner := range obj {
		if !strings.HasPrefix(key, "#") {
			continue
		}
		if len(obj) != 1 {
			return nil, fmt.Errorf("an object with the key %q has other keys", key)
		}
		return itfTagged(key, inner)
	}
	fields := make(map[string]*tracev0.Value, len(obj))
	for name, item := range obj {
		v, err := itfValue(item)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", name, err)
		}
		fields[name] = v
	}
	return canon.Record(fields), nil
}

func itfTagged(key string, inner any) (*tracev0.Value, error) {
	switch key {
	case "#bigint":
		numeral, ok := inner.(string)
		if !ok {
			return nil, fmt.Errorf("#bigint holds no string")
		}
		return canon.Integer(numeral)
	case "#tup", "#set":
		items, ok := inner.([]any)
		if !ok {
			return nil, fmt.Errorf("%s holds no array", key)
		}
		elements, err := itfList(items)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if key == "#set" {
			return canon.Set(elements...), nil
		}
		return canon.Sequence(elements...), nil
	case "#map":
		return itfMap(inner)
	case "#unserializable":
		text, ok := inner.(string)
		if !ok {
			return nil, fmt.Errorf("#unserializable holds no string")
		}
		return &tracev0.Value{Kind: &tracev0.Value_UnserializableValue{UnserializableValue: &tracev0.UnserializableValue{Text: text}}}, nil
	default:
		return nil, fmt.Errorf("%q is not a key of ITF", key)
	}
}

func itfMap(inner any) (*tracev0.Value, error) {
	pairs, ok := inner.([]any)
	if !ok {
		return nil, fmt.Errorf("#map holds no array")
	}
	f := &tracev0.FunctionValue{}
	for i, p := range pairs {
		pair, ok := p.([]any)
		if !ok || len(pair) != 2 {
			return nil, fmt.Errorf("#map entry %d is not a pair", i+1)
		}
		key, err := itfValue(pair[0])
		if err != nil {
			return nil, fmt.Errorf("#map entry %d key: %w", i+1, err)
		}
		value, err := itfValue(pair[1])
		if err != nil {
			return nil, fmt.Errorf("#map entry %d value: %w", i+1, err)
		}
		f.Entry = append(f.Entry, &tracev0.FunctionEntry{Key: key, Value: value})
	}
	return &tracev0.Value{Kind: &tracev0.Value_FunctionValue{FunctionValue: f}}, nil
}
