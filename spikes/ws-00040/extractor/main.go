// Command extractor reads observed facts from the artefacts of a daidalos
// checkout and writes them as one tab-separated file per relation, the
// vocabulary v0 of spikes/ws-00040/vocabulary.md. It reads only files git
// tracks, so generated code (internal/pb) and scratch never enter the facts.
//
//	go run ./spikes/ws-00040/extractor -repo . -out spikes/ws-00040/facts/real
//
// The standard library only: the spike must not change the repository's
// module requirements.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// facts maps a relation name to its rows. Rows are deduplicated and sorted on
// write, so the output is byte-identical for an unchanged checkout.
type facts map[string]map[string]bool

func (f facts) add(rel string, cols ...string) {
	for i, c := range cols {
		c = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ", `"`, "'", `\`, "/").Replace(c)
		if c == "" {
			c = "none"
		}
		cols[i] = c
	}
	if f[rel] == nil {
		f[rel] = map[string]bool{}
	}
	f[rel][strings.Join(cols, "\t")] = true
}

// declare makes sure a relation's file exists even when it has no rows.
func (f facts) declare(rels ...string) {
	for _, r := range rels {
		if f[r] == nil {
			f[r] = map[string]bool{}
		}
	}
}

func (f facts) write(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	names := make([]string, 0, len(f))
	for n := range f {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		rows := make([]string, 0, len(f[n]))
		for r := range f[n] {
			rows = append(rows, r)
		}
		sort.Strings(rows)
		var b strings.Builder
		for _, r := range rows {
			b.WriteString(r)
			b.WriteByte('\n')
		}
		if err := os.WriteFile(filepath.Join(dir, n+".facts"), []byte(b.String()), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "%-24s %5d rows\n", n, len(rows))
	}
	return nil
}

// note is what the extractor keeps of one vault note.
type note struct {
	id, path, stem, subtype, status, home string
	fm                                    map[string][]string
	body                                  string
}

var (
	wikilink = regexp.MustCompile(`\[\[([^\]|#]+)(?:#[^\]|]*)?(?:\|[^\]]*)?\]\]`)
	anchorRe = regexp.MustCompile(`ariadne-kadmou\[([^|\]]+)\|([^|\]]+)\|kadmos://oikos/([^\]#]+?)(?:#([^\]]+))?\]`)
	// Frontmatter keys whose values are wikilinks to other notes.
	linkKeys = []string{"covers", "exercises", "implements", "verifies", "depends_on", "supersedes",
		"superseded_by", "blocks", "resolved_by", "serves", "related", "options_decided_in"}
)

// parseFrontmatter reads the YAML subset the vault uses: scalars, `[]`, and
// block lists of one scalar per line. Anything else is skipped.
func parseFrontmatter(text string) (map[string][]string, string, bool) {
	if !strings.HasPrefix(text, "---\n") {
		return nil, text, false
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		return nil, text, false
	}
	head, body := text[4:4+end], text[4+end+4:]
	fm := map[string][]string{}
	key := ""
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(line, "  - ") || strings.HasPrefix(line, "- ") {
			if key != "" {
				fm[key] = append(fm[key], unquote(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))))
			}
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") {
			continue
		}
		key = k
		v = strings.TrimSpace(v)
		switch v {
		case "", "[]":
			fm[key] = []string{}
		default:
			fm[key] = []string{unquote(v)}
		}
	}
	return fm, body, true
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

func first(fm map[string][]string, k string) string {
	if v := fm[k]; len(v) > 0 {
		return v[0]
	}
	return ""
}

func trackedFiles(repo string) ([]string, error) {
	out, err := exec.Command("git", "-C", repo, "ls-files").Output()
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

func main() {
	repo := flag.String("repo", ".", "repository root")
	out := flag.String("out", "facts/real", "output directory")
	flag.Parse()

	files, err := trackedFiles(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "git ls-files:", err)
		os.Exit(1)
	}
	f := facts{}
	f.declare("note", "invariant", "has_predicate", "requirement", "fm_link", "body_link", "unresolved_link",
		"anchored_by", "anchor", "code_file", "unit", "construct", "check", "check_expect", "check_construct",
		"check_property", "model_property", "spec_fairness", "kept_counterexample", "fixture_run",
		"fixture_run_violates", "note_file",
		// Observed relations the vocabulary names but no artefact of this
		// repository carries yet: committed run records, recorded assumptions,
		// and a link from a kept counterexample to its regression test.
		"run", "assumption", "cex_regression")

	notes := readNotes(*repo, files)
	byStem := map[string]string{}
	byPath := map[string]string{}
	for _, n := range notes {
		byStem[n.stem] = n.id
		byPath[strings.TrimPrefix(n.path, "docs/")] = n.id
	}
	resolve := func(src, target string) (string, bool) {
		target = strings.TrimSpace(target)
		if id, ok := byStem[target]; ok {
			return id, true
		}
		// A link may name a note by its alias (the typed handle).
		for _, n := range notes {
			if n.id == target {
				return n.id, true
			}
		}
		return target, false
	}
	for _, n := range notes {
		f.add("note", n.id, n.subtype, n.status, n.home)
		f.add("note_file", n.id, n.path)
		switch n.subtype {
		case "invariant":
			sev := first(n.fm, "severity")
			if sev == "" {
				sev = "unset"
			}
			f.add("invariant", n.id, n.status, sev)
			if first(n.fm, "predicate") != "" {
				f.add("has_predicate", n.id)
			}
		case "requirement":
			f.add("requirement", n.id, first(n.fm, "kind"))
		}
		for _, k := range linkKeys {
			for _, v := range n.fm[k] {
				m := wikilink.FindStringSubmatch(v)
				if m == nil {
					continue
				}
				if dst, ok := resolve(n.id, m[1]); ok {
					f.add("fm_link", n.id, k, dst)
				} else {
					f.add("unresolved_link", n.id, k, dst)
				}
			}
		}
		for _, s := range n.fm["anchored_by"] {
			f.add("anchored_by", n.id, s)
		}
		for _, m := range wikilink.FindAllStringSubmatch(n.body, -1) {
			if dst, ok := resolve(n.id, m[1]); ok {
				if dst != n.id {
					f.add("body_link", n.id, dst)
				}
			} else {
				f.add("unresolved_link", n.id, "body", dst)
			}
		}
	}

	readAnchors(*repo, files, byPath, f)
	readManifests(*repo, files, f)
	readConfigs(*repo, files, f)
	readFixtures(*repo, files, f)

	if err := f.write(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func readNotes(repo string, files []string) []note {
	var notes []note
	for _, p := range files {
		if !strings.HasPrefix(p, "docs/") || !strings.HasSuffix(p, ".md") || strings.HasPrefix(p, "docs/templates/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(repo, p))
		if err != nil {
			continue
		}
		fm, body, ok := parseFrontmatter(string(b))
		if !ok {
			continue
		}
		stem := strings.TrimSuffix(filepath.Base(p), ".md")
		// The typed handle is the identifier. A note without one (a concept,
		// a standard, an agent skill) is named by its vault path, because
		// stems such as SKILL repeat across the vault.
		id := first(fm, "aliases")
		if id == "" {
			id = strings.TrimSuffix(strings.TrimPrefix(p, "docs/"), ".md")
		}
		home := strings.Split(strings.TrimPrefix(p, "docs/"), "/")[0]
		notes = append(notes, note{id: id, path: p, stem: stem, subtype: first(fm, "subtype"),
			status: first(fm, "status"), home: home, fm: fm, body: body})
	}
	return notes
}

// readAnchors finds every code anchor outside the vault and the spikes.
func readAnchors(repo string, files []string, byPath map[string]string, f facts) {
	for _, p := range files {
		if strings.HasPrefix(p, "docs/") || strings.HasPrefix(p, "spikes/") {
			continue
		}
		fh, err := os.Open(filepath.Join(repo, p))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		line := 0
		found := false
		for sc.Scan() {
			line++
			for _, m := range anchorRe.FindAllStringSubmatch(sc.Text(), -1) {
				target, ok := byPath[m[3]]
				if !ok {
					target = "missing:" + m[3]
				}
				f.add("anchor", m[1], m[2], target, m[4], p, fmt.Sprint(line))
				found = true
			}
		}
		_ = fh.Close()
		if found {
			f.add("code_file", p, fileKind(p))
		}
	}
}

func fileKind(p string) string {
	switch {
	case strings.HasSuffix(p, "_test.go"):
		return "go-test"
	case strings.HasPrefix(p, "cmd/smoke/"):
		return "smoke-suite"
	case strings.Contains(p, "/testdata/"):
		return "testdata"
	case strings.HasSuffix(p, ".go"):
		return "go"
	case strings.HasSuffix(p, ".proto"):
		return "proto"
	case strings.HasPrefix(p, ".github/"):
		return "ci"
	default:
		return "config"
	}
}

// A minimal text-protobuf reader: enough for manifest.txtpb's nested
// messages of scalar fields.
type msg struct {
	fields []field
}
type field struct {
	name  string
	value string
	sub   *msg
}

func parseTxtpb(src string) *msg {
	var toks []string
	sc := bufio.NewScanner(strings.NewReader(src))
	for sc.Scan() {
		line := sc.Text()
		if i := strings.Index(line, "#"); i >= 0 && !strings.Contains(line[:i], `"`) {
			line = line[:i]
		}
		for len(line) > 0 {
			line = strings.TrimLeft(line, " \t")
			if line == "" {
				break
			}
			switch line[0] {
			case '{', '}', ':':
				toks = append(toks, line[:1])
				line = line[1:]
			case '"':
				j := strings.Index(line[1:], `"`)
				if j < 0 {
					j = len(line) - 1
				}
				toks = append(toks, line[:j+2])
				line = line[j+2:]
			default:
				j := strings.IndexAny(line, " \t{}:")
				if j < 0 {
					j = len(line)
				}
				toks = append(toks, line[:j])
				line = line[j:]
			}
		}
	}
	pos := 0
	var parse func() *msg
	parse = func() *msg {
		m := &msg{}
		for pos < len(toks) && toks[pos] != "}" {
			name := toks[pos]
			pos++
			if pos < len(toks) && toks[pos] == ":" {
				pos++
			}
			if pos < len(toks) && toks[pos] == "{" {
				pos++
				m.fields = append(m.fields, field{name: name, sub: parse()})
				pos++ // "}"
				continue
			}
			if pos < len(toks) {
				m.fields = append(m.fields, field{name: name, value: unquote(toks[pos])})
				pos++
			}
		}
		return m
	}
	return parse()
}

func (m *msg) get(name string) string {
	for _, fl := range m.fields {
		if fl.name == name && fl.sub == nil {
			return fl.value
		}
	}
	return ""
}
func (m *msg) all(name string) []field {
	var r []field
	for _, fl := range m.fields {
		if fl.name == name {
			r = append(r, fl)
		}
	}
	return r
}
func (m *msg) sub(name string) *msg {
	for _, fl := range m.fields {
		if fl.name == name && fl.sub != nil {
			return fl.sub
		}
	}
	return nil
}

func lower(enum, prefix string) string {
	return strings.ToLower(strings.TrimPrefix(enum, prefix))
}

// cfgProps maps "<unit>/<cfg>" to the properties the configuration names.
var cfgProps = map[string][][2]string{}

func readManifests(repo string, files []string, f facts) {
	for _, p := range files {
		if filepath.Base(p) != "manifest.txtpb" || strings.HasPrefix(p, "spikes/") || strings.Contains(p, "testdata") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(repo, p))
		if err != nil {
			continue
		}
		unit := filepath.Dir(p)
		root := parseTxtpb(string(b))
		f.add("unit", unit, lower(root.get("status"), "MODEL_STATUS_"))
		for _, c := range root.all("constructs") {
			f.add("construct", unit, c.sub.get("name"))
		}
		for _, c := range root.all("checks") {
			ck := c.sub
			id := unit + ":" + ck.get("id")
			f.add("check", id, unit, lower(ck.get("tool"), "TOOL_"), lower(ck.get("mode"), "MODE_"), ck.get("module"), ck.get("config"))
			if e := ck.sub("expect"); e != nil {
				if h := e.get("holding"); h != "" {
					f.add("check_expect", id, "holding", lower(h, "HOLDING_CLASS_"), "none", "none")
				}
				if v := e.sub("violation"); v != nil {
					f.add("check_expect", id, "violation", lower(v.get("class"), "VIOLATION_CLASS_"), v.get("violates"), lower(v.get("kind"), "KIND_"))
				}
			}
			for _, k := range ck.all("constructs") {
				f.add("check_construct", id, k.value)
			}
			if a := ck.sub("apalache"); a != nil {
				if inv := a.get("inv"); inv != "" {
					f.add("check_property", id, inv, "invariant")
				}
				if t := a.get("temporal"); t != "" {
					f.add("check_property", id, t, "temporal")
				}
			}
			// Kept counterexamples live at <unit>/counterexamples/<check id>.json.
			kept := filepath.Join(unit, "counterexamples", ck.get("id")+".json")
			for _, q := range files {
				if q == kept {
					f.add("kept_counterexample", id, kept)
				}
			}
			if cfg := ck.get("config"); cfg != "" {
				pending = append(pending, [3]string{id, unit, cfg})
			}
		}
	}
}

// pending holds (check, unit, config) until the configurations are read.
var pending [][3]string

var fairRe = regexp.MustCompile(`\b(WF|SF)_`)

func readConfigs(repo string, files []string, f facts) {
	for _, p := range files {
		if strings.HasPrefix(p, "spikes/") {
			continue
		}
		switch filepath.Ext(p) {
		case ".cfg":
			b, err := os.ReadFile(filepath.Join(repo, p))
			if err != nil {
				continue
			}
			section := ""
			for _, line := range strings.Split(string(b), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, `\*`) {
					continue
				}
				words := strings.Fields(line)
				switch words[0] {
				case "INVARIANT", "INVARIANTS":
					section, words = "invariant", words[1:]
				case "PROPERTY", "PROPERTIES":
					section, words = "temporal", words[1:]
				case "SPECIFICATION", "INIT", "NEXT", "CONSTANT", "CONSTANTS", "SYMMETRY", "VIEW", "CHECK_DEADLOCK", "ALIAS", "POSTCONDITION":
					section = ""
					continue
				}
				if section == "" {
					continue
				}
				for _, w := range words {
					f.add("model_property", p, w, section)
					cfgProps[p] = append(cfgProps[p], [2]string{w, section})
				}
			}
		case ".tla":
			b, err := os.ReadFile(filepath.Join(repo, p))
			if err != nil {
				continue
			}
			for _, m := range fairRe.FindAllStringSubmatch(string(b), -1) {
				f.add("spec_fairness", filepath.Dir(p), filepath.Base(p), strings.ToLower(m[1]))
			}
		}
	}
	for _, pc := range pending {
		for _, pr := range cfgProps[filepath.Join(pc[1], pc[2])] {
			f.add("check_property", pc[0], pr[0], pr[1])
		}
	}
}

func readFixtures(repo string, files []string, f facts) {
	for _, p := range files {
		if !strings.HasPrefix(p, "fixtures/") || filepath.Base(p) != "fixture.json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(repo, p))
		if err != nil {
			continue
		}
		var fx struct {
			Tool, Mode, Class string
			Violates          []string
			Runs              []struct {
				Name string
				Exit int
			}
		}
		if json.Unmarshal(b, &fx) != nil {
			continue
		}
		name := filepath.Base(filepath.Dir(p))
		for _, r := range fx.Runs {
			id := name + "/" + r.Name
			f.add("fixture_run", id, strings.ToLower(fx.Tool), strings.ToLower(fx.Mode), strings.ToLower(fx.Class), fmt.Sprint(r.Exit))
			for _, v := range fx.Violates {
				f.add("fixture_run_violates", id, v)
			}
		}
	}
}
