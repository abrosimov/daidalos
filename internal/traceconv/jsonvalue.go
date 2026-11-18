package traceconv

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/abrosimov/daidalos/internal/canon"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

// decodeStrict reads exactly one JSON value into v, refusing unknown object
// keys and keeping numbers as their numerals.
func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err == nil {
		return errors.New("trailing data after the JSON value")
	}
	return nil
}

func decodeAny(data []byte) (any, error) {
	var v any
	if err := decodeStrict(data, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func integerOf(n json.Number) (*tracev0.Value, error) {
	if strings.ContainsAny(n.String(), ".eE+") {
		return nil, fmt.Errorf("number %s is not an integer", n)
	}
	return canon.Integer(n.String())
}

// plainJSONValue reads a value with JSON's own types: a number is an integer,
// an array a sequence, an object a record.
func plainJSONValue(v any) (*tracev0.Value, error) {
	switch x := v.(type) {
	case json.Number:
		return integerOf(x)
	case string:
		return &tracev0.Value{Kind: &tracev0.Value_StringValue{StringValue: x}}, nil
	case bool:
		return &tracev0.Value{Kind: &tracev0.Value_BoolValue{BoolValue: x}}, nil
	case []any:
		elements := make([]*tracev0.Value, 0, len(x))
		for i, e := range x {
			ev, err := plainJSONValue(e)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i+1, err)
			}
			elements = append(elements, ev)
		}
		return canon.Sequence(elements...), nil
	case map[string]any:
		fields := make(map[string]*tracev0.Value, len(x))
		for name, e := range x {
			ev, err := plainJSONValue(e)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", name, err)
			}
			fields[name] = ev
		}
		return canon.Record(fields), nil
	default:
		return nil, fmt.Errorf("JSON null is not a TLA+ value")
	}
}
