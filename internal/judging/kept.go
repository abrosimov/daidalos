package judging

// ariadne-kadmou[compare-rewrite-and-record-kept-counterexamples|implements|kadmos://oikos/requirements/2026/11/REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally.md]

// ariadne-kadmou[keep-the-native-document-of-a-kept-trace|implements|kadmos://oikos/decisions/2026/12/D-087-the-native-document-of-a-kept-trace-is-kept-beside-it-and-the-trace-is-derived-from-it.md]

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	"github.com/abrosimov/daidalos/internal/jsonform"
	"github.com/abrosimov/daidalos/internal/outcome"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	"github.com/abrosimov/daidalos/internal/traceconv"
	"github.com/abrosimov/daidalos/internal/validation"
)

// KeptDir is the directory of kept counterexamples in a model directory.
const KeptDir = "counterexamples"

const (
	reasonNoKept      = "no kept counterexample"
	reasonKeptDiffers = "kept counterexample differs"
)

// KeptPath is the kept counterexample of a check, relative to the model
// directory.
func KeptPath(checkID string) string {
	return KeptDir + "/" + checkID + ".json"
}

// keptRevision is the revision of the counterexample format this tool writes:
// 2 since the native document is kept beside the trace (D-087).
const keptRevision = 2

// NativePath is the native document the kept counterexample of a check is
// derived from, relative to the model directory.
func NativePath(c *modelv0.Check) string {
	return KeptDir + "/" + c.GetId() + validation.NativeSuffix(c.GetTool())
}

func nativeFormat(tool modelv0.Tool) evidencev0.NativeTraceFormat {
	switch tool {
	case modelv0.Tool_TOOL_TLC:
		return evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_TLC_TOOL_OUTPUT
	case modelv0.Tool_TOOL_APALACHE, modelv0.Tool_TOOL_QUINT:
		return evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF
	}
	return evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_UNSPECIFIED
}

// nativeTraceSHA256 converts a native document and digests its trace.
func nativeTraceSHA256(format evidencev0.NativeTraceFormat, document []byte) (string, error) {
	var trace *tracev0.Trace
	var err error
	switch format {
	case evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_TLC_TOOL_OUTPUT:
		trace, err = outcome.TLCTrace(document)
	case evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF:
		trace, err = traceconv.FromITF(document)
	default:
		err = fmt.Errorf("the format %s has no converter", format)
	}
	if err != nil {
		return "", err
	}
	if trace == nil {
		return "", errors.New("it reports no trace")
	}
	return canon.TraceSHA256(trace)
}

// produced is what one check's run yielded for its counterexample: the trace
// in written form, when the reader found one, its digest and the native
// document it was converted from.
type produced struct {
	trace  *tracev0.Trace
	digest string
	native []byte
}

// keptFiles reads and writes the kept counterexamples of one model; the root
// confines every access to the model directory.
type keptFiles struct {
	root   *os.Root
	update bool
}

// keep applies CompareKept, RewriteKept or RecordUnexpected to a judged
// check (D-046, D-039, D-065) and returns the comparison with the verdict and
// reason it leaves. Only a holding check's unexpected violation and the update
// request write a file; nothing here deletes one.
func (r Request) keep(files keptFiles, c *modelv0.Check, s *Snapshot, result *evidencev0.CheckResult, p produced) (*evidencev0.KeptComparison, error) {
	producedDigest := p.digest
	// Apalache's trace changes between runs of the same inputs; its digest would break INV-00018 (D-065).
	if onApalache(c) {
		producedDigest = ""
	}
	observed := result.GetObserved()
	if c.GetExpect().GetViolation() == nil {
		if !isViolation(observed.GetOutcomeClass()) || result.GetVerdict() != evidencev0.Verdict_VERDICT_FAIL {
			return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, ProducedTraceSha256: producedDigest}, nil
		}
		cx, err := r.counterexample(c, s, observed, p)
		if err != nil {
			return nil, err
		}
		if err := files.write(c, cx, p.native); err != nil {
			return nil, err
		}
		result.Reason += "; its trace was written to " + KeptPath(c.GetId())
		return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_RECORDED, ProducedTraceSha256: producedDigest}, nil
	}
	if result.GetVerdict() != evidencev0.Verdict_VERDICT_PASS {
		return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_NOT_APPLICABLE, ProducedTraceSha256: producedDigest}, nil
	}
	cx, err := r.counterexample(c, s, observed, p)
	if err != nil {
		return nil, err
	}
	if files.update {
		if err := files.write(c, cx, p.native); err != nil {
			return nil, err
		}
		result.Reason = "outcome matches; the kept counterexample was rewritten from this run"
		return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_REWRITTEN, ProducedTraceSha256: producedDigest}, nil
	}
	kept, keptFile, err := files.read(c)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		result.Verdict = evidencev0.Verdict_VERDICT_FAIL
		result.Reason = reasonNoKept + " at " + KeptPath(c.GetId()) + "; --update-kept writes it from this run"
		return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MISSING, ProducedTraceSha256: producedDigest}, nil
	case err != nil:
		var refused *refusedKeptError
		if !errors.As(err, &refused) {
			return nil, err
		}
		result.Verdict = evidencev0.Verdict_VERDICT_FAIL
		result.Reason = reasonKeptDiffers + ": " + refused.Error()
		return &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED, ProducedTraceSha256: producedDigest, KeptFile: keptFile}, nil
	}
	comparison, differences, err := compareKept(onApalache(c), kept, cx)
	if err != nil {
		return nil, fmt.Errorf("check %s: comparing with %s: %w", c.GetId(), KeptPath(c.GetId()), err)
	}
	comparison.ProducedTraceSha256 = producedDigest
	comparison.KeptFile = keptFile
	if comparison.GetOutcome() == evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED {
		result.Verdict = evidencev0.Verdict_VERDICT_FAIL
		result.Reason = reasonKeptDiffers + ": " + strings.Join(differences, "; ")
	}
	return comparison, nil
}

// counterexample is the Counterexample this run produced for check c.
func (r Request) counterexample(c *modelv0.Check, s *Snapshot, o *evidencev0.ObservedOutcome, p produced) (*evidencev0.Counterexample, error) {
	trace := p.trace
	if trace == nil {
		trace = &tracev0.Trace{}
	}
	digest := p.digest
	if digest == "" {
		var err error
		if digest, err = canon.TraceSHA256(trace); err != nil {
			return nil, fmt.Errorf("check %s: digesting its counterexample: %w", c.GetId(), err)
		}
	}
	prov, err := r.provenance(c, s)
	if err != nil {
		return nil, err
	}
	options, err := runOptions(c, s)
	if err != nil {
		return nil, err
	}
	var native *evidencev0.NativeTrace
	if p.trace != nil {
		native = &evidencev0.NativeTrace{Format: nativeFormat(c.GetTool()), Sha256: fmt.Sprintf("%x", sha256.Sum256(p.native))}
	}
	return &evidencev0.Counterexample{
		Revision:      keptRevision,
		Native:        native,
		SchemaVersion: string(evidencev0.File_daidalos_evidence_v0_counterexample_proto.Package()),
		Provenance:    prov,
		Expected:      proto.CloneOf(c.GetExpect()),
		Claim:         c.GetClaim(),
		Options:       options,
		Key: &evidencev0.RegressionKey{
			ObservedClass: o.GetOutcomeClass(),
			Violated:      slices.Clone(o.GetNamed()),
			Counts:        proto.CloneOf(o.GetCounts()),
			TraceLength:   uint32(len(trace.GetState())),
		},
		Trace:       trace,
		TraceSha256: digest,
	}, nil
}

func (r Request) provenance(c *modelv0.Check, s *Snapshot) (*evidencev0.Provenance, error) {
	tool, err := toolIdentity(r.Image, c.GetTool())
	if err != nil {
		return nil, fmt.Errorf("check %s: naming the tool of its counterexample: %w", c.GetId(), err)
	}
	sources := make([]*evidencev0.SourceFile, 0, len(s.files))
	for _, rel := range slices.Sorted(maps.Keys(s.files)) {
		sources = append(sources, &evidencev0.SourceFile{Path: rel, Sha256: fmt.Sprintf("%x", sha256.Sum256(s.files[rel]))})
	}
	return &evidencev0.Provenance{
		Model:        r.Model.Name,
		CheckId:      c.GetId(),
		Config:       c.GetConfig(),
		Module:       c.GetModule(),
		Source:       sources,
		Tool:         tool,
		ImageVersion: r.Image.Version,
		Platform:     r.Image.Platform,
	}, nil
}

// runOptions are the options of the check's tool that decide which trace it
// reports, as the judged run passed them.
func runOptions(c *modelv0.Check, s *Snapshot) (*evidencev0.RunOptions, error) {
	switch c.GetTool() {
	case modelv0.Tool_TOOL_TLC:
		data, err := s.file(c.GetConfig())
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", c.GetId(), err)
		}
		cfg, err := validation.ParseConfiguration(data)
		if err != nil {
			return nil, fmt.Errorf("check %s: reading %s for its deadlock setting: %w", c.GetId(), c.GetConfig(), err)
		}
		o := &evidencev0.RunOptions{
			Workers:       Workers(c),
			Fingerprint:   proto.Uint32(tlcFingerprint),
			CheckDeadlock: proto.Bool(cfg.CheckDeadlock == nil || *cfg.CheckDeadlock),
		}
		if c.GetMode() == modelv0.Mode_MODE_SIMULATE {
			o.Simulate = proto.CloneOf(c.GetSimulate())
		}
		return o, nil
	case modelv0.Tool_TOOL_APALACHE:
		o := &evidencev0.RunOptions{Apalache: proto.CloneOf(c.GetApalache())}
		if c.GetMode() == modelv0.Mode_MODE_CHECK || c.GetMode() == modelv0.Mode_MODE_SIMULATE {
			o.CheckDeadlock = proto.Bool(c.GetApalache().Deadlock == nil || c.GetApalache().GetDeadlock())
		}
		return o, nil
	case modelv0.Tool_TOOL_QUINT:
		o := &evidencev0.RunOptions{Quint: proto.CloneOf(c.GetQuint())}
		switch c.GetMode() {
		case modelv0.Mode_MODE_CHECK:
			o.CheckDeadlock = proto.Bool(true)
		case modelv0.Mode_MODE_SIMULATE:
			o.CheckDeadlock = proto.Bool(false)
		}
		return o, nil
	}
	return &evidencev0.RunOptions{}, nil
}

// onApalache is a check whose trace Apalache finds: Apalache's own, and a
// Quint CHECK, which runs quint verify on Apalache (D-078).
func onApalache(c *modelv0.Check) bool {
	return c.GetTool() == modelv0.Tool_TOOL_APALACHE || c.GetTool() == modelv0.Tool_TOOL_QUINT && c.GetMode() == modelv0.Mode_MODE_CHECK
}

// compareKept compares the kept counterexample with the produced one (INV-00034,
// D-057): the regression keys field by field and the canonical traces. A
// counterexample Apalache found is compared by its observed class, named
// properties and trace length only (keyOnly), since the pinned Apalache returns
// a different trace on identical inputs (D-065). The differences are phrased
// for the reason.
func compareKept(keyOnly bool, kept, produced *evidencev0.Counterexample) (*evidencev0.KeptComparison, []string, error) {
	k := &evidencev0.KeptComparison{Outcome: evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, KeptTraceSha256: kept.GetTraceSha256()}
	kk, pk := kept.GetKey(), produced.GetKey()
	var differences []string
	differ := func(field evidencev0.RegressionKeyField, text string) {
		k.DifferingKeyField = append(k.DifferingKeyField, field)
		differences = append(differences, text)
	}
	if kk.GetObservedClass() != pk.GetObservedClass() {
		differ(evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_OBSERVED_CLASS,
			fmt.Sprintf("observed class %s, kept %s", className(pk.GetObservedClass()), className(kk.GetObservedClass())))
	}
	if !slices.Equal(kk.GetViolated(), pk.GetViolated()) {
		differ(evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_VIOLATED,
			fmt.Sprintf("violated properties %s, kept %s", propertyList(pk.GetViolated()), propertyList(kk.GetViolated())))
	}
	if !keyOnly && !proto.Equal(kk.GetCounts(), pk.GetCounts()) {
		differ(evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_COUNTS,
			fmt.Sprintf("state counts %s, kept %s", countsText(pk.GetCounts()), countsText(kk.GetCounts())))
	}
	if kk.GetTraceLength() != pk.GetTraceLength() {
		differ(evidencev0.RegressionKeyField_REGRESSION_KEY_FIELD_TRACE_LENGTH,
			fmt.Sprintf("trace length %d, kept %d", pk.GetTraceLength(), kk.GetTraceLength()))
	}
	if !keyOnly {
		kt, err := canon.Trace(kept.GetTrace())
		if err != nil {
			return nil, nil, fmt.Errorf("the kept trace: %w", err)
		}
		pt, err := canon.Trace(produced.GetTrace())
		if err != nil {
			return nil, nil, fmt.Errorf("the produced trace: %w", err)
		}
		if !proto.Equal(kt, pt) {
			if first, ok := firstDifferingState(kt, pt); ok {
				k.FirstDifferingState = proto.Uint32(first)
				differences = append(differences, fmt.Sprintf("first differing state %d", first))
			} else {
				differences = append(differences, traceDifference(kt, pt))
			}
		}
	}
	if len(differences) > 0 {
		k.Outcome = evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED
	}
	return k, differences, nil
}

// firstDifferingState is the index, from 1, of the first state at which two
// canonical traces differ; none when one is a prefix of the other.
func firstDifferingState(a, b *tracev0.Trace) (uint32, bool) {
	for i := range min(len(a.GetState()), len(b.GetState())) {
		if !proto.Equal(a.GetState()[i], b.GetState()[i]) {
			return uint32(i + 1), true
		}
	}
	return 0, false
}

// traceDifference names what differs between two canonical traces whose
// states agree up to the shorter one's length.
func traceDifference(kept, produced *tracev0.Trace) string {
	switch {
	case len(kept.GetState()) > len(produced.GetState()):
		return fmt.Sprintf("first differing state %d, which this run's trace does not have", len(produced.GetState())+1)
	case len(kept.GetState()) < len(produced.GetState()):
		return fmt.Sprintf("first differing state %d, which the kept trace does not have", len(kept.GetState())+1)
	case !slices.Equal(kept.GetVariable(), produced.GetVariable()):
		return "the traces declare different variables"
	case !proto.Equal(&tracev0.Trace{Param: kept.GetParam()}, &tracev0.Trace{Param: produced.GetParam()}):
		return "the traces' constants differ"
	}
	return "the traces end differently: their loop or stuttering step differs"
}

func propertyList(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func countsText(c *evidencev0.StateCounts) string {
	var parts []string
	if c.StatesGenerated != nil {
		parts = append(parts, strconv.FormatUint(c.GetStatesGenerated(), 10)+" generated")
	}
	if c.DistinctStates != nil {
		parts = append(parts, strconv.FormatUint(c.GetDistinctStates(), 10)+" distinct")
	}
	if c.Depth != nil {
		parts = append(parts, "depth "+strconv.FormatUint(uint64(c.GetDepth()), 10))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// refusedKeptError is a kept file that is not a counterexample the tool
// wrote, so it is compared with nothing and fails its check.
type refusedKeptError struct {
	path   string
	reason string
}

func (e *refusedKeptError) Error() string {
	return e.path + " is not a counterexample the tool wrote: " + e.reason
}

// read reads a kept counterexample strictly, in any JSON layout (D-057), and
// refuses one whose schema or digest is not the tool's or whose trace is not
// the one its native document gives (D-087). Once the file's bytes
// were read it also returns the file with their digest (D-080), refused or
// not.
func (f keptFiles) read(c *modelv0.Check) (*evidencev0.Counterexample, *evidencev0.SourceFile, error) {
	rel := KeptPath(c.GetId())
	data, err := f.root.ReadFile(rel)
	if err != nil {
		return nil, nil, fmt.Errorf("check %s: reading %s: %w", c.GetId(), rel, err)
	}
	file := sourceFile(rel, data)
	var cx evidencev0.Counterexample
	if err := protojson.Unmarshal(data, &cx); err != nil {
		return nil, file, &refusedKeptError{path: rel, reason: "it does not read as daidalos.evidence.v0.Counterexample: " + err.Error()}
	}
	if want := string(evidencev0.File_daidalos_evidence_v0_counterexample_proto.Package()); cx.GetSchemaVersion() != want {
		return nil, file, &refusedKeptError{path: rel, reason: fmt.Sprintf("its schema_version is %q, not %q", cx.GetSchemaVersion(), want)}
	}
	digest, err := canon.TraceSHA256(cx.GetTrace())
	if err != nil {
		return nil, file, &refusedKeptError{path: rel, reason: "its trace has no canonical form: " + err.Error()}
	}
	if digest != cx.GetTraceSha256() {
		return nil, file, &refusedKeptError{path: rel, reason: fmt.Sprintf("its trace_sha256 %s is not the digest %s of its trace", cx.GetTraceSha256(), digest)}
	}
	reason, err := f.nativeMismatch(c, &cx)
	if err != nil {
		return nil, nil, err
	}
	if reason != "" {
		return nil, file, &refusedKeptError{path: rel, reason: reason}
	}
	return &cx, file, nil
}

// nativeMismatch is why a kept counterexample is not derived from the native
// document beside it, empty when it is. Only the revision this tool writes is
// read: an earlier one names no native document.
func (f keptFiles) nativeMismatch(c *modelv0.Check, cx *evidencev0.Counterexample) (string, error) {
	if cx.GetRevision() != keptRevision {
		return fmt.Sprintf("its revision is %d, and this tool reads only %d; delete the file and write it again with --update-kept", cx.GetRevision(), keptRevision), nil
	}
	native := cx.GetNative()
	if native == nil {
		if len(cx.GetTrace().GetState()) > 0 {
			return "it names no native document for its trace", nil
		}
		return "", nil
	}
	if want := nativeFormat(c.GetTool()); native.GetFormat() != want {
		return fmt.Sprintf("its native document has the format %s, not %s", native.GetFormat(), want), nil
	}
	rel := NativePath(c)
	document, err := f.root.ReadFile(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return "its native document " + rel + " is absent", nil
	}
	if err != nil {
		return "", fmt.Errorf("check %s: reading %s: %w", c.GetId(), rel, err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(document)); got != native.GetSha256() {
		return fmt.Sprintf("%s has the sha256 %s, not the %s it names", rel, got, native.GetSha256()), nil
	}
	digest, err := nativeTraceSHA256(native.GetFormat(), document)
	if err != nil {
		return fmt.Sprintf("its native document %s does not convert: %s", rel, err), nil
	}
	if digest != cx.GetTraceSha256() {
		return fmt.Sprintf("its native document %s converts into a trace with the digest %s, not its trace_sha256 %s", rel, digest, cx.GetTraceSha256()), nil
	}
	return "", nil
}

// keptLayout lays out a kept counterexample (D-057): the stable layout, with
// each state of its trace as canonical JSON on one line.
func keptLayout(cx *evidencev0.Counterexample) ([]byte, error) {
	return jsonform.StableInline(cx, (&tracev0.State{}).ProtoReflect().Descriptor().FullName())
}

// write writes a kept counterexample in its layout and the native document of
// its trace, creating the directory of kept counterexamples. A run without a
// trace leaves no native document of an earlier one.
func (f keptFiles) write(c *modelv0.Check, cx *evidencev0.Counterexample, document []byte) error {
	checkID := c.GetId()
	rel := KeptPath(checkID)
	data, err := keptLayout(cx)
	if err != nil {
		return fmt.Errorf("check %s: laying out its counterexample: %w", checkID, err)
	}
	if err := f.root.MkdirAll(path.Dir(rel), 0o755); err != nil {
		return fmt.Errorf("check %s: creating %s: %w", checkID, KeptDir, err)
	}
	native := NativePath(c)
	if cx.GetNative() == nil {
		if err := f.root.Remove(native); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("check %s: removing the native document %s of the trace it replaces: %w", checkID, native, err)
		}
	} else if err := f.root.WriteFile(native, document, 0o644); err != nil {
		return fmt.Errorf("check %s: writing %s: %w", checkID, native, err)
	}
	if err := f.root.WriteFile(rel, data, 0o644); err != nil {
		return fmt.Errorf("check %s: writing %s: %w", checkID, rel, err)
	}
	return nil
}
