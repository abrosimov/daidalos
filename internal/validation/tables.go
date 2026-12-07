package validation

import (
	"slices"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// The tables of the header of proto/daidalos/model/v0/manifest.proto (D-038,
// D-056): which modes each tool offers, which outcomes each admits, and which
// option fields a check of each may carry or must carry.

type toolMode struct {
	tool modelv0.Tool
	mode modelv0.Mode
}

type option string

const (
	optionConfig         option = "config"
	optionSimulate       option = "simulate"
	optionDumpDot        option = "dump_dot"
	optionApalache       option = "apalache"
	optionQuint          option = "quint"
	optionDeadlockReason option = "deadlock_reason"
	optionProject        option = "project"
	optionWorkers        option = "workers"
	optionHeap           option = "heap"
	optionTimeout        option = "timeout"
)

var everyOption = []option{optionConfig, optionSimulate, optionDumpDot, optionApalache, optionQuint,
	optionDeadlockReason, optionProject, optionWorkers, optionHeap, optionTimeout}

type modeRules struct {
	holding   []modelv0.HoldingClass
	violation []modelv0.ViolationClass
	allowed   []option
	required  []option
}

var (
	tlcViolations = []modelv0.ViolationClass{
		modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED,
		modelv0.ViolationClass_VIOLATION_CLASS_PROPERTY_VIOLATED,
		modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK,
		modelv0.ViolationClass_VIOLATION_CLASS_ASSUMPTION_VIOLATED,
		modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED,
	}
	apalacheCheckViolations = []modelv0.ViolationClass{
		modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED,
		modelv0.ViolationClass_VIOLATION_CLASS_PROPERTY_VIOLATED,
		modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK,
	}
	holds = []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_HOLDS}
)

var modes = map[toolMode]modeRules{
	{modelv0.Tool_TOOL_SANY, modelv0.Mode_MODE_PARSE}: {
		holding: []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_PARSES},
		allowed: []option{optionHeap, optionTimeout},
	},
	{modelv0.Tool_TOOL_PLUSCAL, modelv0.Mode_MODE_TRANSLATION_CURRENT}: {
		holding: []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_CURRENT},
		allowed: []option{optionHeap, optionTimeout},
	},
	{modelv0.Tool_TOOL_TLC, modelv0.Mode_MODE_EXHAUSTIVE}: {
		holding:   holds,
		violation: tlcViolations,
		allowed:   []option{optionConfig, optionDumpDot, optionDeadlockReason, optionProject, optionWorkers, optionHeap, optionTimeout},
		required:  []option{optionConfig},
	},
	{modelv0.Tool_TOOL_TLC, modelv0.Mode_MODE_SIMULATE}: {
		holding:   holds,
		violation: tlcViolations,
		allowed:   []option{optionConfig, optionSimulate, optionDeadlockReason, optionProject, optionWorkers, optionHeap, optionTimeout},
		required:  []option{optionConfig, optionSimulate},
	},
	// TLC COVERAGE admits no outcome until OQ-005 is answered (D-048).
	{modelv0.Tool_TOOL_TLC, modelv0.Mode_MODE_COVERAGE}: {},
	{modelv0.Tool_TOOL_APALACHE, modelv0.Mode_MODE_TYPECHECK}: {
		holding: []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_TYPECHECKS},
		allowed: []option{optionHeap, optionTimeout},
	},
	{modelv0.Tool_TOOL_APALACHE, modelv0.Mode_MODE_CHECK}: {
		holding:   holds,
		violation: apalacheCheckViolations,
		allowed:   []option{optionApalache, optionDeadlockReason, optionProject, optionHeap, optionTimeout},
	},
	{modelv0.Tool_TOOL_APALACHE, modelv0.Mode_MODE_SIMULATE}: {
		holding:   holds,
		violation: apalacheCheckViolations,
		allowed:   []option{optionApalache, optionDeadlockReason, optionProject, optionHeap, optionTimeout},
	},
	{modelv0.Tool_TOOL_APALACHE, modelv0.Mode_MODE_TEST}: {
		holding:   holds,
		violation: []modelv0.ViolationClass{modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED},
		allowed:   []option{optionApalache, optionHeap, optionTimeout},
		required:  []option{optionApalache},
	},
	{modelv0.Tool_TOOL_TLAPS, modelv0.Mode_MODE_PROVE}: {
		holding: []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_PROVED},
		allowed: []option{optionTimeout},
	},
	// Quint (D-078). Its simulator does not look for a deadlock, and its
	// verify has no switch to stop looking for one.
	{modelv0.Tool_TOOL_QUINT, modelv0.Mode_MODE_TYPECHECK}: {
		holding: []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_TYPECHECKS},
		allowed: []option{optionTimeout},
	},
	{modelv0.Tool_TOOL_QUINT, modelv0.Mode_MODE_TEST}: {
		holding:   holds,
		violation: []modelv0.ViolationClass{modelv0.ViolationClass_VIOLATION_CLASS_ASSERTION_VIOLATED},
		allowed:   []option{optionQuint, optionTimeout},
		required:  []option{optionQuint},
	},
	{modelv0.Tool_TOOL_QUINT, modelv0.Mode_MODE_SIMULATE}: {
		holding:   holds,
		violation: []modelv0.ViolationClass{modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED},
		allowed:   []option{optionQuint, optionTimeout},
		required:  []option{optionQuint},
	},
	{modelv0.Tool_TOOL_QUINT, modelv0.Mode_MODE_CHECK}: {
		holding: holds,
		violation: []modelv0.ViolationClass{
			modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED,
			modelv0.ViolationClass_VIOLATION_CLASS_DEADLOCK,
		},
		allowed:  []option{optionQuint, optionHeap, optionTimeout},
		required: []option{optionQuint},
	},
	{modelv0.Tool_TOOL_QUINT, modelv0.Mode_MODE_TRANSLATION_CURRENT}: {
		holding:  []modelv0.HoldingClass{modelv0.HoldingClass_HOLDING_CLASS_CURRENT},
		allowed:  []option{optionQuint, optionHeap, optionTimeout},
		required: []option{optionQuint},
	},
}

type quintField string

const (
	quintMain       quintField = "main"
	quintInit       quintField = "init"
	quintStep       quintField = "step"
	quintInvariant  quintField = "invariant"
	quintTemporal   quintField = "temporal"
	quintMaxSteps   quintField = "max_steps"
	quintMaxSamples quintField = "max_samples"
	quintSeed       quintField = "seed"
	quintMatch      quintField = "match"
	quintGenerated  quintField = "generated"
)

var everyQuintField = []quintField{quintMain, quintInit, quintStep, quintInvariant, quintTemporal,
	quintMaxSteps, quintMaxSamples, quintSeed, quintMatch, quintGenerated}

var quintFields = map[modelv0.Mode]struct {
	allowed  []quintField
	required []quintField
}{
	modelv0.Mode_MODE_TEST: {
		allowed:  []quintField{quintMain, quintMatch, quintMaxSamples, quintSeed},
		required: []quintField{quintMaxSamples, quintSeed},
	},
	modelv0.Mode_MODE_SIMULATE: {
		allowed:  []quintField{quintMain, quintInit, quintStep, quintInvariant, quintMaxSteps, quintMaxSamples, quintSeed},
		required: []quintField{quintInvariant, quintMaxSamples, quintSeed},
	},
	modelv0.Mode_MODE_CHECK: {
		allowed:  []quintField{quintMain, quintInit, quintStep, quintInvariant, quintMaxSteps},
		required: []quintField{quintInvariant},
	},
	modelv0.Mode_MODE_TRANSLATION_CURRENT: {
		allowed:  []quintField{quintMain, quintInit, quintStep, quintInvariant, quintTemporal, quintGenerated},
		required: []quintField{quintGenerated},
	},
}

func quintPresent(q *modelv0.QuintOptions, f quintField) bool {
	switch f {
	case quintMain:
		return q.GetMain() != ""
	case quintInit:
		return q.GetInit() != ""
	case quintStep:
		return q.GetStep() != ""
	case quintInvariant:
		return len(q.GetInvariant()) > 0
	case quintTemporal:
		return len(q.GetTemporal()) > 0
	case quintMaxSteps:
		return q.MaxSteps != nil
	case quintMaxSamples:
		return q.MaxSamples != nil
	case quintSeed:
		return q.Seed != nil
	case quintMatch:
		return q.GetMatch() != ""
	case quintGenerated:
		return q.GetGenerated() != ""
	}
	return false
}

type apalacheField string

const (
	apalacheInit      apalacheField = "init"
	apalacheNext      apalacheField = "next"
	apalacheCinit     apalacheField = "cinit"
	apalacheInv       apalacheField = "inv"
	apalacheTemporal  apalacheField = "temporal"
	apalacheLength    apalacheField = "length"
	apalacheMaxRun    apalacheField = "max_run"
	apalacheDeadlock  apalacheField = "deadlock"
	apalacheBefore    apalacheField = "before"
	apalacheAction    apalacheField = "action"
	apalacheAssertion apalacheField = "assertion"
)

var everyApalacheField = []apalacheField{apalacheInit, apalacheNext, apalacheCinit, apalacheInv,
	apalacheTemporal, apalacheLength, apalacheMaxRun, apalacheDeadlock, apalacheBefore, apalacheAction, apalacheAssertion}

// apalacheCheckFields leave out temporal: Apalache checks no temporal
// property (D-078).
var apalacheCheckFields = []apalacheField{apalacheInit, apalacheNext, apalacheCinit, apalacheInv,
	apalacheLength, apalacheDeadlock}

var apalacheFields = map[modelv0.Mode]struct {
	allowed  []apalacheField
	required []apalacheField
}{
	modelv0.Mode_MODE_CHECK:    {allowed: apalacheCheckFields},
	modelv0.Mode_MODE_SIMULATE: {allowed: slices.Concat(apalacheCheckFields, []apalacheField{apalacheMaxRun})},
	modelv0.Mode_MODE_TEST: {
		allowed:  []apalacheField{apalacheBefore, apalacheAction, apalacheAssertion, apalacheCinit},
		required: []apalacheField{apalacheBefore, apalacheAction, apalacheAssertion},
	},
}

func apalachePresent(a *modelv0.ApalacheOptions, f apalacheField) bool {
	switch f {
	case apalacheInit:
		return a.GetInit() != ""
	case apalacheNext:
		return a.GetNext() != ""
	case apalacheCinit:
		return a.GetCinit() != ""
	case apalacheInv:
		return len(a.GetInv()) > 0
	case apalacheTemporal:
		return len(a.GetTemporal()) > 0
	case apalacheLength:
		return a.Length != nil
	case apalacheMaxRun:
		return a.MaxRun != nil
	case apalacheDeadlock:
		return a.Deadlock != nil
	case apalacheBefore:
		return a.GetBefore() != ""
	case apalacheAction:
		return a.GetAction() != ""
	case apalacheAssertion:
		return a.GetAssertion() != ""
	}
	return false
}

func optionPresent(c *modelv0.Check, o option) bool {
	switch o {
	case optionConfig:
		return c.GetConfig() != ""
	case optionSimulate:
		return c.GetSimulate() != nil
	case optionDumpDot:
		return c.GetDumpDot()
	case optionApalache:
		return c.GetApalache() != nil
	case optionQuint:
		return c.GetQuint() != nil
	case optionDeadlockReason:
		return c.GetDeadlockReason() != ""
	case optionProject:
		return c.GetProject() != nil
	case optionWorkers:
		return c.Workers != nil
	case optionHeap:
		return c.GetHeap() != ""
	case optionTimeout:
		return c.Timeout != nil
	}
	return false
}
