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
	location := f.File
	if f.Line > 0 {
		location += ":" + strconv.Itoa(f.Line)
		if f.Column > 0 {
			location += ":" + strconv.Itoa(f.Column)
		}
	}
	subject := f.Rule
	if f.Field != "" {
		subject += " " + f.Field
	}
	return location + ": " + subject + ": " + f.Message
}

func WriteReport(w io.Writer, findings []Finding) error {
	for _, f := range findings {
		if _, err := fmt.Fprintln(w, f.String()); err != nil {
			return err
		}
	}
	return nil
}
