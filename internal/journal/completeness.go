// Package journal checks an implementation's journal over its records,
// whatever encoding and framing they were read from (D-088).
package journal

// ariadne-kadmou[journal-completeness-over-records|implements|kadmos://oikos/decisions/2026/12/D-088-the-journal-schema-fixes-no-encoding-framing-transport-or-persistence.md]

import (
	"fmt"
	"iter"

	journalv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/journal/v0"
)

// DefectKind is one way in which a journal is not complete.
type DefectKind int

const (
	// NoStart: the first record is not a Start, or there is no record.
	NoStart DefectKind = iota + 1
	// RepeatedStart: a later record is a Start.
	RepeatedStart
	// NoKind: a record is neither a Start, an Event nor an End.
	NoKind
	// SeqGap: seq jumps forward, so records before this one are missing.
	SeqGap
	// SeqBack: seq repeats or goes back, so a record was written twice or out
	// of order.
	SeqBack
	// AfterEnd: a record follows the End.
	AfterEnd
	// NoEnd: no record is an End, so the capture was truncated.
	NoEnd
	// Aborted: the End says that the run stopped before its end.
	Aborted
	// UnknownEndReason: the End gives no reason this schema declares.
	UnknownEndReason
)

// Defect is one reason why a journal is incomplete.
type Defect struct {
	Kind DefectKind
	// Position is the place, from 1, of the record that shows the defect in the
	// order the records were read, which is not its seq; for a missing End, and
	// for a journal with no record, it is the place after the last.
	Position uint64
	Message  string
}

func (d Defect) String() string {
	return fmt.Sprintf("record %d: %s", d.Position, d.Message)
}

// Completeness is what the markers of a journal alone say about it, before
// and apart from any match against the model (MBR3, MBR4).
type Completeness struct {
	// Records is how many records were read.
	Records uint64
	// EndReason is the reason of the first End, unspecified without one.
	EndReason journalv0.EndReason
	// Defects are in the order they were found; none means complete.
	Defects []Defect
}

// Complete tells whether a validation of the journal may be Accepted or
// Rejected; that of an incomplete one can only be Inconclusive.
func (c Completeness) Complete() bool {
	return len(c.Defects) == 0
}

// CheckCompleteness reads every record once, in the order given, and holds
// none of them. A reader that fails to decode a record, or finds the last one
// cut, reports that itself: the records it did yield say nothing of it.
func CheckCompleteness(records iter.Seq[*journalv0.Record]) Completeness {
	var c Completeness
	defect := func(kind DefectKind, position uint64, format string, args ...any) {
		c.Defects = append(c.Defects, Defect{Kind: kind, Position: position, Message: fmt.Sprintf(format, args...)})
	}
	// next is the seq expected of the next record. It follows a jump forward
	// and stays on a step back, so that one lost or doubled record is one
	// defect and not one for each record after it.
	next := uint64(1)
	ended, afterEnd := false, false
	for r := range records {
		c.Records++
		at := c.Records
		switch seq := uint64(r.GetSeq()); {
		case seq > next:
			defect(SeqGap, at, "seq is %d, expected %d: records are missing before it", seq, next)
			next = seq + 1
		case seq < next:
			defect(SeqBack, at, "seq is %d, expected %d: a record was repeated or is out of order", seq, next)
		default:
			next++
		}
		if ended && !afterEnd {
			afterEnd = true
			defect(AfterEnd, at, "it follows the End")
		}
		if at == 1 && r.GetStart() == nil {
			defect(NoStart, at, "the first record is not a Start")
		}
		switch r.GetKind().(type) {
		case *journalv0.Record_Start:
			if at > 1 {
				defect(RepeatedStart, at, "it is a Start, which only the first record may be")
			}
		case *journalv0.Record_Event:
		case *journalv0.Record_End:
			if ended {
				continue
			}
			ended = true
			c.EndReason = r.GetEnd().GetReason()
			switch c.EndReason {
			case journalv0.EndReason_END_REASON_COMPLETED, journalv0.EndReason_END_REASON_CRASH_INJECTED:
			case journalv0.EndReason_END_REASON_ABORTED:
				message := "the run was aborted"
				if detail := r.GetEnd().GetDetail(); detail != "" {
					message += ": " + detail
				}
				defect(Aborted, at, "%s", message)
			default:
				defect(UnknownEndReason, at, "the End's reason %s is none the schema declares for an end", c.EndReason)
			}
		default:
			defect(NoKind, at, "it is neither a Start, an Event nor an End")
		}
	}
	if c.Records == 0 {
		defect(NoStart, 1, "the journal holds no record")
	}
	if !ended {
		defect(NoEnd, c.Records+1, "there is no End: the capture was truncated")
	}
	return c
}
