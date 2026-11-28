// Command mangle runs rules/mangle/rules.mg on the tab-separated facts of
// spikes/ws-00040, embedded as a Go library: no process, no runtime besides
// the Go binary itself.
//
//	go run . -relations ../facts/RELATIONS.tsv -facts DIR -rules ../rules/mangle/rules.mg
//	go run . ... -why 'finding("R06", "blocking", "misspelt-manifest-key-refused", X)'
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"

	"codeberg.org/TauCeti/mangle-go/analysis"
	"codeberg.org/TauCeti/mangle-go/ast"
	"codeberg.org/TauCeti/mangle-go/engine"
	"codeberg.org/TauCeti/mangle-go/factstore"
	"codeberg.org/TauCeti/mangle-go/parse"
	"codeberg.org/TauCeti/mangle-go/provenance"
)

func main() {
	relations := flag.String("relations", "", "facts/RELATIONS.tsv")
	dir := flag.String("facts", "", "directory of <relation>.facts files")
	rules := flag.String("rules", "", "Mangle source")
	why := flag.String("why", "", "an atom to explain instead of printing the results")
	limit := flag.Int("limit", 5_000_000, "the most facts evaluation may create")
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	storeKind := flag.String("store", "multi", "fact store: simple (one list per predicate) or multi (indexed on every argument)")
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err == nil && pprof.StartCPUProfile(f) == nil {
			defer pprof.StopCPUProfile()
		}
	}
	if err := run(args{*relations, *dir, *rules, *why, *storeKind, *limit}); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		pprof.StopCPUProfile()
		os.Exit(1)
	}
}

type args struct {
	relations, dir, rules, why, store string
	limit                             int
}

func run(a args) error {
	var store factstore.FactStore
	switch a.store {
	case "simple":
		s := factstore.NewSimpleInMemoryStore()
		store = &s
	case "multi":
		s := factstore.NewMultiIndexedInMemoryStore()
		store = &s
	default:
		return fmt.Errorf("unknown store %q", a.store)
	}
	known := map[ast.PredicateSym]ast.Decl{}
	rels, err := os.ReadFile(a.relations)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(rels), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		arity, _ := strconv.Atoi(cols[1])
		sym := ast.PredicateSym{Symbol: cols[0], Arity: arity}
		known[sym] = ast.NewSyntheticDeclFromSym(sym)
		f, err := os.Open(filepath.Join(a.dir, cols[0]+".facts"))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			vals := strings.Split(sc.Text(), "\t")
			if len(vals) != arity {
				return fmt.Errorf("%s: %d columns, want %d: %q", cols[0], len(vals), arity, sc.Text())
			}
			terms := make([]ast.BaseTerm, len(vals))
			for i, v := range vals {
				terms[i] = ast.String(v)
			}
			store.Add(ast.NewAtom(cols[0], terms...))
		}
		f.Close()
	}
	src, err := os.Open(a.rules)
	if err != nil {
		return err
	}
	defer src.Close()
	unit, err := parse.Unit(src)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	pi, err := analysis.AnalyzeOneUnit(unit, known)
	if err != nil {
		return fmt.Errorf("analyze: %w", err)
	}
	strata, predToStratum, err := analysis.Stratify(analysis.Program{
		EdbPredicates: pi.EdbPredicates, IdbPredicates: pi.IdbPredicates, Rules: pi.Rules,
	})
	if err != nil {
		return fmt.Errorf("stratify: %w", err)
	}
	var rec *provenance.MemoryRecorder
	opts := []engine.EvalOption{engine.WithCreatedFactLimit(a.limit)}
	if a.why != "" {
		rec = provenance.NewMemoryRecorder()
		opts = append(opts, engine.WithDerivationRecorder(rec))
	}
	if _, err := engine.EvalStratifiedProgramWithStats(pi, strata, predToStratum, store, opts...); err != nil {
		return fmt.Errorf("eval: %w", err)
	}
	if a.why != "" {
		goal, err := parse.Atom(a.why)
		if err != nil {
			return err
		}
		proofs, err := provenance.BuildFromRecording(rec, store, goal, provenance.Options{MaxProofs: 1})
		if err != nil {
			return err
		}
		return provenance.Print(os.Stdout, proofs)
	}
	for _, p := range []ast.PredicateSym{{Symbol: "finding", Arity: 4}, {Symbol: "gate", Arity: 2}, {Symbol: "missing", Arity: 3}} {
		err := store.GetFacts(ast.NewQuery(p), func(at ast.Atom) error {
			parts := []string{p.Symbol}
			for _, t := range at.Args {
				c := t.(ast.Constant)
				if s, err := c.StringValue(); err == nil {
					parts = append(parts, s)
				} else if n, err := c.NumberValue(); err == nil {
					parts = append(parts, strconv.FormatInt(n, 10))
				} else {
					parts = append(parts, c.String())
				}
			}
			fmt.Println(strings.Join(parts, "\t"))
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
