//go:build ignore

// Probes P1 to P3 of WS-00028, run once with
//   go get github.com/tailscale/hujson@v0.0.0-20260727124030-b80ff77dac4f
//   go run ./spikes/ws-00028/probe
// from the repository root, then go.mod and go.sum restored. Not a test.
package main

import (
	"bytes"
	"fmt"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
)

const manifest = `// Top of file: the model of a counter.
{
  "model": "Counter", // end of a line
  "status": "MODEL_STATUS_ACTIVE",
  "qualification": "q",
  "check": [
    // ariadne-kadmou[first|evidences|kadmos://oikos/x.md]
    {"id": "counter.safety", "tool": "TOOL_TLC",
      "mode": "MODE_EXHAUSTIVE", "module": "Counter.tla",
      "dumpDot": true,
      // before a closing brace
    },
    /* block above the second */ {"id": "counter.parse", "tool": "TOOL_SANY", "mode": "MODE_PARSE", "module": "Counter.tla"},
  ],
}
`

func main() {
	fmt.Println("== P1: formatter keeps comments, idempotent, leading extra per element")
	f1, err := hujson.Format([]byte(manifest))
	must(err)
	f2, err := hujson.Format(f1)
	must(err)
	fmt.Printf("formatted once:\n%s\n", f1)
	for _, c := range []string{"// Top of file", "// end of a line", "// ariadne-kadmou[first", "// before a closing brace", "/* block above the second */"} {
		fmt.Printf("keeps %-32q %v\n", c, bytes.Contains(f1, []byte(c)))
	}
	fmt.Println("idempotent:", bytes.Equal(f1, f2))
	v, err := hujson.Parse(f1)
	must(err)
	obj := v.Value.(*hujson.Object)
	for _, m := range obj.Members {
		if m.Name.Value.(hujson.Literal).String() != "check" {
			continue
		}
		arr := m.Value.Value.(*hujson.Array)
		for i, el := range arr.Elements {
			fmt.Printf("check[%d] BeforeExtra=%q\n", i, string(el.BeforeExtra))
		}
		fmt.Printf("array AfterExtra (before ']')=%q\n", string(arr.AfterExtra))
	}

	fmt.Println("== P2: Standardize keeps every byte offset")
	std, err := hujson.Standardize([]byte(manifest))
	must(err)
	same := len(std) == len(manifest)
	nl := true
	for i := range std {
		if (manifest[i] == '\n') != (std[i] == '\n') {
			nl = false
		}
	}
	fmt.Println("same length:", same, "newlines at the same offsets:", nl)
	bad := strings.Replace(manifest, `"dumpDot": true`, `"dumpDot": "yes"`, 1)
	stdBad, _ := hujson.Standardize([]byte(bad))
	err = protojson.Unmarshal(stdBad, &modelv0.Manifest{})
	fmt.Printf("type error:   %v\n", err)
	off := strings.Index(bad, `"yes"`)
	line := strings.Count(bad[:off], "\n") + 1
	col := off - strings.LastIndex(bad[:off], "\n")
	fmt.Printf("author's offset of the bad value: %d (line %d, column %d)\n", off, line, col)
	syn := strings.Replace(manifest, `"qualification": "q",`, `"qualification": "q" "x",`, 1)
	stdSyn, err := hujson.Standardize([]byte(syn))
	fmt.Printf("hujson syntax error: %v\n", err)
	_ = stdSyn

	fmt.Println("== P3: key spellings and unknown enum names")
	try := func(name, js string, opts protojson.UnmarshalOptions) {
		m := &modelv0.Manifest{}
		err := opts.Unmarshal([]byte(js), m)
		fmt.Printf("%-44s err=%v  -> %v\n", name, err, m)
	}
	strict := protojson.UnmarshalOptions{}
	loose := protojson.UnmarshalOptions{DiscardUnknown: true}
	try("camel dumpDot, sourceDependencies", `{"sourceDependencies":["a"],"check":[{"dumpDot":true,"deadlockReason":"r"}]}`, strict)
	try("snake dump_dot, source_dependencies", `{"source_dependencies":["a"],"check":[{"dump_dot":true,"deadlock_reason":"r"}]}`, strict)
	try("unknown key, strict", `{"nope":1}`, strict)
	try("unknown key, DiscardUnknown", `{"nope":1}`, loose)
	try("unknown enum name, strict", `{"status":"MODEL_STATUS_NOPE"}`, strict)
	try("unknown enum name, DiscardUnknown", `{"model":"M","status":"MODEL_STATUS_NOPE"}`, loose)
	try("unknown enum in repeated msg, Discard", `{"check":[{"id":"a","tool":"TOOL_NOPE"}]}`, loose)
	try("enum by number", `{"status":1}`, strict)
	try("enum by unknown number", `{"status":7}`, strict)
	try("duplicate key", `{"model":"A","model":"B"}`, strict)
	try("null for a scalar and a message", `{"model":null,"check":[{"expect":null}]}`, strict)
	try("both snake and camel of one field", `{"sourceDependencies":["a"],"source_dependencies":["b"]}`, strict)
	try("both members of a oneof", `{"check":[{"expect":{"holding":"HOLDING_CLASS_HOLDS","violation":{}}}]}`, strict)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
