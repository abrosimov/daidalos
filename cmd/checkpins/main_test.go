package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/checkpins"
	"github.com/abrosimov/daidalos/internal/pins"
)

func runCheckpins(args ...string) (string, string, error) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), args, &out, &errOut)
	return out.String(), errOut.String(), err
}

func TestWriteWithoutOnlineIsRefusedBeforeThePinsFileIsRead(t *testing.T) {
	out, _, err := runCheckpins("-write", "-root", filepath.Join(t.TempDir(), "absent"))

	require.EqualError(t, err, "-write requires -online")
	require.Empty(t, out)
}

func TestAnOfflineCheckOfTheRepositoryNamesItsPinsAndThoseMovedByHand(t *testing.T) {
	out, errOut, err := runCheckpins("-root", filepath.Join("..", ".."))

	require.NoError(t, err)
	require.Equal(t, "checkpins: pins.env names 6 pins; moved by hand: tla2tools, tlapm, quint\n", out)
	require.Empty(t, errOut)
}

func TestAnOfflineCheckRefusesAPinsFileThatDoesNotParse(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, pins.FileName), []byte("PINS=jdk\nJDK_VERSOIN=25\n"), 0o644))

	out, _, err := runCheckpins("-root", root)

	require.ErrorIs(t, err, pins.ErrUnknownKey)
	require.Empty(t, out)
}

func TestHelpIsNoErrorAndAnUnknownFlagIs(t *testing.T) {
	_, errOut, err := runCheckpins("-h")
	require.NoError(t, err)
	require.Contains(t, errOut, "-online")

	_, _, err = runCheckpins("-colour")
	require.ErrorContains(t, err, "flag provided but not defined: -colour")
}

func TestTheReportListsRewrittenKeysAndFindingsAndFailsOnAFinding(t *testing.T) {
	var out, errOut bytes.Buffer
	result := &checkpins.Result{Pins: 5, Held: 10, ByHand: []string{"tla2tools", "tlapm"},
		Findings: []string{`JDK_SHA256_linux_arm64 is "a"; x states "b"`}, Rewritten: []string{"APALACHE_BUILD_COMMIT"}}

	err := report(&out, &errOut, result, true)

	require.ErrorIs(t, err, errStale)
	require.ErrorContains(t, err, "1 finding(s) above")
	require.Equal(t, "checkpins: rewrote APALACHE_BUILD_COMMIT\n"+
		"checkpins: pins.env names 5 pins; 10 values held to their publishers; moved by hand: tla2tools, tlapm\n", out.String())
	require.Equal(t, "checkpins: JDK_SHA256_linux_arm64 is \"a\"; x states \"b\"\n", errOut.String())
}

func TestTheReportOfACheckWithoutFindingsIsNoError(t *testing.T) {
	var out, errOut bytes.Buffer

	err := report(&out, &errOut, &checkpins.Result{Pins: 1, Held: 2}, true)

	require.NoError(t, err)
	require.Equal(t, "checkpins: pins.env names 1 pins; 2 values held to their publishers\n", out.String())
	require.Empty(t, errOut.String())
}

type failingWriter struct{}

var errClosed = errors.New("closed")

func (failingWriter) Write([]byte) (int, error) { return 0, errClosed }

func TestAReportThatCannotBeWrittenIsAnError(t *testing.T) {
	err := report(failingWriter{}, failingWriter{}, &checkpins.Result{Pins: 1}, false)

	require.ErrorIs(t, err, errClosed)
	require.ErrorContains(t, err, "writing the report")
}
