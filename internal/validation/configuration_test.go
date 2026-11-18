package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAConfigurationYieldsItsInvariantsPropertiesSymmetryAndDeadlockSetting(t *testing.T) {
	cfg, err := ParseConfiguration([]byte(`\* A comment naming INVARIANT Hidden.
(* A block comment (* nested *) naming PROPERTY Hidden. *)
SPECIFICATION Spec
CONSTANTS
    Procs = {p1, p2}
    Name = "INVARIANT NotOne"
    Limit <- [Counter] Bound
INVARIANTS TypeOK
    MutualExclusion
INVARIANT Bounded
PROPERTIES Termination Progress
SYMMETRY Perms
VIEW View
CHECK_DEADLOCK FALSE
CONSTRAINT StateBound
`))

	require.NoError(t, err)
	require.Equal(t, []string{"TypeOK", "MutualExclusion", "Bounded"}, cfg.Invariants)
	require.Equal(t, []string{"Termination", "Progress"}, cfg.Properties)
	require.Equal(t, "Perms", cfg.Symmetry)
	require.NotNil(t, cfg.CheckDeadlock)
	require.False(t, *cfg.CheckDeadlock)
}

func TestAConfigurationWithoutCheckDeadlockLeavesTheDefault(t *testing.T) {
	cfg, err := ParseConfiguration([]byte("INIT Init\nNEXT Next\nINVARIANT Inv\n"))

	require.NoError(t, err)
	require.Nil(t, cfg.CheckDeadlock)
	require.Empty(t, cfg.Symmetry)
	require.Empty(t, cfg.Properties)
}

func TestAConfigurationTLCWouldRefuseIsRefusedWithItsLine(t *testing.T) {
	tests := []struct {
		name string
		src  string
		line int
		want string
	}{
		{name: "a value before any keyword", src: "\nSpec\nINVARIANT Inv\n", line: 2, want: `"Spec" comes before any keyword`},
		{name: "a deadlock setting that is not a boolean", src: "SPECIFICATION Spec\nCHECK_DEADLOCK no\n", line: 2, want: `CHECK_DEADLOCK takes TRUE or FALSE, not "no"`},
		{name: "a deadlock setting given twice", src: "CHECK_DEADLOCK TRUE\nCHECK_DEADLOCK FALSE\n", line: 2, want: "CHECK_DEADLOCK is given twice"},
		{name: "a keyword of one name given two", src: "SPECIFICATION Spec Other\n", line: 1, want: `SPECIFICATION takes one value, and "Other" is a second`},
		{name: "a keyword of one name given none", src: "SYMMETRY\nINVARIANT Inv\n", line: 2, want: "SYMMETRY is given no value"},
		{name: "a symbol among names", src: "INVARIANT Inv, Other\n", line: 1, want: `INVARIANT takes names, not ","`},
		{name: "an unclosed comment", src: "INVARIANT Inv\n(* open\n", line: 2, want: "a comment opened here is never closed"},
		{name: "an unclosed string", src: "CONSTANT N = \"open\n", line: 1, want: "a string opened here is not closed on its line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfiguration([]byte(tt.src))

			var cfgErr *ConfigurationError
			require.ErrorAs(t, err, &cfgErr)
			require.Equal(t, tt.line, cfgErr.Line)
			require.Equal(t, tt.want, cfgErr.Message)
		})
	}
}
