package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/modeltemplate"
)

func fakeCopy(written []string, err error) (copyTemplate, *[]string) {
	var targets []string
	return func(dir string) ([]string, error) {
		targets = append(targets, dir)
		return written, err
	}, &targets
}

func TestTemplateCopiesIntoTheWorkingDirectoryAndPrintsTheFilesWritten(t *testing.T) {
	copyTo, targets := fakeCopy([]string{".gitignore", "Counter.tla"}, nil)

	code, stdout, stderr := runTemplate(copyTo, "template")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, ".gitignore\nCounter.tla\n", stdout)
	require.Empty(t, stderr)
	require.Equal(t, []string{"."}, *targets)
}

func TestTemplateCopiesIntoTheDirectoryGiven(t *testing.T) {
	copyTo, targets := fakeCopy(nil, nil)

	code, _, stderr := runTemplate(copyTo, "template", "models/counter")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, []string{"models/counter"}, *targets)
}

func TestTemplateRefusingAnOccupiedTargetExitsWithTheCopyRefusedCode(t *testing.T) {
	refusal := &modeltemplate.OccupiedError{Target: "/model", Paths: []string{"Counter.tla"}}
	copyTo, _ := fakeCopy(nil, refusal)

	code, stdout, stderr := runTemplate(copyTo, "template")

	require.Equal(t, int(execution.ExitCopyRefused), code)
	require.Empty(t, stdout)
	require.Equal(t, "daidalos: error: "+refusal.Error()+"\n", stderr)
}

func TestTemplateThatCannotCopyExitsWithTheRunFailedCode(t *testing.T) {
	copyTo, _ := fakeCopy(nil, errors.New("creating Counter.tla in /model: permission denied"))

	code, _, stderr := runTemplate(copyTo, "template")

	require.Equal(t, int(execution.ExitRunFailed), code)
	require.Equal(t, "daidalos: error: creating Counter.tla in /model: permission denied\n", stderr)
}

func TestTemplateRefusesASecondDirectoryWithTheUsageCode(t *testing.T) {
	copyTo, targets := fakeCopy(nil, nil)

	code, _, stderr := runTemplate(copyTo, "template", "a", "b")

	require.Equal(t, int(execution.ExitUsage), code)
	require.Contains(t, stderr, "daidalos: error: unexpected argument b")
	require.Empty(t, *targets)
}

func TestATargetLiesInsideTheMountOnlyAtOrBelowIt(t *testing.T) {
	mount := filepath.FromSlash("/model")

	require.True(t, inside(mount, mount))
	require.True(t, inside(mount, filepath.FromSlash("/model/counter")))
	require.True(t, inside(mount, filepath.FromSlash("/model/..counter")))
	require.False(t, inside(mount, filepath.FromSlash("/")))
	require.False(t, inside(mount, filepath.FromSlash("/models")))
	require.False(t, inside(mount, filepath.FromSlash("/tmp/counter")))
}
