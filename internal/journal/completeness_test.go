package journal

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	journalv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/journal/v0"
)

func start(seq uint32) *journalv0.Record {
	return &journalv0.Record{Seq: seq, Kind: &journalv0.Record_Start{Start: &journalv0.Start{}}}
}

func event(seq uint32) *journalv0.Record {
	return &journalv0.Record{Seq: seq, Kind: &journalv0.Record_Event{Event: &journalv0.Event{}}}
}

func end(seq uint32, reason journalv0.EndReason) *journalv0.Record {
	return &journalv0.Record{Seq: seq, Kind: &journalv0.Record_End{End: &journalv0.End{Reason: reason}}}
}

const (
	completed = journalv0.EndReason_END_REASON_COMPLETED
	crashed   = journalv0.EndReason_END_REASON_CRASH_INJECTED
	aborted   = journalv0.EndReason_END_REASON_ABORTED
)

func TestEachDefectIsReportedOnceAtTheRecordThatShowsIt(t *testing.T) {
	type found struct {
		kind     DefectKind
		position uint64
	}
	for _, tt := range []struct {
		name    string
		records []*journalv0.Record
		want    []found
	}{
		{name: "completed", records: []*journalv0.Record{start(1), event(2), event(3), end(4, completed)}},
		{name: "ended by an injected crash", records: []*journalv0.Record{start(1), event(2), end(3, crashed)}},
		{name: "a run of no step", records: []*journalv0.Record{start(1), end(2, completed)}},
		{name: "no record", want: []found{{NoStart, 1}, {NoEnd, 1}}},
		{name: "truncated", records: []*journalv0.Record{start(1), event(2)}, want: []found{{NoEnd, 3}}},
		{name: "aborted", records: []*journalv0.Record{start(1), end(2, aborted)}, want: []found{{Aborted, 2}}},
		{name: "an End without a reason", records: []*journalv0.Record{start(1), end(2, 0)}, want: []found{{UnknownEndReason, 2}}},
		{name: "a reason of a later schema", records: []*journalv0.Record{start(1), end(2, 99)}, want: []found{{UnknownEndReason, 2}}},
		{name: "the first records lost", records: []*journalv0.Record{event(3), end(4, completed)}, want: []found{{SeqGap, 1}, {NoStart, 1}}},
		{name: "one record lost", records: []*journalv0.Record{start(1), event(3), event(4), end(5, completed)}, want: []found{{SeqGap, 2}}},
		{name: "one record written twice", records: []*journalv0.Record{start(1), event(2), event(2), event(3), end(4, completed)}, want: []found{{SeqBack, 3}}},
		{name: "two records exchanged", records: []*journalv0.Record{start(1), event(3), event(2), end(4, completed)}, want: []found{{SeqGap, 2}, {SeqBack, 3}}},
		{name: "seq from zero", records: []*journalv0.Record{start(0), event(1), end(2, completed)}, want: []found{{SeqBack, 1}}},
		{name: "a second Start", records: []*journalv0.Record{start(1), start(2), end(3, completed)}, want: []found{{RepeatedStart, 2}}},
		{name: "records after the End", records: []*journalv0.Record{start(1), end(2, completed), event(3), end(4, aborted)}, want: []found{{AfterEnd, 3}}},
		{name: "a record of no kind", records: []*journalv0.Record{start(1), {Seq: 2}, end(3, completed)}, want: []found{{NoKind, 2}}},
		{name: "an absent record", records: []*journalv0.Record{start(1), nil, end(2, completed)}, want: []found{{SeqBack, 2}, {NoKind, 2}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := CheckCompleteness(slices.Values(tt.records))

			var got []found
			for _, d := range c.Defects {
				got = append(got, found{d.Kind, d.Position})
			}
			require.Equal(t, tt.want, got, "%v", c.Defects)
			require.Equal(t, len(tt.want) == 0, c.Complete())
			require.Equal(t, uint64(len(tt.records)), c.Records)
		})
	}
}

func TestADefectSaysWhatWasFoundAndWhatStoppedAnAbortedRun(t *testing.T) {
	last := end(4, aborted)
	last.GetEnd().Detail = "a 100% timeout"

	c := CheckCompleteness(slices.Values([]*journalv0.Record{start(1), event(3), last}))

	require.Len(t, c.Defects, 2)
	require.Equal(t, "record 2: seq is 3, expected 2: records are missing before it", c.Defects[0].String())
	require.Equal(t, "record 3: the run was aborted: a 100% timeout", c.Defects[1].String())
	require.Equal(t, aborted, c.EndReason)
}

// complete is the schema's definition, read off its text.
func complete(records []*journalv0.Record) bool {
	n := len(records)
	if n < 2 || records[0].GetStart() == nil || records[n-1].GetEnd() == nil {
		return false
	}
	for i, r := range records {
		if r.GetSeq() != uint32(i+1) || i > 0 && i < n-1 && r.GetEvent() == nil {
			return false
		}
	}
	reason := records[n-1].GetEnd().GetReason()
	return reason == completed || reason == crashed
}

// ariadne-kadmou[journal-completeness-is-the-schemas-definition|tests|kadmos://oikos/decisions/2026/12/D-088-the-journal-schema-fixes-no-encoding-framing-transport-or-persistence.md]
func TestEveryShortSequenceIsCompleteExactlyWhenTheSchemaSaysSo(t *testing.T) {
	var alphabet []*journalv0.Record
	for seq := range uint32(5) {
		alphabet = append(alphabet, start(seq), event(seq), end(seq, completed), end(seq, crashed), end(seq, aborted), &journalv0.Record{Seq: seq})
	}
	checked, completes := 0, 0
	var extend func(prefix []*journalv0.Record)
	extend = func(prefix []*journalv0.Record) {
		want := complete(prefix)
		if got := CheckCompleteness(slices.Values(prefix)); got.Complete() != want {
			require.Failf(t, "differs from the definition", "%v: got %v, want complete %t", prefix, got.Defects, want)
		}
		checked++
		if want {
			completes++
		}
		if len(prefix) == 4 {
			return
		}
		for _, r := range alphabet {
			extend(append(slices.Clip(prefix), r))
		}
	}

	extend(nil)

	require.Equal(t, 1+30+30*30+30*30*30+30*30*30*30, checked)
	require.Equal(t, 6, completes, "one per length from 2 to 4 and per reason of a complete journal")
}

func TestTheSchemasSamplesAreJudgedByTheirEnd(t *testing.T) {
	for name, want := range map[string]struct {
		reason   journalv0.EndReason
		complete bool
	}{
		"conformance.ndjson":         {completed, true},
		"conformance-crash.ndjson":   {crashed, true},
		"conformance-aborted.ndjson": {aborted, false},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", "journal", "v0", "testdata", name))
			require.NoError(t, err)
			var records []*journalv0.Record
			for i, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
				r := &journalv0.Record{}
				require.NoError(t, protojson.Unmarshal(line, r), fmt.Sprintf("record %d", i+1))
				records = append(records, r)
			}

			c := CheckCompleteness(slices.Values(records))

			require.Equal(t, want.reason, c.EndReason)
			require.Equal(t, want.complete, c.Complete(), "%v", c.Defects)
			cut := CheckCompleteness(slices.Values(records[:len(records)-1]))
			require.Equal(t, []Defect{{Kind: NoEnd, Position: uint64(len(records)), Message: "there is no End: the capture was truncated"}}, cut.Defects)
		})
	}
}
