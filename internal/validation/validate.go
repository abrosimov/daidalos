// Package validation decides the rules of a model directory that need no run
// of a check, over the manifest and the configurations and modules it names.
package validation

// ariadne-kadmou[validate-a-model-directory|implements|kadmos://oikos/requirements/2026/10/REQ-00017-validate-a-model-directory.md]

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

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
	v, err := ValidateUnit(in)
	return v.Findings, err
}

// Validated is the outcome of validating a unit: how its manifest was read,
// every finding, and the manifest with its bytes when there is none.
type Validated struct {
	Manifest *modelv0.Manifest
	Text     []byte
	Reading  Reading
	Findings []Finding
}

// ValidateUnit validates the model directory as Validate does. Its Reading
// is set whenever the manifest was found, valid or not.
func ValidateUnit(in Input) (Validated, error) {
	dir, err := fs.Sub(in.Mount, in.Dir)
	if err != nil {
		return Validated{}, fmt.Errorf("opening the model directory %s: %w", in.Dir, err)
	}
	read, err := readManifest(dir)
	if err != nil || read.Manifest == nil {
		return Validated{Reading: read.Reading, Findings: read.Findings}, err
	}
	v := &validator{
		in:             in,
		dir:            dir,
		manifest:       read.Manifest,
		manifestFile:   read.Reading.File,
		manifestText:   read.Text,
		modules:        map[string]bool{},
		constructs:     map[string]bool{},
		configurations: map[string]*Configuration{},
		unreadable:     map[string]bool{},
		moduleText:     map[string][]byte{},
		quintSources:   map[string]bool{},
		quintText:      map[string][]byte{},
	}
	v.add(read.Findings...)
	if err := v.validate(); err != nil {
		return Validated{}, err
	}
	if len(v.findings) > 0 {
		return Validated{Reading: read.Reading, Findings: v.findings}, nil
	}
	read.Findings = nil
	return read, nil
}

func (v *validator) validate() error {
	v.manifestFields()
	if err := v.unitModules(); err != nil {
		return err
	}
	v.constructDeclarations()
	labels := v.checkIDs()
	for i, c := range v.manifest.GetChecks() {
		if err := v.check(c, labels[i]); err != nil {
			return err
		}
	}
	if err := v.pluscal(labels); err != nil {
		return err
	}
	v.constructsEstablished()
	if err := v.directoryListing(); err != nil {
		return err
	}
	if err := v.modelModules(); err != nil {
		return err
	}
	v.namedAssumptions(labels)
	if err := v.parse(); err != nil {
		return err
	}
	if err := v.anchors(); err != nil {
		return err
	}
	v.noteReferences(labels)
	return v.keptCounterexamples()
}

type validator struct {
	in       Input
	dir      fs.FS
	manifest *modelv0.Manifest
	// manifestFile is the name of the file the manifest was read from.
	manifestFile string
	manifestText []byte
	findings     []Finding
	// modules holds the unit's modules, every .tla file of the unit's
	// directory (D-072); constructs the first declaration of each name.
	modules    map[string]bool
	constructs map[string]bool
	// configurations caches each TLC configuration read; unreadable marks one
	// already reported, so that a file several checks name is reported once.
	configurations map[string]*Configuration
	unreadable     map[string]bool
	// moduleText holds the text of every module of the unit, by its path.
	moduleText map[string][]byte
	// quintSources holds the unit's Quint sources, every .qnt file of its
	// directory, and quintText their texts (D-078).
	quintSources map[string]bool
	quintText    map[string][]byte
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
	v.add(Finding{Rule: rule, File: v.manifestFile, Field: v.key(field), Message: fmt.Sprintf(format, args...)})
}

// key is a field name or path as a finding names it: in the spelling of the
// unit's manifest file, JSON names for daidalos.jsonc.
func (v *validator) key(name string) string {
	if v.manifestFile == ManifestFile {
		return jsonFieldPath(name)
	}
	return name
}

// jsonFieldPath spells every field name of a finding's path as the JSON name
// an author of daidalos.jsonc writes, leaving bracketed selectors, such as a
// check id, as they are.
func jsonFieldPath(field string) string {
	var b strings.Builder
	depth, upper := 0, false
	for _, c := range field {
		switch {
		case c == '[':
			depth++
		case c == ']':
			depth--
		case c == '_' && depth == 0:
			upper = true
			continue
		}
		if upper {
			c, upper = unicode.ToUpper(c), false
		}
		b.WriteRune(c)
	}
	return b.String()
}

// The package and the revision of daidalos.model.v0 this reader knows.
const (
	ManifestSchema   = "daidalos.model.v0"
	ManifestRevision = 1
)

func (v *validator) manifestFields() {
	m := v.manifest
	switch m.GetSchema() {
	case ManifestSchema:
	case "":
		v.report("R1", "schema", "required: the package the manifest is written in, %s", ManifestSchema)
	default:
		v.report("R1", "schema", "%q is not a package this reader knows; it reads %s", m.GetSchema(), ManifestSchema)
	}
	if m.GetRevision() == 0 {
		v.report("R1", "revision", "required: the revision of %s the manifest was written for, a positive whole number", ManifestSchema)
	}
	if m.GetStatus() == modelv0.ModelStatus_MODEL_STATUS_UNSPECIFIED {
		v.report("R29", "status", "required: MODEL_STATUS_ACTIVE or MODEL_STATUS_HELD")
	}
	if len(m.GetChecks()) == 0 {
		v.report("R1", "checks", "required: at least one check")
	}
}

// unitModules reads the unit's modules: every .tla file of the unit's
// directory outside the reserved and generated directories, which the
// manifest no longer lists (D-072), and every .qnt file, a Quint source
// (D-078).
func (v *validator) unitModules() error {
	err := fs.WalkDir(v.dir, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("listing the unit's directory at %s: %w", p, err)
		}
		if d.IsDir() {
			if p != "." && (skippedDirectory(d.Name()) || slices.Contains(reservedDirectories, p)) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || generatedFile(d.Name()) {
			return nil
		}
		ext := path.Ext(p)
		if ext != ".tla" && ext != ".qnt" {
			return nil
		}
		data, err := fs.ReadFile(v.dir, p)
		if err != nil {
			return fmt.Errorf("reading the module %s: %w", p, err)
		}
		if ext == ".qnt" {
			v.quintSources[p] = true
			v.quintText[p] = data
			return nil
		}
		v.modules[p] = true
		v.moduleText[p] = data
		return nil
	})
	if err != nil {
		return err
	}
	if len(v.modules) == 0 && len(v.quintSources) == 0 {
		v.add(Finding{Rule: "R1", File: ".", Message: "the unit holds no module: a model is at least one .tla or .qnt file beside its manifest"})
	}
	return nil
}

// moduleList is the unit's modules, sorted.
func (v *validator) moduleList() []string {
	return slices.Sorted(maps.Keys(v.modules))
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
	checks := v.manifest.GetChecks()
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

// pluscal applies R15 to the translation checks over the derived PlusCal
// flag: a module holds a PlusCal algorithm exactly when its text carries the
// translator's marker; every such module has a translation check, and every
// translation check names one.
func (v *validator) pluscal(labels []string) error {
	translated := map[string]bool{}
	for i, c := range v.manifest.GetChecks() {
		if c.GetTool() != modelv0.Tool_TOOL_PLUSCAL || !v.modules[c.GetModule()] {
			continue
		}
		translated[c.GetModule()] = true
		if !pluscalAlgorithm.Match(v.moduleText[c.GetModule()]) {
			v.report("R15", "check["+labels[i]+"].module", "a translation check names %s, which contains no PlusCal algorithm (no --algorithm or --fair algorithm)", c.GetModule())
		}
	}
	for _, p := range v.moduleList() {
		if pluscalAlgorithm.Match(v.moduleText[p]) && !translated[p] {
			v.add(Finding{Rule: "R15", File: p, Message: fmt.Sprintf("%s contains a PlusCal algorithm and no check of tool TOOL_PLUSCAL names it, so its translation is never compared", p)})
		}
	}
	return nil
}

func (v *validator) constructsEstablished() {
	namedBy := map[string][]string{}
	established := map[string]bool{}
	for _, c := range v.manifest.GetChecks() {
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
