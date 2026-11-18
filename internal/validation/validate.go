// Package validation decides the rules of a model directory that need no run
// of a check, over the manifest and the configurations and modules it names.
package validation

// ariadne-kadmou[validate-a-model-directory|implements|kadmos://oikos/requirements/2026/10/REQ-00017-validate-a-model-directory.md]

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

// reservedDirectories hold what the tool writes; the manifest names nothing
// in them (D-016).
var reservedDirectories = []string{"counterexamples", ".build"}

// The PlusCal translator's own marker of an algorithm, in either syntax.
var pluscalAlgorithm = regexp.MustCompile(`--(?:fair\s+)?algorithm\b`)

// Input is what validation reads: the mount, the model directory inside it,
// the library registry, and the parser every listed module goes through.
type Input struct {
	// Mount is the directory mounted into the container: the model directory
	// or an ancestor of it, such as the model's repository.
	Mount fs.FS
	// Dir is the model directory inside Mount, slash-separated; "." when the
	// model directory is the mount.
	Dir      string
	Registry *registryv0.LibraryRegistry
	Parser   ModuleParser
}

// ModuleParser parses a module with the pinned SANY.
type ModuleParser interface {
	// ParseModule parses module, a path inside the mount, with the
	// directories of searchPath, inside the mount, searched before the
	// registry's library path. It returns SANY's report when the module does
	// not parse and "" when it does.
	ParseModule(module string, searchPath []string) (string, error)
}

// Validate reports every finding of the model directory, the manifest's own
// first and in its order, then the directory's, the modules' and the
// references'. An error is a failure to read a file for a reason other than
// its absence, or to run SANY, which no edit of the model would answer.
func Validate(in Input) ([]Finding, error) {
	_, findings, err := ValidManifest(in)
	return findings, err
}

// ValidManifest validates the model directory as Validate does and returns
// its manifest when there is no finding.
func ValidManifest(in Input) (*modelv0.Manifest, []Finding, error) {
	dir, err := fs.Sub(in.Mount, in.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("opening the model directory %s: %w", in.Dir, err)
	}
	m, data, findings, err := readManifest(dir)
	if err != nil || m == nil {
		return nil, findings, err
	}
	v := &validator{
		in:             in,
		dir:            dir,
		manifest:       m,
		manifestText:   data,
		modules:        map[string]*modelv0.ModuleDeclaration{},
		constructs:     map[string]bool{},
		configurations: map[string]*Configuration{},
		unreadable:     map[string]bool{},
		moduleText:     map[string][]byte{},
	}
	v.add(headerFindings(data)...)
	v.add(layoutFinding(data)...)
	v.add(enumFindings(m.ProtoReflect(), "")...)
	v.manifestFields()
	v.moduleDeclarations()
	v.constructDeclarations()
	labels := v.checkIDs()
	for i, c := range m.GetCheck() {
		if err := v.check(c, labels[i]); err != nil {
			return nil, nil, err
		}
	}
	if err := v.pluscal(labels); err != nil {
		return nil, nil, err
	}
	v.constructsEstablished()
	if err := v.directoryListing(); err != nil {
		return nil, nil, err
	}
	if err := v.modelModules(); err != nil {
		return nil, nil, err
	}
	v.namedAssumptions(labels)
	if err := v.parse(); err != nil {
		return nil, nil, err
	}
	if err := v.anchors(); err != nil {
		return nil, nil, err
	}
	v.noteReferences(labels)
	if err := v.keptCounterexamples(); err != nil {
		return nil, nil, err
	}
	if len(v.findings) > 0 {
		return nil, v.findings, nil
	}
	return m, nil, nil
}

type validator struct {
	in           Input
	dir          fs.FS
	manifest     *modelv0.Manifest
	manifestText []byte
	findings     []Finding
	// modules and constructs hold the first declaration of each well-formed
	// path and name.
	modules    map[string]*modelv0.ModuleDeclaration
	constructs map[string]bool
	// configurations caches each TLC configuration read; unreadable marks one
	// already reported, so that a file several checks name is reported once.
	configurations map[string]*Configuration
	unreadable     map[string]bool
	// moduleText holds every declared module that exists, by its path.
	moduleText map[string][]byte
	// sources are the listed modules and the source dependencies, and
	// closures what each resolves to per tool; modelModules sets them.
	sources    []*moduleSource
	resolution *resolution
	closures   map[closureKey]*closure
}

func (v *validator) add(f ...Finding) {
	v.findings = append(v.findings, f...)
}

func (v *validator) report(rule, field, format string, args ...any) {
	v.add(Finding{Rule: rule, File: ManifestFile, Field: field, Message: fmt.Sprintf(format, args...)})
}

func (v *validator) manifestFields() {
	m := v.manifest
	if strings.TrimSpace(m.GetModel()) == "" {
		v.report("R1", "model", "required: the model's name, spelt as its main module is named")
	}
	if m.GetStatus() == modelv0.ModelStatus_MODEL_STATUS_UNSPECIFIED {
		v.report("R29", "status", "required: MODEL_STATUS_ACTIVE or MODEL_STATUS_HELD")
	}
	if strings.TrimSpace(m.GetQualification()) == "" {
		v.report("R1", "qualification", "required: what the model is a candidate for and what it does not claim")
	}
	if len(m.GetModule()) == 0 {
		v.report("R1", "module", "required: at least one module")
	}
	if len(m.GetCheck()) == 0 {
		v.report("R1", "check", "required: at least one check")
	}
}

func (v *validator) moduleDeclarations() {
	for i, mod := range v.manifest.GetModule() {
		p := mod.GetPath()
		if p == "" {
			v.report("R1", "module[#"+strconv.Itoa(i+1)+"].path", "required: the module file, relative to the manifest")
			continue
		}
		field := "module[" + p + "].path"
		if problem := pathProblem(p); problem != "" {
			v.report("R3", field, "%s", problem)
			continue
		}
		if _, seen := v.modules[p]; seen {
			v.report("R1", field, "%s is declared twice; module paths are unique", p)
			continue
		}
		v.modules[p] = mod
	}
}

func (v *validator) constructDeclarations() {
	for i, k := range v.manifest.GetConstructs() {
		name := k.GetName()
		if name == "" {
			v.report("R1", "constructs[#"+strconv.Itoa(i+1)+"].name", "required: the handle checks name the construct by")
			continue
		}
		if v.constructs[name] {
			v.report("R1", "constructs["+name+"].name", "%s is declared twice; construct names are unique", name)
			continue
		}
		v.constructs[name] = true
	}
}

var checkIDSyntax = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9][A-Za-z0-9_-]*)*$`)

// checkIDs reports missing, malformed and repeated ids and returns the label
// each check's findings use: its id when that names it alone, otherwise its
// position.
func (v *validator) checkIDs() []string {
	checks := v.manifest.GetCheck()
	count := map[string]int{}
	for _, c := range checks {
		count[c.GetId()]++
	}
	labels := make([]string, len(checks))
	first := map[string]int{}
	for i, c := range checks {
		id := c.GetId()
		labels[i] = id
		if id == "" || count[id] > 1 {
			labels[i] = "#" + strconv.Itoa(i+1)
		}
		field := "check[" + labels[i] + "].id"
		switch {
		case id == "":
			v.report("R1", field, "required: the check's id")
		case !checkIDSyntax.MatchString(id):
			v.report("INV-00024", field, "%q is not a dotted id of letters, digits, '-' and '_' (such as counter.mutex.no-lock); it names the check's kept counterexample file", id)
		}
		if id == "" {
			continue
		}
		if at, seen := first[id]; seen {
			v.report("INV-00024", field, "%s is already the id of check #%d; check ids are unique within the manifest", id, at+1)
			continue
		}
		first[id] = i
	}
	return labels
}

// configuration reads the TLC configuration a check names; a file that is
// absent or not a TLC configuration is reported once, under R3, and yields nil.
func (v *validator) configuration(path, field string) (*Configuration, error) {
	if cfg, ok := v.configurations[path]; ok {
		return cfg, nil
	}
	if v.unreadable[path] {
		return nil, nil
	}
	data, err := fs.ReadFile(v.dir, path)
	if errors.Is(err, fs.ErrNotExist) {
		v.unreadable[path] = true
		v.report("R3", field, "names the configuration %s, which does not exist", path)
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the configuration %s: %w", path, err)
	}
	cfg, err := ParseConfiguration(data)
	if err != nil {
		v.unreadable[path] = true
		f := Finding{Rule: "R3", File: path, Message: "not a TLC configuration: " + err.Error()}
		var cfgErr *ConfigurationError
		if errors.As(err, &cfgErr) {
			f.Line, f.Message = cfgErr.Line, "not a TLC configuration: "+cfgErr.Message
		}
		v.add(f)
		return nil, nil
	}
	v.configurations[path] = cfg
	if cfg.Symmetry != "" && len(cfg.Properties) > 0 {
		v.add(Finding{Rule: "R12", File: path, Field: "SYMMETRY", Message: fmt.Sprintf(
			"the configuration declares the symmetry set %s and the properties %s; symmetry reduction can hide the violation of a liveness property, so a configuration with SYMMETRY checks no PROPERTY",
			cfg.Symmetry, listNames(cfg.Properties))})
	}
	return cfg, nil
}

// pluscal applies R14 to every declared module and R15 to the translation
// checks: the flag matches the module's algorithm, every PlusCal module has
// a translation check, and every translation check names a PlusCal module.
func (v *validator) pluscal(labels []string) error {
	translated := map[string]bool{}
	for i, c := range v.manifest.GetCheck() {
		if c.GetTool() != modelv0.Tool_TOOL_PLUSCAL {
			continue
		}
		mod, declared := v.modules[c.GetModule()]
		if !declared {
			continue
		}
		translated[c.GetModule()] = true
		if !mod.GetPluscal() {
			v.report("R15", "check["+labels[i]+"].module", "a translation check names %s, which is not declared pluscal", c.GetModule())
		}
	}
	for _, mod := range v.manifest.GetModule() {
		p := mod.GetPath()
		if v.modules[p] != mod {
			continue
		}
		field := "module[" + p + "]"
		data, err := fs.ReadFile(v.dir, p)
		if errors.Is(err, fs.ErrNotExist) {
			v.report("R3", field+".path", "names the module %s, which does not exist", p)
		} else if err != nil {
			return fmt.Errorf("reading the module %s: %w", p, err)
		} else {
			v.moduleText[p] = data
			hasAlgorithm := pluscalAlgorithm.Match(data)
			switch {
			case hasAlgorithm && !mod.GetPluscal():
				v.report("R14", field+".pluscal", "%s contains a PlusCal algorithm and is not declared pluscal", p)
			case !hasAlgorithm && mod.GetPluscal():
				v.report("R14", field+".pluscal", "%s is declared pluscal and contains no algorithm (no --algorithm or --fair algorithm)", p)
			}
		}
		if mod.GetPluscal() && !translated[p] {
			v.report("R15", field+".pluscal", "%s is declared pluscal and no check of tool TOOL_PLUSCAL names it, so its translation is never compared", p)
		}
	}
	return nil
}

func (v *validator) constructsEstablished() {
	namedBy := map[string][]string{}
	established := map[string]bool{}
	for _, c := range v.manifest.GetCheck() {
		holding := c.GetExpect().GetHolding() != modelv0.HoldingClass_HOLDING_CLASS_UNSPECIFIED
		for _, name := range c.GetConstructs() {
			namedBy[name] = append(namedBy[name], c.GetId())
			if holding {
				established[name] = true
			}
		}
	}
	reported := map[string]bool{}
	for _, k := range v.manifest.GetConstructs() {
		name := k.GetName()
		if !v.constructs[name] || established[name] || reported[name] {
			continue
		}
		reported[name] = true
		field := "constructs[" + name + "]"
		if by := namedBy[name]; len(by) > 0 {
			v.report("INV-00023", field, "no check expecting a holding outcome establishes %s; only %s, expecting a violation, names it", name, listNames(by))
			continue
		}
		v.report("INV-00023", field, "no check expecting a holding outcome establishes %s; no check names it", name)
	}
}

// pathProblem is empty for a path inside the model directory and outside the
// reserved directories, and says why otherwise.
func pathProblem(p string) string {
	if !fs.ValidPath(p) || strings.Contains(p, `\`) {
		return fmt.Sprintf("%q is not a path relative to the manifest inside its directory, such as spec/Counter.tla", p)
	}
	top, _, _ := strings.Cut(p, "/")
	if slices.Contains(reservedDirectories, top) {
		return fmt.Sprintf("%s lies under %s/, which the tool reserves for what it writes", p, top)
	}
	return ""
}

// listNames joins names as prose: `A`, `A and B`, `A, B and C`.
func listNames(names []string) string {
	switch len(names) {
	case 0:
		return "none"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
