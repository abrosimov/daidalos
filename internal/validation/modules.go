package validation

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

// moduleSource is a module the model itself provides: a listed module or a
// source dependency. module is nil when the file does not exist.
type moduleSource struct {
	path    string
	display string
	field   string
	name    string
	listed  bool
	module  *tlaModule
}

type closureKey struct {
	root string
	tool registryv0.Tool
}

// closure is what a module resolves to for one tool: the model's own modules
// it reaches, itself first, and whether every name on the way resolved to
// exactly one source.
type closure struct {
	modules []*moduleSource
	clean   bool
}

// The registry tool that resolves the modules of a check of each tool; the
// PlusCal translator resolves none.
var resolvingTool = map[modelv0.Tool]registryv0.Tool{
	modelv0.Tool_TOOL_SANY:     registryv0.Tool_TOOL_SANY,
	modelv0.Tool_TOOL_TLC:      registryv0.Tool_TOOL_TLC,
	modelv0.Tool_TOOL_APALACHE: registryv0.Tool_TOOL_APALACHE,
	modelv0.Tool_TOOL_TLAPS:    registryv0.Tool_TOOL_TLAPM,
}

type registryModule struct {
	library *registryv0.Library
	tools   []registryv0.Tool
}

type resolution struct {
	registry map[string]registryModule
	declared map[string]bool
	byName   map[string][]*moduleSource
	byListed map[string]*moduleSource
	reported map[string]bool
}

// modelModules applies R20 to R22 and INV-00021 (REQ-00036, D-034): the
// declared libraries are registry libraries, the source dependencies lie in
// the mount, no two of the model's modules share a name or take a registry
// module's name, and every name a module extends or instantiates resolves,
// for every tool that reads it, to exactly one source.
func (v *validator) modelModules() error {
	r := &resolution{
		registry: map[string]registryModule{},
		declared: map[string]bool{},
		byName:   map[string][]*moduleSource{},
		byListed: map[string]*moduleSource{},
		reported: map[string]bool{},
	}
	v.resolution = r
	v.closures = map[closureKey]*closure{}
	for _, lib := range v.in.Registry.GetLibrary() {
		for _, mod := range lib.GetModule() {
			r.registry[mod.GetName()] = registryModule{library: lib, tools: mod.GetTool()}
		}
	}
	v.libraryDeclarations()
	for _, mod := range v.manifest.GetModule() {
		p := mod.GetPath()
		if v.modules[p] != mod {
			continue
		}
		s := &moduleSource{path: path.Join(v.in.Dir, p), display: p, field: "module[" + p + "].path", listed: true}
		if data, ok := v.moduleText[p]; ok {
			s.module = scanModule(data)
		}
		v.addSource(s)
		r.byListed[p] = s
	}
	if err := v.sourceDependencies(); err != nil {
		return err
	}
	v.moduleNames()
	for _, s := range v.sources {
		if s.listed {
			v.resolve(s, registryv0.Tool_TOOL_SANY, "the parse of every listed module")
		}
	}
	for _, c := range v.manifest.GetCheck() {
		tool, resolves := resolvingTool[c.GetTool()]
		if root := r.byListed[c.GetModule()]; resolves && root != nil {
			v.resolve(root, tool, "check "+c.GetId())
		}
	}
	return nil
}

func (v *validator) addSource(s *moduleSource) {
	for _, known := range v.sources {
		if known.path == s.path {
			return
		}
	}
	s.name = strings.TrimSuffix(path.Base(s.path), ".tla")
	v.sources = append(v.sources, s)
	v.resolution.byName[s.name] = append(v.resolution.byName[s.name], s)
}

func (v *validator) libraryDeclarations() {
	var offered []string
	byName := map[string]*registryv0.Library{}
	for _, lib := range v.in.Registry.GetLibrary() {
		byName[lib.GetName()] = lib
		if !lib.GetImplicit() {
			offered = append(offered, lib.GetName())
		}
	}
	for i, name := range v.manifest.GetLibraries() {
		field := "libraries[#" + strconv.Itoa(i+1) + "]"
		lib, ok := byName[name]
		switch {
		case !ok:
			v.report("R20", field, "%q names no library of the registry; it has %s", name, listNames(offered))
		case lib.GetImplicit():
			v.report("R20", field, "%s are always available, so libraries never names them", name)
		default:
			v.resolution.declared[name] = true
		}
	}
}

// sourceDependencies applies R22: a dependency is a module path relative to
// the manifest that lies inside the mount; a missing one is reported under R3.
func (v *validator) sourceDependencies() error {
	for i, dep := range v.manifest.GetSourceDependencies() {
		field := "source_dependencies[" + dep + "]"
		switch {
		case dep == "":
			v.report("R22", "source_dependencies[#"+strconv.Itoa(i+1)+"]", "empty: a dependency is the path of another model's module, relative to the manifest, such as ../shared/Locks.tla")
			continue
		case path.IsAbs(dep) || strings.Contains(dep, `\`):
			v.report("R22", field, "%q is not a path relative to the manifest, such as ../shared/Locks.tla", dep)
			continue
		case path.Ext(dep) != ".tla":
			v.report("R22", field, "%s is not a module file; a dependency names a .tla file", dep)
			continue
		}
		p, inside := v.inMount(dep)
		if !inside {
			v.report("R22", field, "%s lies outside the mount; mount the directory that holds both models, such as their repository, and validate in the model directory", dep)
			continue
		}
		s := &moduleSource{path: p, display: v.display(p), field: field}
		data, err := fs.ReadFile(v.in.Mount, p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			v.report("R3", field, "names the module %s, which does not exist", dep)
		case err != nil:
			return fmt.Errorf("reading the source dependency %s: %w", dep, err)
		default:
			s.module = scanModule(data)
		}
		v.addSource(s)
	}
	return nil
}

func (v *validator) moduleNames() {
	r := v.resolution
	for _, s := range v.sources {
		if same := r.byName[s.name]; same[0] != s {
			v.report("INV-00021", s.field, "%s and %s both carry the module name %s; a module name resolves to exactly one source, so the tools cannot tell which one a reference means",
				same[0].display, s.display, s.name)
		}
		if rm, ok := r.registry[s.name]; ok {
			v.report("R21", s.field, "%s carries the name of the module %s of the registry library %s; no model module takes a registry module's name, so that no tool resolves the name to the other one",
				s.display, s.name, rm.library.GetName())
		}
	}
}

// libraryServes is whether the registry gives tool a module of the name from
// a library every model may use or this one declares.
func (r *resolution) libraryServes(name string, tool registryv0.Tool) bool {
	rm, ok := r.registry[name]
	return ok && (rm.library.GetImplicit() || r.declared[rm.library.GetName()]) && slices.Contains(rm.tools, tool)
}

func (v *validator) resolve(root *moduleSource, tool registryv0.Tool, user string) {
	key := closureKey{root.path, tool}
	if _, done := v.closures[key]; done {
		return
	}
	r := v.resolution
	c := &closure{clean: true}
	v.closures[key] = c
	seen := map[string]bool{root.path: true}
	queue := []*moduleSource{root}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		c.modules = append(c.modules, s)
		if s.module == nil {
			c.clean = false
			continue
		}
		for _, ref := range s.module.references {
			if s.module.inner[ref.name] {
				continue
			}
			own := r.byName[ref.name]
			library := r.libraryServes(ref.name, tool)
			switch {
			case len(own) == 1 && !library:
				if !seen[own[0].path] {
					seen[own[0].path] = true
					queue = append(queue, own[0])
				}
			case len(own) == 0 && library:
			case len(own) == 0:
				c.clean = false
				v.unresolved(s, ref, tool, user)
			default:
				// Two candidates: reported as a shared module name or a
				// registry name taken.
				c.clean = false
			}
		}
	}
}

func (v *validator) unresolved(s *moduleSource, ref moduleReference, tool registryv0.Tool, user string) {
	r := v.resolution
	rm, inRegistry := r.registry[ref.name]
	toolBound := inRegistry && !slices.Contains(rm.tools, tool)
	key := s.path + "\x00" + ref.name
	if toolBound {
		key += "\x00" + tool.String()
	}
	if r.reported[key] {
		return
	}
	r.reported[key] = true
	var message string
	switch {
	case toolBound:
		message = fmt.Sprintf("%s %s does not resolve for %s, the tool of %s: the registry says %s does not resolve the module %s of the library %s (D-034)",
			ref.keyword, ref.name, toolName(tool), user, toolName(tool), ref.name, rm.library.GetName())
	case inRegistry:
		message = fmt.Sprintf("%s %s resolves to no declared source: %s is a module of the registry library %s, which libraries does not declare",
			ref.keyword, ref.name, ref.name, rm.library.GetName())
	default:
		message = fmt.Sprintf("%s %s resolves to no source: no listed module, source dependency, standard module or declared library is named %s",
			ref.keyword, ref.name, ref.name)
	}
	v.add(Finding{Rule: "R20", File: s.display, Line: ref.line, Message: message})
}

func toolName(tool registryv0.Tool) string {
	return strings.TrimPrefix(tool.String(), "TOOL_")
}

// namedAssumptions applies R7 to ASSUMPTION_VIOLATED: the property is a named
// ASSUME of the check's module or of a module it uses (INV-00004).
func (v *validator) namedAssumptions(labels []string) {
	for i, c := range v.manifest.GetCheck() {
		viol := c.GetExpect().GetViolation()
		if c.GetTool() != modelv0.Tool_TOOL_TLC || viol.GetClass() != modelv0.ViolationClass_VIOLATION_CLASS_ASSUMPTION_VIOLATED || viol.GetViolates() == "" {
			continue
		}
		root := v.resolution.byListed[c.GetModule()]
		if root == nil {
			continue
		}
		cl := v.closures[closureKey{root.path, registryv0.Tool_TOOL_TLC}]
		if !cl.clean {
			continue
		}
		var declared []string
		for _, s := range cl.modules {
			declared = append(declared, s.module.assumptions...)
		}
		if !slices.Contains(declared, viol.GetViolates()) {
			v.report("R7", "check["+labels[i]+"].expect.violation.violates", "names %s, which no named ASSUME of %s or of the modules it uses declares, so the run cannot violate it; they declare %s",
				viol.GetViolates(), c.GetModule(), listNames(declared))
		}
	}
}

// parse applies R4: every listed module parses with the pinned SANY. A module
// whose names do not all resolve, or that uses a listed module that does not
// parse, is not parsed, since its finding is already reported.
func (v *validator) parse() error {
	var searchPath []string
	for _, s := range v.sources {
		if dir := path.Dir(s.path); !slices.Contains(searchPath, dir) {
			searchPath = append(searchPath, dir)
		}
	}
	const (
		parsing = 1
		parsed  = 2
	)
	state := map[string]int{}
	parses := map[string]bool{}
	var parseListed func(s *moduleSource) (bool, error)
	parseListed = func(s *moduleSource) (bool, error) {
		switch state[s.path] {
		case parsed:
			return parses[s.path], nil
		case parsing:
			return true, nil
		}
		state[s.path] = parsing
		cl := v.closures[closureKey{s.path, registryv0.Tool_TOOL_SANY}]
		ok := cl.clean
		for _, used := range cl.modules[1:] {
			if !used.listed {
				continue
			}
			usedOK, err := parseListed(used)
			if err != nil {
				return false, err
			}
			ok = ok && usedOK
		}
		if ok {
			report, err := v.in.Parser.ParseModule(s.path, searchPath)
			if err != nil {
				return false, fmt.Errorf("parsing %s with SANY: %w", s.display, err)
			}
			if report != "" {
				ok = false
				v.add(Finding{Rule: "R4", File: s.display, Message: "does not parse with the pinned SANY: " + sanyMessage(report)})
			}
		}
		state[s.path] = parsed
		parses[s.path] = ok
		return ok, nil
	}
	for _, s := range v.sources {
		if s.listed {
			if _, err := parseListed(s); err != nil {
				return err
			}
		}
	}
	return nil
}
