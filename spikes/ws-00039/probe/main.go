//go:build ignore

// Probe Q5: do daidalos's trace readers take the counterexamples the Quint
// route produces?
//
// Run from the repository root, after `go tool buf generate`:
//
//	go run spikes/ws-00039/probe/main.go spikes/ws-00039/itf/*.json
//
// A file whose name ends in `.itf.json` is read with traceconv.FromITF, one
// ending in `.dump.json` (TLC's `-dumpTrace json`) with
// traceconv.FromTLCDumpJSON. For each it prints whether the reader accepts
// it and, when it does, the number of states, loop_to, stuttering, the
// variable names and the action of every step.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/abrosimov/daidalos/internal/traceconv"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
)

func main() {
	for _, path := range os.Args[1:] {
		name := filepath.Base(path)
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("%s: cannot read: %v\n", name, err)
			continue
		}
		var trace *tracev0.Trace
		switch {
		case strings.HasSuffix(name, ".itf.json"):
			trace, err = traceconv.FromITF(data)
		case strings.HasSuffix(name, ".dump.json"):
			trace, err = traceconv.FromTLCDumpJSON(data)
		default:
			continue
		}
		if err != nil {
			fmt.Printf("%s: REFUSED: %v\n", name, err)
			continue
		}
		loop := "none"
		if trace.LoopTo != nil {
			loop = fmt.Sprint(*trace.LoopTo)
		}
		var actions []string
		for _, s := range trace.State {
			if a := s.GetAction(); a != nil {
				actions = append(actions, a.GetName())
			}
		}
		fmt.Printf("%s: accepted: %d states, loop_to %s, stuttering %v\n  variables %q\n  actions %q\n",
			name, len(trace.State), loop, trace.GetStuttering(), trace.Variable, actions)
	}
}
