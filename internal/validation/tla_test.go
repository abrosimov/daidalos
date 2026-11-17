package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// SANY's reports as the pinned SANY prints them under -error-codes.
const (
	sanyParseError = `
****** SANY2 Version 2.2 created 08 July 2020

Parsing file /model/Counter.tla
***Parse Error***
Encountered "====" at line 4, column 1 and token "+"

Residual stack trace follows:
ExtendableExpr starting at line 4, column 1.
Definition starting at line 3, column 1.
Module body starting at line 3, column 1.


Fatal errors while parsing TLA+ spec in file Counter.tla

In module Counter

Could not parse module Counter from file Counter.tla
*** Errors: 1

In module Counter

Could not parse module Counter from file Counter.tla
`
	sanySemanticError = `
****** SANY2 Version 2.2 created 08 July 2020

Parsing file /model/Sem.tla
Parsing file /model/.build/tmp/sany-4244046401/tlc-579037867704042434/Naturals.tla (jar:file:/opt/daidalos/tla2tools/tla2tools.jar!/tla2sany/StandardModules/Naturals.tla)
Semantic processing of module Naturals
Semantic processing of module Sem
Semantic errors:

*** Errors: 1

line 3, col 6 to line 3, col 6 of module Sem

Unknown operator: ` + "`Y'." + `
`
)

func TestSANYsReportBecomesOneLineOfItsErrors(t *testing.T) {
	require.Equal(t, `***Parse Error***; Encountered "====" at line 4, column 1 and token "+"; In module Counter; Could not parse module Counter from file Counter.tla`,
		sanyMessage(sanyParseError))
	require.Equal(t, "line 3, col 6 to line 3, col 6 of module Sem; Unknown operator: `Y'.", sanyMessage(sanySemanticError))
	require.Equal(t, "SANY reported no error and exited with a failure", sanyMessage("\n****** SANY2 Version 2.2 created 08 July 2020\n"))
}

func TestAModulesReferencesAreReadOutsideCommentsAndStrings(t *testing.T) {
	text := `\* EXTENDS Ignored before the header
----------------------------- MODULE Spec -----------------------------
EXTENDS Naturals,
        Sequences, \* EXTENDS CommentedOut
        Graph
(* --algorithm Spec
   EXTENDS InsideAlgorithm (* nested INSTANCE Nested *)
end algorithm; *)
Message == "INSTANCE InString \" EXTENDS Escaped"
G == INSTANCE Graph WITH Nodes <- {1}
LOCAL L == INSTANCE Lib
---- MODULE Inner ----
====
ASSUME BoundPositive == TRUE
ASSUMPTION Second == TRUE
ASSUME TRUE
=======================================================================
`
	m := scanModule([]byte(text))

	require.Equal(t, []moduleReference{
		{keyword: "EXTENDS", name: "Naturals", line: 3},
		{keyword: "EXTENDS", name: "Sequences", line: 4},
		{keyword: "EXTENDS", name: "Graph", line: 5},
		{keyword: "INSTANCE", name: "Graph", line: 10},
		{keyword: "INSTANCE", name: "Lib", line: 11},
	}, m.references)
	require.Equal(t, []string{"BoundPositive", "Second"}, m.assumptions)
	require.Equal(t, map[string]bool{"Inner": true}, m.inner)
}

func TestAFileWithoutAModuleHeaderHasNoReferences(t *testing.T) {
	m := scanModule([]byte("EXTENDS Naturals\n"))

	require.Empty(t, m.references)
}
