package selection

import (
	"testing"

	"github.com/stretchr/testify/require"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func checks(ids ...string) []*modelv0.Check {
	var out []*modelv0.Check
	for _, id := range ids {
		out = append(out, &modelv0.Check{Id: id})
	}
	return out
}

func idsOf(cs []*modelv0.Check) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.GetId())
	}
	return out
}

func patterns(t *testing.T, texts ...string) []Pattern {
	t.Helper()
	var out []Pattern
	for _, text := range texts {
		p, err := Parse(text)
		require.NoError(t, err)
		out = append(out, p)
	}
	return out
}

var manifestChecks = checks("counter.parse", "counter.mutex", "counter.mutex.no-lock", "counter.proof", "lock.mutex")

func TestAPatternMatchesExactlyTheIDsItsWildcardsAllow(t *testing.T) {
	tests := []struct {
		pattern string
		matches []string
		misses  []string
	}{
		{pattern: "counter.mutex", matches: []string{"counter.mutex"}, misses: []string{"counter.mutex.no-lock", "counter.mutexes", "xcounter.mutex"}},
		{pattern: "counter.mutex*", matches: []string{"counter.mutex", "counter.mutex.no-lock", "counter.mutexes"}, misses: []string{"counter.parse", "lock.mutex"}},
		{pattern: "*.mutex", matches: []string{"counter.mutex", "lock.mutex", ".mutex"}, misses: []string{"counter.mutex.no-lock"}},
		{pattern: "counter.*.no-lock", matches: []string{"counter.mutex.no-lock", "counter..no-lock"}, misses: []string{"counter.no-lock"}},
		{pattern: "*", matches: []string{"counter.parse", "a"}},
		{pattern: "Counter.Mutex", misses: []string{"counter.mutex"}},
	}
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			p, err := Parse(tt.pattern)
			require.NoError(t, err)

			for _, id := range tt.matches {
				require.True(t, p.Match(id), "%s matches %s", tt.pattern, id)
			}
			for _, id := range tt.misses {
				require.False(t, p.Match(id), "%s does not match %s", tt.pattern, id)
			}
		})
	}
}

func TestAPatternOfAnythingButIDCharactersAndWildcardsIsRefused(t *testing.T) {
	for _, text := range []string{"", "counter.mutex?", "counter/mutex", "counter mutex", "[ab]", "counter.mutex|lock", "^counter", "counter.mütex"} {
		t.Run(text, func(t *testing.T) {
			_, err := Parse(text)

			require.ErrorContains(t, err, "is not a check id pattern")
		})
	}
}

func TestAPatternReadsFromTheCommandLineThroughUnmarshalText(t *testing.T) {
	var p Pattern

	require.NoError(t, p.UnmarshalText([]byte("counter.mutex*")))
	require.Equal(t, "counter.mutex*", p.String())
	require.True(t, p.Match("counter.mutex.no-lock"))
	require.Error(t, p.UnmarshalText([]byte("counter?")))
}

func TestAPatternSelectsOnlyTheChecksItMatchesInManifestOrder(t *testing.T) {
	selected, err := Checks(manifestChecks, patterns(t, "counter.mutex*"))

	require.NoError(t, err)
	require.Equal(t, []string{"counter.mutex", "counter.mutex.no-lock"}, idsOf(selected))
}

func TestNoPatternSelectsEveryCheck(t *testing.T) {
	selected, err := Checks(manifestChecks, nil)

	require.NoError(t, err)
	require.Equal(t, idsOf(manifestChecks), idsOf(selected))
}

func TestSeveralPatternsSelectEveryCheckAnyMatchesOnceAndInManifestOrder(t *testing.T) {
	selected, err := Checks(manifestChecks, patterns(t, "lock.mutex", "counter.mutex*", "*.mutex"))

	require.NoError(t, err)
	require.Equal(t, []string{"counter.mutex", "counter.mutex.no-lock", "lock.mutex"}, idsOf(selected))
}

func TestAPatternThatMatchesNoCheckIsAnErrorNamingEveryOneThatMatchesNothing(t *testing.T) {
	_, err := Checks(manifestChecks, patterns(t, "counter.mutex", "counter.mutx*", "lock.*", "proof"))

	var unmatched *UnmatchedError
	require.ErrorAs(t, err, &unmatched)
	require.Equal(t, []string{"counter.mutx*", "proof"}, unmatched.Patterns)
	require.EqualError(t, err, "the patterns counter.mutx*, proof match no check of the manifest")
}
