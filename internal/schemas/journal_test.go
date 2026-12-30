package schemas

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/abrosimov/daidalos/internal/jsonform"
	journalv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/journal/v0"
)

// journalSamples are written as newline-delimited JSON, a notation for people
// and not the format of a journal (D-088).
var journalSamples = []string{
	"conformance.ndjson",
	"conformance-crash.ndjson",
	"conformance-aborted.ndjson",
}

// journalLines splits a journal sample into its lines, refusing a file that
// does not end in exactly one newline or that holds an empty line.
func journalLines(t *testing.T, name string) [][]byte {
	t.Helper()
	data := sample(t, "journal", name)
	require.True(t, bytes.HasSuffix(data, []byte("\n")), "%s does not end in a newline", name)
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	for i, line := range lines {
		require.NotEmpty(t, line, "%s line %d is empty", name, i+1)
	}
	return lines
}

func readJournal(t *testing.T, name string) []*journalv0.Record {
	t.Helper()
	var out []*journalv0.Record
	for i, data := range journalLines(t, name) {
		line := &journalv0.Record{}
		require.NoError(t, protojson.Unmarshal(data, line), "%s line %d", name, i+1)
		out = append(out, line)
	}
	return out
}

// ariadne-kadmou[journal-samples-read-strictly|tests|kadmos://oikos/decisions/2026/12/D-085-an-implementation-journal-is-reinstated-as-daidalos-journal-v0-laid-out-from-the-pinax-binding-and-the-nomos-bridge-rules.md]
func TestEveryJournalSampleLineReadsStrictlyAndIsWrittenAsItsCanonicalJSON(t *testing.T) {
	for _, name := range journalSamples {
		t.Run(name, func(t *testing.T) {
			for i, data := range journalLines(t, name) {
				line := &journalv0.Record{}
				require.NoError(t, protojson.Unmarshal(data, line), "line %d", i+1)

				canonical, err := jsonform.Canonical(line)

				require.NoError(t, err)
				require.Equal(t, string(canonical), string(data), "line %d", i+1)
			}
		})
	}
}

func TestEveryJournalSampleIsCompleteOrEndsAsAborted(t *testing.T) {
	reasons := map[string]journalv0.EndReason{
		"conformance.ndjson":         journalv0.EndReason_END_REASON_COMPLETED,
		"conformance-crash.ndjson":   journalv0.EndReason_END_REASON_CRASH_INJECTED,
		"conformance-aborted.ndjson": journalv0.EndReason_END_REASON_ABORTED,
	}
	for _, name := range journalSamples {
		t.Run(name, func(t *testing.T) {
			lines := readJournal(t, name)
			require.GreaterOrEqual(t, len(lines), 2)

			for i, line := range lines {
				require.Equal(t, uint32(i+1), line.GetSeq())
				switch i {
				case 0:
					require.NotNil(t, line.GetStart(), "line 1 is not the start")
				case len(lines) - 1:
					require.NotNil(t, line.GetEnd(), "the last line is not the end")
				default:
					require.NotNil(t, line.GetEvent(), "line %d is not an event", i+1)
				}
			}
			start := lines[0].GetStart()
			require.Equal(t, "daidalos.journal.v0", start.GetSchemaVersion())
			require.Equal(t, uint32(1), start.GetRevision())
			require.Equal(t, reasons[name], lines[len(lines)-1].GetEnd().GetReason())
		})
	}
}

func TestTheJournalSamplesTogetherSetEveryFieldOfThePackage(t *testing.T) {
	set := map[protoreflect.FullName]bool{}
	var walk func(m protoreflect.Message)
	walk = func(m protoreflect.Message) {
		m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			set[fd.FullName()] = true
			switch {
			case fd.IsList() && fd.Message() != nil:
				for i := range v.List().Len() {
					walk(v.List().Get(i).Message())
				}
			case fd.Message() != nil && !fd.IsMap():
				walk(v.Message())
			}
			return true
		})
	}
	for _, name := range journalSamples {
		for _, line := range readJournal(t, name) {
			walk(line.ProtoReflect())
		}
	}

	var unsetFields []string
	file := (&journalv0.Record{}).ProtoReflect().Descriptor().ParentFile()
	for i := range file.Messages().Len() {
		md := file.Messages().Get(i)
		for j := range md.Fields().Len() {
			if fd := md.Fields().Get(j); !set[fd.FullName()] {
				unsetFields = append(unsetFields, string(fd.FullName()))
			}
		}
	}
	require.Empty(t, unsetFields)
}

func TestAJournalLineCarryingAFieldThePackageDoesNotDeclareIsRefused(t *testing.T) {
	// The removed journal schema carried a clock on every event; this package
	// carries none.
	data := journalLines(t, "conformance.ndjson")[1]
	text := strings.Replace(string(data), `{"event":{`, `{"event":{"clock":{"logical":"1"},`, 1)

	err := protojson.Unmarshal([]byte(text), &journalv0.Record{})

	require.ErrorContains(t, err, `unknown field "clock"`)
}
