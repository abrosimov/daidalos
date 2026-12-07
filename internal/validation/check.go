package validation

import (
	"path"
	"regexp"
	"slices"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

var heapSize = regexp.MustCompile(`^[1-9][0-9]*[kKmMgGtT]?$`)

type checkScope struct {
	v     *validator
	c     *modelv0.Check
	label string
}

func (s checkScope) field(name string) string {
	return "check[" + s.label + "]." + name
}

func (s checkScope) report(rule, field, format string, args ...any) {
	s.v.report(rule, s.field(field), format, args...)
}

func (v *validator) check(c *modelv0.Check, label string) error {
	s := checkScope{v: v, c: c, label: label}
	s.requiredFields()
	s.expectedOutcome()

	tm := toolMode{c.GetTool(), c.GetMode()}
	if !declaredEnum(modelv0.Tool_name, int32(tm.tool)) || !declaredEnum(modelv0.Mode_name, int32(tm.mode)) ||
		tm.tool == modelv0.Tool_TOOL_UNSPECIFIED || tm.mode == modelv0.Mode_MODE_UNSPECIFIED {
		return nil
	}
	rules, offered := modes[tm]
	if !offered {
		s.report("INV-00026", "mode", "%s offers no %s; it offers %s", tm.tool, tm.mode, listNames(modesOf(tm.tool)))
		return nil
	}
	if tm.mode == modelv0.Mode_MODE_COVERAGE {
		s.report("INV-00026", "mode", "a TLC COVERAGE check admits no expected outcome until OQ-005 (whether a judged coverage check only reports or requires every action reached) is answered, so every such check is refused (D-048)")
		return nil
	}
	s.admissibleOutcome(rules)
	s.optionFields(rules)
	s.simulateOptions()
	s.resourceLimits()
	s.apalacheOptions()
	s.quintOptions()
	s.projection(rules)

	var cfg *Configuration
	if tm.tool == modelv0.Tool_TOOL_TLC && c.GetConfig() != "" {
		if problem := pathProblem(c.GetConfig()); problem != "" {
			s.report("R3", "config", "%s", problem)
		} else {
			var err error
			if cfg, err = v.configuration(c.GetConfig(), s.field("config")); err != nil {
				return err
			}
		}
	}
	s.violatedProperty(cfg)
	s.deadlock(cfg)
	return nil
}

func declaredEnum(names map[int32]string, n int32) bool {
	_, ok := names[n]
	return ok
}

func modesOf(tool modelv0.Tool) []string {
	var out []string
	for m := range modelv0.Mode_name {
		if _, ok := modes[toolMode{tool, modelv0.Mode(m)}]; ok {
			out = append(out, modelv0.Mode(m).String())
		}
	}
	slices.Sort(out)
	return out
}

func (s checkScope) requiredFields() {
	c := s.c
	if c.GetTool() == modelv0.Tool_TOOL_UNSPECIFIED {
		s.report("R1", "tool", "required: the tool the check runs")
	}
	if c.GetMode() == modelv0.Mode_MODE_UNSPECIFIED {
		s.report("R1", "mode", "required: what the tool is asked to do")
	}
	quint := c.GetTool() == modelv0.Tool_TOOL_QUINT
	switch {
	case c.GetModule() == "":
		s.report("R1", "module", "required: the module the tool is pointed at")
	case quint && !s.v.quintSources[c.GetModule()] && pathProblem(c.GetModule()) == "":
		s.report("INV-00026", "module", "names %s, which is not a Quint source of the unit (a .qnt file beside the manifest)", c.GetModule())
	case !quint && !s.v.modules[c.GetModule()] && pathProblem(c.GetModule()) == "":
		s.report("INV-00026", "module", "names %s, which is not a module of the unit (a .tla file beside the manifest)", c.GetModule())
	case pathProblem(c.GetModule()) != "":
		s.report("R3", "module", "%s", pathProblem(c.GetModule()))
	}
	if strings.TrimSpace(c.GetClaim()) == "" {
		s.report("R1", "claim", "required: what the check shows, in one sentence")
	}
	for _, name := range c.GetConstructs() {
		if !s.v.constructs[name] {
			s.report("INV-00026", "constructs", "names the construct %s, which the manifest does not declare", name)
		}
	}
}

// expectedOutcome applies R6 (one outcome, no default) and R8 (a violation
// has a kind).
func (s checkScope) expectedOutcome() {
	e := s.c.GetExpect()
	switch {
	case e == nil || e.GetOutcome() == nil:
		s.report("R6", "expect", "required: the one outcome the check must report, a holding outcome or a violation; there is no default")
		return
	case e.GetViolation() == nil && e.GetHolding() == modelv0.HoldingClass_HOLDING_CLASS_UNSPECIFIED:
		s.report("R6", "expect.holding", "HOLDING_CLASS_UNSPECIFIED is no outcome; name the holding class the check must report")
		return
	}
	viol := e.GetViolation()
	if viol == nil {
		return
	}
	if viol.GetClass() == modelv0.ViolationClass_VIOLATION_CLASS_UNSPECIFIED {
		s.report("R6", "expect.violation.class", "required: the class of the violation the check must report")
	}
	switch viol.GetKind() {
	case modelv0.Kind_KIND_UNSPECIFIED:
		s.report("R8", "expect.violation.kind", "required: why the violation is expected, KIND_CONTRAST, KIND_FINDING, KIND_WITNESS or KIND_PROBE")
	case modelv0.Kind_KIND_FINDING:
		if len(s.c.GetNotes()) == 0 {
			s.report("R8", "notes", "a check of kind KIND_FINDING names in notes the open question, problem card or discovery note that records its gap")
		}
	}
}

func (s checkScope) admissibleOutcome(rules modeRules) {
	e := s.c.GetExpect()
	tm := toolModeName(s.c)
	if h := e.GetHolding(); h != modelv0.HoldingClass_HOLDING_CLASS_UNSPECIFIED && !slices.Contains(rules.holding, h) {
		s.report("INV-00026", "expect.holding", "%s cannot report %s; it reports %s", tm, h, listNames(outcomeNames(rules)))
	}
	if c := e.GetViolation().GetClass(); c != modelv0.ViolationClass_VIOLATION_CLASS_UNSPECIFIED && !slices.Contains(rules.violation, c) {
		s.report("INV-00026", "expect.violation.class", "%s cannot report %s; it reports %s", tm, c, listNames(outcomeNames(rules)))
	}
}

func outcomeNames(rules modeRules) []string {
	var out []string
	for _, h := range rules.holding {
		out = append(out, h.String())
	}
	for _, v := range rules.violation {
		out = append(out, v.String())
	}
	return out
}

func toolModeName(c *modelv0.Check) string {
	return strings.TrimPrefix(c.GetTool().String(), "TOOL_") + " " + strings.TrimPrefix(c.GetMode().String(), "MODE_")
}

func (s checkScope) optionFields(rules modeRules) {
	for _, o := range everyOption {
		if optionPresent(s.c, o) && !slices.Contains(rules.allowed, o) {
			rule := "INV-00026"
			if o == optionDeadlockReason {
				rule = "R10"
			}
			s.report(rule, string(o), "a check of %s carries no %s", toolModeName(s.c), o)
		}
	}
	for _, o := range rules.required {
		if !optionPresent(s.c, o) {
			s.report("INV-00026", string(o), "required for a check of %s", toolModeName(s.c))
		}
	}
}

func (s checkScope) simulateOptions() {
	sim := s.c.GetSimulate()
	if sim == nil || s.c.GetTool() != modelv0.Tool_TOOL_TLC || s.c.GetMode() != modelv0.Mode_MODE_SIMULATE {
		return
	}
	switch {
	case sim.Traces == nil:
		s.report("INV-00026", "simulate.traces", "required: without a number of behaviours the simulation ends only at its timeout, and the check is always inconclusive (D-056)")
	case sim.GetTraces() == 0:
		s.report("INV-00026", "simulate.traces", "at least 1")
	}
	if sim.Seed == nil {
		s.report("INV-00026", "simulate.seed", "required: the seed, with no default, so that the simulation is reproducible and no two models share one unknowingly (D-038)")
	}
	if sim.Depth != nil && sim.GetDepth() == 0 {
		s.report("INV-00026", "simulate.depth", "at least 1")
	}
}

func (s checkScope) resourceLimits() {
	c := s.c
	if c.Workers != nil && c.GetTool() == modelv0.Tool_TOOL_TLC {
		single := c.GetExpect().GetViolation() != nil || c.GetMode() == modelv0.Mode_MODE_SIMULATE
		switch {
		case c.GetWorkers() == 0:
			s.report("INV-00026", "workers", "at least 1")
		case single && c.GetWorkers() != 1:
			s.report("INV-00026", "workers", "a check that expects a violation or is a TLC simulation runs with exactly 1 worker, so that its trace and state counts are reproducible (D-038); it has %d", c.GetWorkers())
		}
	}
	if c.GetHeap() != "" && !heapSize.MatchString(c.GetHeap()) {
		s.report("INV-00026", "heap", "%q is not a JVM heap size in the form of -Xmx without the flag, such as 4g or 512m", c.GetHeap())
	}
	if c.Timeout != nil && c.GetTimeout() == 0 {
		s.report("INV-00026", "timeout", "at least 1 second")
	}
}

func (s checkScope) apalacheOptions() {
	a := s.c.GetApalache()
	fields, ok := apalacheFields[s.c.GetMode()]
	if a == nil || !ok || s.c.GetTool() != modelv0.Tool_TOOL_APALACHE {
		return
	}
	for _, f := range everyApalacheField {
		if f == apalacheTemporal && apalachePresent(a, f) {
			s.report("INV-00026", "apalache.temporal", "Apalache checks no temporal property (D-078); check it with TLC, in a TLC check whose configuration lists it under PROPERTY")
			continue
		}
		if apalachePresent(a, f) && !slices.Contains(fields.allowed, f) {
			s.report("INV-00026", "apalache."+string(f), "a check of %s carries no apalache.%s", toolModeName(s.c), f)
		}
	}
	for _, f := range fields.required {
		if !apalachePresent(a, f) {
			s.report("INV-00026", "apalache."+string(f), "required for a check of %s", toolModeName(s.c))
		}
	}
	if a.MaxRun != nil && a.GetMaxRun() == 0 && slices.Contains(fields.allowed, apalacheMaxRun) {
		s.report("INV-00026", "apalache.max_run", "at least 1")
	}
}

func (s checkScope) quintOptions() {
	q := s.c.GetQuint()
	fields, ok := quintFields[s.c.GetMode()]
	if q == nil || !ok || s.c.GetTool() != modelv0.Tool_TOOL_QUINT {
		return
	}
	for _, f := range everyQuintField {
		if !quintPresent(q, f) || slices.Contains(fields.allowed, f) {
			continue
		}
		if f == quintTemporal {
			s.report("INV-00026", "quint.temporal", "a temporal property is never checked with Apalache (D-078); a QUINT TRANSLATION_CURRENT check keeps it in the generated module, and a TLC check of that module checks it")
			continue
		}
		s.report("INV-00026", "quint."+string(f), "a check of %s carries no quint.%s", toolModeName(s.c), f)
	}
	for _, f := range fields.required {
		if quintPresent(q, f) {
			continue
		}
		why := ""
		switch f {
		case quintSeed:
			why = ": the seed, with no default, so that the run is reproducible (D-038)"
		case quintMaxSamples:
			why = ": with a seed, Quint makes one run unless told how many"
		case quintInvariant:
			why = ": the invariants the run checks, which Quint names when one is violated"
		case quintGenerated:
			why = ": the committed module quint compile must reproduce"
		}
		s.report("INV-00026", "quint."+string(f), "required for a check of %s%s", toolModeName(s.c), why)
	}
	if q.MaxSteps != nil && q.GetMaxSteps() == 0 {
		s.report("INV-00026", "quint.max_steps", "at least 1")
	}
	if q.MaxSamples != nil && q.GetMaxSamples() == 0 {
		s.report("INV-00026", "quint.max_samples", "at least 1")
	}
	if m := q.GetMatch(); m != "" {
		if _, err := regexp.Compile(m); err != nil {
			s.report("INV-00026", "quint.match", "%q is not a regular expression: %v", m, err)
		}
	}
	if g := q.GetGenerated(); g != "" && slices.Contains(fields.allowed, quintGenerated) {
		main := q.GetMain()
		if main == "" {
			main = strings.TrimSuffix(path.Base(s.c.GetModule()), ".qnt")
		}
		switch {
		case pathProblem(g) != "":
			s.report("R3", "quint.generated", "%s", pathProblem(g))
		case !s.v.modules[g]:
			s.report("INV-00026", "quint.generated", "names %s, which is not a module of the unit (a .tla file beside the manifest); quint compile --target tlaplus writes it", g)
		case path.Base(g) != main+".tla":
			s.report("INV-00026", "quint.generated", "names %s; quint compile names the module it generates after the main module, %s, so the file is %s.tla", g, main, main)
		}
	}
}

func (s checkScope) projection(rules modeRules) {
	p := s.c.GetProject()
	if p == nil || !slices.Contains(rules.allowed, optionProject) {
		return
	}
	viol := s.c.GetExpect().GetViolation()
	switch {
	case viol.GetKind() != modelv0.Kind_KIND_WITNESS:
		s.report("INV-00026", "project", "only a check expecting a violation of kind KIND_WITNESS carries project (D-047)")
	case viol.GetClass() == modelv0.ViolationClass_VIOLATION_CLASS_ASSUMPTION_VIOLATED:
		s.report("INV-00026", "project", "an ASSUMPTION_VIOLATED witness has no trace of states to project; TLC reports it before any state exists")
	}
	if p.GetEventVar() == "" {
		s.report("INV-00026", "project.event_var", "required: the variable whose value is each step's event")
	}
	if p.GetObservationVar() == "" {
		s.report("INV-00026", "project.observation_var", "required: the variable whose value is each step's observation")
	}
	if p.GetEventVar() != "" && p.GetEventVar() == p.GetObservationVar() {
		s.report("INV-00026", "project.observation_var", "differs from event_var; both are %s", p.GetEventVar())
	}
	for _, h := range p.GetHide() {
		if h != "" && (h == p.GetEventVar() || h == p.GetObservationVar()) {
			s.report("INV-00026", "project.hide", "hides %s, which the vector reads as its event or observation", h)
		}
	}
}

// named is the glossary's Named(c): every violation except a deadlock and a
// TLC assertion names the property that must be violated.
func named(c *modelv0.Check) bool {
	class := c.GetExpect().GetViolation().GetClass()
	if class == modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK {
		return false
	}
	return c.GetTool() != modelv0.Tool_TOOL_TLC || class != modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED
}

// violatedProperty applies R7: the property is named exactly when the class
// requires one (INV-00026), it is among those the run checks (INV-00004),
// and the tool's report can identify it (INV-00005).
func (s checkScope) violatedProperty(cfg *Configuration) {
	viol := s.c.GetExpect().GetViolation()
	class := viol.GetClass()
	if viol == nil || class == modelv0.ViolationClass_VIOLATION_CLASS_UNSPECIFIED {
		return
	}
	violates := viol.GetViolates()
	if !named(s.c) {
		if violates != "" {
			s.report("R7", "expect.violation.violates", "a %s violation names no property; the record keeps what %s prints instead", shortClass(class), strings.TrimPrefix(s.c.GetTool().String(), "TOOL_"))
		}
		return
	}
	if violates == "" {
		s.report("R7", "expect.violation.violates", "the check expects %s and names no property; violates names the one property that must be violated, %s", shortClass(class), s.whereNamed(class))
		return
	}
	switch s.c.GetTool() {
	case modelv0.Tool_TOOL_TLC:
		s.tlcViolatedProperty(cfg, class, violates)
	case modelv0.Tool_TOOL_APALACHE:
		s.apalacheViolatedProperty(class, violates)
	case modelv0.Tool_TOOL_QUINT:
		s.quintViolatedProperty(class, violates)
	}
}

// quintViolatedProperty applies R7 to Quint, which names the invariant it
// found violated and the tests that failed.
func (s checkScope) quintViolatedProperty(class modelv0.ViolationClass, violates string) {
	q := s.c.GetQuint()
	switch class {
	case modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		if !slices.Contains(q.GetInvariant(), violates) {
			s.report("R7", "expect.violation.violates", "names %s, which quint.invariant does not list, so the run cannot violate it; it lists %s", violates, listNames(q.GetInvariant()))
		}
	case modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED:
		text, ok := s.v.quintText[s.c.GetModule()]
		if ok && !regexp.MustCompile(`\brun\s+`+regexp.QuoteMeta(violates)+`\b`).Match(text) {
			s.report("R7", "expect.violation.violates", "names %s, which %s does not define as a test (run %s = ...)", violates, s.c.GetModule(), violates)
		}
		if m, err := regexp.Compile(q.GetMatch()); err == nil && q.GetMatch() != "" && !m.MatchString(violates) {
			s.report("R7", "quint.match", "%q does not select the test %s, so it never runs", q.GetMatch(), violates)
		}
	}
}

func (s checkScope) whereNamed(class modelv0.ViolationClass) string {
	switch {
	case s.c.GetTool() == modelv0.Tool_TOOL_TLC && class == modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		return "an INVARIANT of " + s.c.GetConfig()
	case s.c.GetTool() == modelv0.Tool_TOOL_TLC && class == modelv0.ViolationClass_VIOLATION_CLASS_PROPERTY_VIOLATED:
		return "a PROPERTY of " + s.c.GetConfig()
	case class == modelv0.ViolationClass_VIOLATION_CLASS_ASSUMPTION_VIOLATED:
		return "a named ASSUME of " + s.c.GetModule()
	case s.c.GetTool() == modelv0.Tool_TOOL_QUINT && class == modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		return "an entry of quint.invariant"
	case s.c.GetTool() == modelv0.Tool_TOOL_QUINT:
		return "the test that must fail"
	case s.c.GetMode() == modelv0.Mode_MODE_TEST:
		return "the test's apalache.assertion"
	case class == modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		return "the one entry of apalache.inv"
	}
	return "the one entry of apalache.temporal"
}

func (s checkScope) tlcViolatedProperty(cfg *Configuration, class modelv0.ViolationClass, violates string) {
	if cfg == nil {
		return
	}
	var keyword string
	var declared []string
	switch class {
	case modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		keyword, declared = "INVARIANT", cfg.Invariants
	case modelv0.ViolationClass_VIOLATION_CLASS_PROPERTY_VIOLATED:
		keyword, declared = "PROPERTY", cfg.Properties
	default:
		return
	}
	if !slices.Contains(declared, violates) {
		s.report("R7", "expect.violation.violates", "names %s, which %s does not list under %s, so the run cannot violate it; it lists %s",
			violates, s.c.GetConfig(), keyword, listNames(declared))
	}
}

func (s checkScope) apalacheViolatedProperty(class modelv0.ViolationClass, violates string) {
	a := s.c.GetApalache()
	if s.c.GetMode() == modelv0.Mode_MODE_TEST {
		if violates != a.GetAssertion() {
			s.report("R7", "expect.violation.violates", "names %s; the property an Apalache test violates is its assertion, %s", violates, orNone(a.GetAssertion()))
		}
		return
	}
	inInv := slices.Contains(a.GetInv(), violates)
	inTemporal := slices.Contains(a.GetTemporal(), violates)
	switch class {
	case modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED:
		if !inInv {
			s.report("R7", "expect.violation.violates", "names %s, which apalache.inv does not list, so the run cannot violate it; it lists %s", violates, listNames(a.GetInv()))
			return
		}
		s.identifiable("inv", a.GetInv(), violates)
	case modelv0.ViolationClass_VIOLATION_CLASS_PROPERTY_VIOLATED:
		switch {
		case inTemporal:
			s.identifiable("temporal", a.GetTemporal(), violates)
		case inInv:
			s.identifiable("inv", a.GetInv(), violates)
			if len(a.GetTemporal()) > 0 {
				s.identifiable("temporal", a.GetTemporal(), violates)
			}
		default:
			s.report("R7", "expect.violation.violates", "names %s, which neither apalache.temporal nor apalache.inv lists, so the run cannot violate it", violates)
		}
	}
}

// identifiable applies INV-00005: Apalache's report does not say which of
// several properties of one class failed.
func (s checkScope) identifiable(list string, listed []string, violates string) {
	if len(listed) == 1 && listed[0] == violates {
		return
	}
	noun := "invariants"
	if list == "temporal" {
		noun = "temporal properties"
	}
	s.report("R7", "apalache."+list, "the check expects %s violated and lists the %s %s; Apalache's report does not say which of them failed, so a check expecting a named violation lists only %s",
		violates, noun, listNames(listed), violates)
}

// deadlock applies R10 (INV-00025): deadlock checking is off exactly when the
// check states why, and a check expecting a deadlock has it on.
func (s checkScope) deadlock(cfg *Configuration) {
	c := s.c
	var off bool
	var source string
	switch {
	case c.GetTool() == modelv0.Tool_TOOL_TLC:
		if cfg == nil {
			return
		}
		off = cfg.CheckDeadlock != nil && !*cfg.CheckDeadlock
		source = c.GetConfig() + " sets CHECK_DEADLOCK FALSE"
	case c.GetTool() == modelv0.Tool_TOOL_APALACHE && (c.GetMode() == modelv0.Mode_MODE_CHECK || c.GetMode() == modelv0.Mode_MODE_SIMULATE):
		off = c.GetApalache().Deadlock != nil && !c.GetApalache().GetDeadlock()
		source = "apalache.deadlock is false"
	default:
		return
	}
	reason := strings.TrimSpace(c.GetDeadlockReason()) != ""
	if c.GetExpect().GetViolation().GetClass() == modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK {
		if off {
			s.report("R10", "expect.violation.class", "the check expects a deadlock, and %s, so none can be found", source)
		}
		if reason {
			s.report("R10", "deadlock_reason", "a check expecting a deadlock has deadlock checking on, so it states no reason for it being off")
		}
		return
	}
	switch {
	case off && !reason:
		s.report("R10", "deadlock_reason", "required: %s, and the check states no reason why deadlock checking is off", source)
	case !off && c.GetDeadlockReason() != "":
		s.report("R10", "deadlock_reason", "states a reason, but deadlock checking is on: %s", deadlockOnSource(c))
	}
}

func deadlockOnSource(c *modelv0.Check) string {
	if c.GetTool() == modelv0.Tool_TOOL_TLC {
		return c.GetConfig() + " does not set CHECK_DEADLOCK FALSE, and the configuration is the only place TLC's setting lives (D-033)"
	}
	return "apalache.deadlock is not false"
}

func shortClass(class modelv0.ViolationClass) string {
	return strings.TrimPrefix(class.String(), "VIOLATION_CLASS_")
}

func orNone(s string) string {
	if s == "" {
		return "which is not given"
	}
	return s
}
