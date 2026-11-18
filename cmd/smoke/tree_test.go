package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGitStatusEntriesAreReadFromThePorcelainFormat(t *testing.T) {
	out := "!! .build/\x00?? notes.md\x00 M Counter.cfg\x00R  New.tla\x00Old.tla\x00!! .tlacache/Counter_proof.tlaps/fingerprints\x00"

	changes, err := parseGitStatus(out)

	require.NoError(t, err)
	require.Equal(t, []change{
		{status: "!!", path: ".build/"},
		{status: "??", path: "notes.md"},
		{status: " M", path: "Counter.cfg"},
		{status: "R ", path: "New.tla"},
		{status: "!!", path: ".tlacache/Counter_proof.tlaps/fingerprints"},
	}, changes)
}

func TestACleanTreeHasNoGitStatusEntry(t *testing.T) {
	changes, err := parseGitStatus("")

	require.NoError(t, err)
	require.Empty(t, changes)
}

func TestGitStatusOutsideItsFormatIsRefused(t *testing.T) {
	_, err := parseGitStatus("fatal: not a git repository\x00")

	require.ErrorContains(t, err, "not an entry of its porcelain format")
}

func TestChangesUnderBuildPassTheTlapmCacheIsTheExceptionAndAnyOtherFails(t *testing.T) {
	changes := []change{
		{status: "!!", path: ".build/"},
		{status: "!!", path: ".build/run-record.json"},
		{status: "!!", path: ".tlacache/Counter_proof.tlaps/fingerprints"},
		{status: "??", path: "states/1/x.st"},
		{status: " M", path: "Counter.tla"},
		{status: "??", path: ".buildx"},
	}

	o := assessTree("1001:1001", nil, changes)

	require.Equal(t, []string{"!! .tlacache/Counter_proof.tlaps/fingerprints"}, o.PassThroughExceptions)
	require.Equal(t, []string{"?? states/1/x.st", " M Counter.tla", "?? .buildx"}, o.ChangesOutsideScratch)
}

func TestEveryEntryNotOwnedByTheDirectorysOwnerIsListed(t *testing.T) {
	entries := []entry{
		{owner: "1234:1234", path: "."},
		{owner: "1234:1234", path: "Counter.tla"},
		{owner: "0:0", path: ".build/home"},
		{owner: "1234:0", path: ".build/tmp"},
	}

	o := assessTree("1234:1234", entries, nil)

	require.Equal(t, 4, o.Entries)
	require.Equal(t, map[string]int{"1234:1234": 2, "0:0": 1, "1234:0": 1}, o.EntriesByOwner)
	require.Equal(t, []string{"0:0 .build/home", "1234:0 .build/tmp"}, o.NotOwnedByOwner)
	require.Empty(t, o.ChangesOutsideScratch)
}

func TestAVolumeListingGivesOwnersAndTheContentOutsideBuild(t *testing.T) {
	listing := "1234:1234 d \n1234:1234 f Counter.tla\n1234:1234 d .build\n0:0 f .build/run-record.json\n1234:1234 d counterexamples\n"
	sums := "abc  /model/Counter.tla\n"

	entries, contents, err := parseFindListing(listing, sums)

	require.NoError(t, err)
	require.Equal(t, []entry{
		{owner: "1234:1234", path: "."},
		{owner: "1234:1234", path: "Counter.tla"},
		{owner: "1234:1234", path: ".build"},
		{owner: "0:0", path: ".build/run-record.json"},
		{owner: "1234:1234", path: "counterexamples"},
	}, entries)
	require.Equal(t, map[string]string{"Counter.tla": "f abc", "counterexamples": "d"}, contents)
}

func TestAVolumeListingInAnotherFormIsRefused(t *testing.T) {
	_, _, err := parseFindListing("Counter.tla\n", "")

	require.ErrorContains(t, err, `find printed "Counter.tla\n"`)
}

func TestContentChangesAreAddedChangedAndRemovedPathsInPathOrder(t *testing.T) {
	before := map[string]string{"Counter.tla": "f abc", "Counter.cfg": "f def", "counterexamples": "d"}
	after := map[string]string{"Counter.tla": "f abd", "counterexamples": "d", "states": "d"}

	changes := contentChanges(before, after)

	require.Equal(t, []change{
		{status: "removed", path: "Counter.cfg"},
		{status: "changed", path: "Counter.tla"},
		{status: "added", path: "states"},
	}, changes)
}

func TestAutoBindsOnLinuxAndUsesAVolumeElsewhere(t *testing.T) {
	require.Equal(t, modeBind, chooseMode(modeAuto, "linux"))
	require.Equal(t, modeVolume, chooseMode(modeAuto, "darwin"))
	require.Equal(t, modeVolume, chooseMode(modeVolume, "linux"))
	require.Equal(t, modeBind, chooseMode(modeBind, "darwin"))
}
