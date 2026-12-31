package outcome

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/canon"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	tracev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/trace/v0"
	"github.com/abrosimov/daidalos/internal/traceconv"
	"github.com/abrosimov/daidalos/internal/validation"
)

// TLC's message codes (tlc2.output.EC) the reader acts on.
const (
	msgAssumptionFalse     = 2104
	msgInvariantInitial    = 2107
	msgPropertyInitial     = 2108
	msgInvariantViolated   = 2110
	msgActionProperty      = 2112
	msgDeadlock            = 2114
	msgTemporalProperty    = 2116
	msgBehaviourUpTo       = 2121
	msgBackToState         = 2122
	msgAssertFalse         = 2132
	msgSearchStarted       = 2187
	msgSimulationStarted   = 2188
	msgDepth               = 2194
	msgStatesFinal         = 2199
	msgSimulationStates    = 2210
	msgState               = 2217
	msgStuttering          = 2218
	msgCounterexample      = 2264
	msgFinished            = 2186
	severityError          = 1
	stateMessageSeverity   = 4
	exitAssumption         = 10
	exitDeadlock           = 11
	exitInvariantViolation = 12
	exitPropertyViolation  = 13
	exitAssertion          = 14
)

type violation struct {
	class evidencev0.OutcomeClass
	exit  uint32
}

var violations = map[int]violation{
	msgAssumptionFalse:   {evidencev0.OutcomeClass_OUTCOME_CLASS_ASSUMPTION_VIOLATED, exitAssumption},
	msgInvariantInitial:  {evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, exitInvariantViolation},
	msgInvariantViolated: {evidencev0.OutcomeClass_OUTCOME_CLASS_INVARIANT_VIOLATED, exitInvariantViolation},
	msgPropertyInitial:   {evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, exitPropertyViolation},
	msgActionProperty:    {evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, exitPropertyViolation},
	msgTemporalProperty:  {evidencev0.OutcomeClass_OUTCOME_CLASS_PROPERTY_VIOLATED, exitPropertyViolation},
	msgDeadlock:          {evidencev0.OutcomeClass_OUTCOME_CLASS_DEADLOCK, exitDeadlock},
	msgAssertFalse:       {evidencev0.OutcomeClass_OUTCOME_CLASS_ASSERTION_VIOLATED, exitAssertion},
}

var (
	startMessage   = regexp.MustCompile(`^@!@!@STARTMSG (\d+):(\d+) @!@!@$`)
	endMessage     = regexp.MustCompile(`^@!@!@ENDMSG (\d+) @!@!@$`)
	namedViolation = map[int]*regexp.Regexp{
		msgInvariantViolated: regexp.MustCompile(`^Invariant ([A-Za-z0-9_]+) is violated\.$`),
		msgInvariantInitial:  regexp.MustCompile(`^Invariant ([A-Za-z0-9_]+) is violated by the initial state:$`),
		msgActionProperty:    regexp.MustCompile(`^Action property ([A-Za-z0-9_]+) is violated\.$`),
		msgPropertyInitial:   regexp.MustCompile(`^Property ([A-Za-z0-9_]+) is violated by the initial state:$`),
		msgTemporalProperty:  regexp.MustCompile(`^Temporal propert(?:y|ies) (.+) (?:was|were) violated\.$`),
	}
	assumptionAt    = regexp.MustCompile(`^Assumption line (\d+), col (\d+) to line (\d+), col (\d+) of module ([A-Za-z0-9_]+) is false\.$`)
	nameListSep     = regexp.MustCompile(`, | and `)
	statesFinal     = regexp.MustCompile(`^(-?[0-9,]+) states generated, (-?[0-9,]+) distinct states found`)
	depthLine       = regexp.MustCompile(`^The depth of the complete state graph search is (-?[0-9,]+)\.$`)
	simulatedStates = regexp.MustCompile(`^The number of states generated: (-?[0-9,]+)$`)
	oneWorker       = regexp.MustCompile(`\bwith 1 worker on\b`)
	stateHeader     = regexp.MustCompile(`^(\d+): <(.*)>$`)
	actionHeader    = regexp.MustCompile(`^([A-Za-z0-9_]+)(?:\(.*\))? line (\d+), col (\d+) to line (\d+), col (\d+) of module ([A-Za-z0-9_]+)$`)
	stutteringLine  = regexp.MustCompile(`^(\d+): Stuttering$`)
)

type tlcMessage struct {
	code     int
	severity int
	body     []string
}

// ReadTLC reads TLC's `-tool` output on stdout. It yields the observed
// outcome and, when the report prints exactly one behaviour, its trace in
// written form. modules are the model's module texts, through which a false
// assumption TLC names by its location is mapped to the named ASSUME
// (D-063). A report with a message block left open is refused.
func ReadTLC(stdout []byte, modules [][]byte, run Run) (*evidencev0.ObservedOutcome, *tracev0.Trace, error) {
	if err := run.check(); err != nil {
		return nil, nil, err
	}
	if o, ok := run.ended(); ok {
		return o, nil, nil
	}
	messages, err := tlcMessages(stdout)
	if err != nil {
		return nil, nil, err
	}
	observed := tlcClass(messages, run)
	observed.Named = tlcNamed(messages, modules)
	observed.Counts = tlcCounts(messages, observed.GetOutcomeClass())
	trace, err := tlcTrace(messages)
	if err != nil {
		return nil, nil, err
	}
	return observed, trace, nil
}

// TLCTrace is the trace alone of a `-tool` output, nil when it reports none.
func TLCTrace(stdout []byte) (*tracev0.Trace, error) {
	messages, err := tlcMessages(stdout)
	if err != nil {
		return nil, err
	}
	return tlcTrace(messages)
}

func tlcMessages(stdout []byte) ([]tlcMessage, error) {
	var messages []tlcMessage
	var open *tlcMessage
	for n, line := range lines(stdout) {
		if m := startMessage.FindStringSubmatch(line); m != nil {
			if open != nil {
				return nil, fmt.Errorf("TLC report line %d: message %d starts inside message %d", n+1, atoi(m[1]), open.code)
			}
			open = &tlcMessage{code: atoi(m[1]), severity: atoi(m[2])}
			continue
		}
		if m := endMessage.FindStringSubmatch(line); m != nil {
			if open == nil || atoi(m[1]) != open.code {
				return nil, fmt.Errorf("TLC report line %d: message %s ends but was not started", n+1, m[1])
			}
			messages = append(messages, *open)
			open = nil
			continue
		}
		if open != nil {
			open.body = append(open.body, line)
		}
	}
	if open != nil {
		return nil, fmt.Errorf("TLC report: message %d is not closed, so the report is cut off", open.code)
	}
	return messages, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func tlcClass(messages []tlcMessage, run Run) *evidencev0.ObservedOutcome {
	code, _ := run.code()
	var first *tlcMessage
	for i := range messages {
		if messages[i].severity == severityError {
			first = &messages[i]
			break
		}
	}
	if first == nil {
		if code == 0 && hasMessage(messages, msgFinished) {
			return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS)
		}
		return run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD)
	}
	text := run.relative(messageText(first.body))
	if v, ok := violations[first.code]; ok {
		if code == v.exit {
			o := run.observed(v.class)
			if v.class == evidencev0.OutcomeClass_OUTCOME_CLASS_ASSERTION_VIOLATED {
				o.Message = text
			}
			return o
		}
		o := run.observed(evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD)
		o.Message = text
		return o
	}
	class := evidencev0.OutcomeClass_OUTCOME_CLASS_ERROR
	if code == 0 {
		class = evidencev0.OutcomeClass_OUTCOME_CLASS_UNREAD
	}
	o := run.observed(class)
	o.Message = text
	return o
}

// messageText is a message's body with its trailing empty lines removed.
func messageText(body []string) string {
	end := len(body)
	for end > 0 && strings.TrimSpace(body[end-1]) == "" {
		end--
	}
	return strings.Join(body[:end], "\n")
}

func hasMessage(messages []tlcMessage, code int) bool {
	for _, m := range messages {
		if m.code == code {
			return true
		}
	}
	return false
}

func tlcNamed(messages []tlcMessage, modules [][]byte) []string {
	var names []string
	for _, m := range messages {
		if len(m.body) == 0 {
			continue
		}
		head := m.body[0]
		if m.code == msgAssumptionFalse {
			if name, ok := assumptionName(head, modules); ok {
				names = append(names, name)
			}
			continue
		}
		pattern, ok := namedViolation[m.code]
		if !ok {
			continue
		}
		match := pattern.FindStringSubmatch(head)
		if match == nil {
			continue
		}
		names = append(names, nameListSep.Split(match[1], -1)...)
	}
	return sortedDistinct(names)
}

// assumptionName maps `Assumption line L, col C to line L', col C' of module
// M is false.` to the named ASSUME of M whose expression spans exactly that
// range; none matching leaves the assumption unnamed.
func assumptionName(line string, modules [][]byte) (string, bool) {
	m := assumptionAt.FindStringSubmatch(line)
	if m == nil {
		return "", false
	}
	want := validation.NamedAssumption{BeginLine: atoi(m[1]), BeginColumn: atoi(m[2]), EndLine: atoi(m[3]), EndColumn: atoi(m[4])}
	for _, text := range modules {
		module, assumptions := validation.NamedAssumptions(text)
		if module != m[5] {
			continue
		}
		for _, a := range assumptions {
			want.Name = a.Name
			if a == want {
				return a.Name, true
			}
		}
	}
	return "", false
}

// tlcCounts reads the final count messages: 2199 and 2194 for a search, the
// depth only with one worker (D-062); for a simulation, 2210 when it holds
// and nothing otherwise.
func tlcCounts(messages []tlcMessage, class evidencev0.OutcomeClass) *evidencev0.StateCounts {
	counts := &evidencev0.StateCounts{}
	if hasMessage(messages, msgSimulationStarted) {
		if class != evidencev0.OutcomeClass_OUTCOME_CLASS_HOLDS {
			return nil
		}
		if m := lastMatch(messages, msgSimulationStates, simulatedStates); m != nil {
			counts.StatesGenerated = count(m[1])
		}
	} else {
		if m := lastMatch(messages, msgStatesFinal, statesFinal); m != nil {
			counts.StatesGenerated = count(m[1])
			counts.DistinctStates = count(m[2])
		}
		if m := lastMatch(messages, msgDepth, depthLine); m != nil && singleWorker(messages) {
			if d := count(m[1]); d != nil && *d <= uint64(^uint32(0)) {
				counts.Depth = proto.Uint32(uint32(*d))
			}
		}
	}
	if counts.StatesGenerated == nil && counts.DistinctStates == nil && counts.Depth == nil {
		return nil
	}
	return counts
}

func singleWorker(messages []tlcMessage) bool {
	for _, m := range messages {
		if m.code == msgSearchStarted {
			return len(m.body) > 0 && oneWorker.MatchString(m.body[0])
		}
	}
	return false
}

func lastMatch(messages []tlcMessage, code int, pattern *regexp.Regexp) []string {
	var found []string
	for _, m := range messages {
		if m.code != code || len(m.body) == 0 {
			continue
		}
		if match := pattern.FindStringSubmatch(m.body[0]); match != nil {
			found = match
		}
	}
	return found
}

// count reads a count as TLC prints it; -1 is no count.
func count(text string) *uint64 {
	n, err := strconv.ParseUint(strings.ReplaceAll(text, ",", ""), 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

// tlcTrace converts the report's behaviour when it prints exactly one: the
// states after message 2121 or 2264, or the one state inside message 2107 or
// 2108.
func tlcTrace(messages []tlcMessage) (*tracev0.Trace, error) {
	start := -1
	for i, m := range messages {
		switch m.code {
		case msgBehaviourUpTo, msgCounterexample, msgInvariantInitial, msgPropertyInitial:
			if start >= 0 {
				return nil, nil
			}
			start = i
		}
	}
	if start < 0 {
		return nil, nil
	}
	trace := &tracev0.Trace{Meta: &tracev0.TraceMeta{Format: tracev0.NativeFormat_NATIVE_FORMAT_TLC_TOOL_OUTPUT}}
	if code := messages[start].code; code == msgInvariantInitial || code == msgPropertyInitial {
		state, names, err := tlcState(messages[start].body[1:])
		if err != nil {
			return nil, fmt.Errorf("the initial state of message %d: %w", code, err)
		}
		trace.Variable = names
		trace.State = append(trace.State, state)
		return written(trace)
	}
	for _, m := range messages[start+1:] {
		if m.severity != stateMessageSeverity {
			break
		}
		switch m.code {
		case msgState:
			if trace.GetStuttering() {
				return nil, fmt.Errorf("a state follows the stuttering step")
			}
			if err := appendState(trace, m.body); err != nil {
				return nil, err
			}
		case msgStuttering:
			if len(m.body) == 0 || !stutteringLine.MatchString(m.body[0]) {
				return nil, fmt.Errorf("message 2218 is not a stuttering step")
			}
			trace.Stuttering = true
		case msgBackToState:
			return nil, fmt.Errorf("the behaviour returns to an earlier state, which has no capture and no reading yet (D-064)")
		default:
			return nil, fmt.Errorf("message %d inside the behaviour has no reading", m.code)
		}
	}
	if len(trace.GetState()) == 0 {
		return nil, fmt.Errorf("the behaviour prints no state")
	}
	return written(trace)
}

func written(trace *tracev0.Trace) (*tracev0.Trace, error) {
	w, err := canon.Written(trace)
	if err != nil {
		return nil, fmt.Errorf("the -tool trace: %w", err)
	}
	return w, nil
}

func appendState(trace *tracev0.Trace, body []string) error {
	if len(body) == 0 {
		return fmt.Errorf("a state message is empty")
	}
	position := len(trace.GetState()) + 1
	header := stateHeader.FindStringSubmatch(body[0])
	if header == nil || atoi(header[1]) != position {
		return fmt.Errorf("state %d: %q is not its header", position, body[0])
	}
	state, names, err := tlcState(body[1:])
	if err != nil {
		return fmt.Errorf("state %d: %w", position, err)
	}
	if header[2] != "Initial predicate" {
		a := actionHeader.FindStringSubmatch(header[2])
		if a == nil {
			return fmt.Errorf("state %d: action %q has no reading", position, header[2])
		}
		state.Action = &tracev0.Action{Name: a[1], Location: &tracev0.SourceLocation{
			Module:      a[6],
			BeginLine:   uint32(atoi(a[2])),
			BeginColumn: uint32(atoi(a[3])),
			EndLine:     uint32(atoi(a[4])),
			EndColumn:   uint32(atoi(a[5])),
		}}
	}
	if position == 1 {
		trace.Variable = names
	}
	trace.State = append(trace.State, state)
	return nil
}

// tlcState reads `/\ name = value` lines, or one `name = value` line for a
// model with one variable; a value TLC wraps continues on indented lines.
func tlcState(body []string) (*tracev0.State, []string, error) {
	var assignments []string
	for _, line := range body {
		switch {
		case strings.TrimSpace(line) == "":
		case strings.HasPrefix(line, `/\ `):
			assignments = append(assignments, strings.TrimPrefix(line, `/\ `))
		case len(assignments) == 0 || !strings.HasPrefix(line, " "):
			assignments = append(assignments, line)
		default:
			assignments[len(assignments)-1] += "\n" + line
		}
	}
	state := &tracev0.State{Variable: map[string]*tracev0.Value{}}
	var names []string
	for _, a := range assignments {
		name, valueText, ok := strings.Cut(a, " = ")
		if !ok {
			return nil, nil, fmt.Errorf("%q is not an assignment of a variable", a)
		}
		if _, dup := state.Variable[name]; dup {
			return nil, nil, fmt.Errorf("variable %q is assigned twice", name)
		}
		v, err := traceconv.ParseValue(valueText, traceconv.AnyIdentifier)
		if err != nil {
			return nil, nil, fmt.Errorf("variable %q: %w", name, err)
		}
		state.Variable[name] = v
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, nil, fmt.Errorf("the state assigns no variable")
	}
	return state, names, nil
}
