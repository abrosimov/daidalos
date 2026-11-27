package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/listing"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
	"github.com/abrosimov/daidalos/internal/validation"
)

func conformanceManifest(t *testing.T) *modelv0.Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", "model", "v0", "testdata", "conformance.jsonc"))
	require.NoError(t, err)
	std, err := hujson.Standardize(data)
	require.NoError(t, err)
	var m modelv0.Manifest
	require.NoError(t, protojson.Unmarshal(std, &m))
	return &m
}

func validModel(m *modelv0.Manifest) validateDirectory {
	return func() (*modelv0.Manifest, []validation.Finding, error) { return m, nil, nil }
}

func listedIDs(t *testing.T, stdout string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	require.GreaterOrEqual(t, len(lines), 3, stdout)
	var ids []string
	for _, line := range lines[3:] {
		id, _, _ := strings.Cut(line, " ")
		ids = append(ids, id)
	}
	return ids
}

// The model's name is the working directory's name (D-070); the tests
// name it as the conformance sample's unit would be named.
func init() { workingModelName = func() string { return "Counter" } }

func TestListWritesEveryCheckOfTheValidModelAsText(t *testing.T) {
	m := conformanceManifest(t)
	l, err := listing.Of("Counter", m, nil)
	require.NoError(t, err)
	var want bytes.Buffer
	require.NoError(t, listing.WriteText(&want, l))

	code, stdout, stderr := runValidating(validModel(m), "list")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, want.String(), stdout)
	require.Empty(t, stderr)
}

func TestListWithPatternsWritesOnlyTheChecksTheyMatch(t *testing.T) {
	code, stdout, stderr := runValidating(validModel(conformanceManifest(t)), "list", "counter.mutex*", "counter.proof")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, []string{"counter.mutex", "counter.mutex.no-lock", "counter.proof"}, listedIDs(t, stdout))
}

func TestListWithTheJSONFlagWritesTheListingAsProtobufJSON(t *testing.T) {
	m := conformanceManifest(t)
	want, err := listing.Of("Counter", m, nil)
	require.NoError(t, err)

	code, stdout, stderr := runValidating(validModel(m), "list", "--json")

	require.Equal(t, 0, code, stderr)
	var got modelv0.CheckListing
	require.NoError(t, protojson.Unmarshal([]byte(stdout), &got))
	require.True(t, proto.Equal(want, &got), stdout)
}

func TestListOfAnInvalidModelReportsItsFindingsAndExitsWithTheInvalidManifestCode(t *testing.T) {
	findings := []validation.Finding{{Rule: "R7", File: "manifest.txtpb", Field: "check[a].expect.violation.violates", Message: "names no property"}}

	code, stdout, stderr := runValidating(func() (*modelv0.Manifest, []validation.Finding, error) { return nil, findings, nil }, "list")

	require.Equal(t, int(execution.ExitInvalidManifest), code)
	require.Equal(t, "manifest.txtpb: R7 check[a].expect.violation.violates: names no property\n", stdout)
	require.Equal(t, "daidalos: error: manifest.txtpb is invalid: 1 finding\n", stderr)
}

func TestListWithAPatternMatchingNoCheckExitsWithTheUsageCodeAndListsNothing(t *testing.T) {
	code, stdout, stderr := runValidating(validModel(conformanceManifest(t)), "list", "counter.mutex", "counter.mutx*")

	require.Equal(t, int(execution.ExitUsage), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: the pattern counter.mutx* matches no check of the manifest\n", stderr)
}

func TestListRefusesAMalformedPatternWithTheUsageCodeBeforeReadingTheModel(t *testing.T) {
	read := false
	validate := func() (*modelv0.Manifest, []validation.Finding, error) {
		read = true
		return conformanceManifest(t), nil, nil
	}

	code, stdout, stderr := runValidating(validate, "list", "counter/mutex")

	require.Equal(t, int(execution.ExitUsage), code)
	require.Contains(t, stdout, "list [<pattern> ...]")
	require.Contains(t, stderr, `daidalos: error: [<pattern> ...]: "counter/mutex" is not a check id pattern`)
	require.False(t, read)
}

func TestListThatCannotReadTheModelExitsWithTheRunFailedCode(t *testing.T) {
	unreadable := errors.New("reading manifest.txtpb: permission denied")

	code, stdout, stderr := runValidating(func() (*modelv0.Manifest, []validation.Finding, error) { return nil, nil, unreadable }, "list")

	require.Equal(t, int(execution.ExitRunFailed), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: "+unreadable.Error()+"\n", stderr)
}
