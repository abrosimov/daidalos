package validation

import (
	"fmt"
	"io"
	"strconv"
)

// Finding is one violated rule: the rule's id (an R-number of the model rules,
// or the invariant's id where the rules give none), the file and, inside it,
// the line or the field concerned.
type Finding struct {
	Rule    string
	File    string
	Line    int
	Column  int
	Field   string
	Message string
}

// String is the finding's line in the report:
// `<file>[:<line>[:<column>]]: <rule>[ <field>]: <message>`.
func (f Finding) String() string {
	return f.location() + ": " + f.subject() + ": " + f.Message
}

func (f Finding) location() string {
	location := f.File
	if f.Line > 0 {
		location += ":" + strconv.Itoa(f.Line)
		if f.Column > 0 {
			location += ":" + strconv.Itoa(f.Column)
		}
	}
	return location
}

func (f Finding) subject() string {
	if f.Field == "" {
		return f.Rule
	}
	return f.Rule + " " + f.Field
}

func WriteReport(w io.Writer, findings []Finding) error {
	for _, f := range findings {
		if _, err := fmt.Fprintln(w, f.String()); err != nil {
			return err
		}
	}
	return nil
}

// WriteWarnings writes one line per warning, in the form of a finding with
// `warning: ` before its rule.
func WriteWarnings(w io.Writer, warnings []Finding) error {
	for _, f := range warnings {
		if _, err := fmt.Fprintln(w, f.location()+": warning: "+f.subject()+": "+f.Message); err != nil {
			return fmt.Errorf("writing the warnings of the manifest: %w", err)
		}
	}
	return nil
}
