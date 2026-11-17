// Package listing lists the declared checks of a valid manifest, with the
// model's status, as text for people or as protobuf JSON.
package listing

// ariadne-kadmou[list-the-declared-checks|implements|kadmos://oikos/requirements/2026/10/REQ-00018-list-the-declared-checks.md]
// ariadne-kadmou[listing-carries-the-model-status|implements|kadmos://oikos/requirements/2026/10/REQ-00022-report-held-and-active-status.md]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/selection"
)

// Of lists the checks of m that the patterns select, in manifest order.
func Of(m *modelv0.Manifest, patterns []selection.Pattern) (*modelv0.CheckListing, error) {
	checks, err := selection.Checks(m.GetCheck(), patterns)
	if err != nil {
		return nil, err
	}
	l := &modelv0.CheckListing{Model: m.GetModel(), Status: m.GetStatus()}
	for _, c := range checks {
		l.Check = append(l.Check, &modelv0.ListedCheck{
			Id:     c.GetId(),
			Tool:   c.GetTool(),
			Mode:   c.GetMode(),
			Expect: proto.CloneOf(c.GetExpect()),
			Claim:  c.GetClaim(),
		})
	}
	return l, nil
}

const absent = "-"

// WriteText renders the content of the protobuf JSON form for people: a line
// naming the model's status, then one line per check.
func WriteText(w io.Writer, l *modelv0.CheckListing) error {
	var out bytes.Buffer
	out.WriteString(statusLine(l) + "\n\n")
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "ID\tTOOL\tMODE\tEXPECTED\tVIOLATES\tKIND\tCLAIM")
	for _, c := range l.GetCheck() {
		expected, violates, kind := expectation(c.GetExpect())
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c.GetId(),
			strings.TrimPrefix(c.GetTool().String(), "TOOL_"),
			strings.TrimPrefix(c.GetMode().String(), "MODE_"),
			expected, violates, kind, oneLine(c.GetClaim()))
	}
	if err := table.Flush(); err != nil {
		return fmt.Errorf("laying out the listing: %w", err)
	}
	if _, err := w.Write(out.Bytes()); err != nil {
		return fmt.Errorf("writing the listing: %w", err)
	}
	return nil
}

func statusLine(l *modelv0.CheckListing) string {
	switch l.GetStatus() {
	case modelv0.ModelStatus_MODEL_STATUS_HELD:
		return l.GetModel() + " is a held model: a candidate, so every result of its checks is held and none is evidence."
	case modelv0.ModelStatus_MODEL_STATUS_ACTIVE:
		return l.GetModel() + " is an active model: the results of its checks are evidence."
	}
	return l.GetModel() + " has the status " + l.GetStatus().String() + "."
}

func expectation(e *modelv0.ExpectedOutcome) (expected, violates, kind string) {
	v := e.GetViolation()
	if v == nil {
		return strings.TrimPrefix(e.GetHolding().String(), "HOLDING_CLASS_"), absent, absent
	}
	violates = v.GetViolates()
	if violates == "" {
		violates = absent
	}
	return strings.TrimPrefix(v.GetClass().String(), "VIOLATION_CLASS_"), violates, strings.TrimPrefix(v.GetKind().String(), "KIND_")
}

// oneLine keeps a check on one line whatever whitespace its claim holds.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// WriteJSON writes the listing in the stable layout every file a program
// writes has (D-057).
func WriteJSON(w io.Writer, l *modelv0.CheckListing) error {
	data, err := protojson.Marshal(l)
	if err != nil {
		return fmt.Errorf("encoding the listing: %w", err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, data, "", "  "); err != nil {
		return fmt.Errorf("laying out the listing: %w", err)
	}
	out.WriteByte('\n')
	if _, err := w.Write(out.Bytes()); err != nil {
		return fmt.Errorf("writing the listing: %w", err)
	}
	return nil
}
