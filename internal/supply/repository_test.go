package supply

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

var repositoryRoot = filepath.Join("..", "..")

func repositoryPins(t *testing.T) *pinsv0.PinSet {
	t.Helper()
	set, err := pins.Load(filepath.Join(repositoryRoot, "toolchain", "pins.txtpb"))
	require.NoError(t, err)
	return set
}

func TestEveryPinAndComponentNamesALicenceTextAndEveryKeptTextIsNamed(t *testing.T) {
	set := repositoryPins(t)
	kept := filepath.Join(repositoryRoot, "toolchain", "licences")

	named := map[string]bool{}
	check := func(what string, texts []*pinsv0.LicenceText, licence string) {
		require.NotEmpty(t, texts, "%s names no licence text", what)
		require.NotEmpty(t, licence, "%s names no licence", what)
		for _, lt := range texts {
			if f := lt.GetRepositoryFile(); f != "" {
				require.FileExists(t, filepath.Join(kept, filepath.FromSlash(f)), what)
				named[f] = true
			}
		}
	}
	for _, pin := range set.GetPin() {
		check("pin "+pin.GetName(), pin.GetLicenceText(), pin.GetLicence())
		for _, c := range pin.GetComponent() {
			check("component "+pin.GetName()+"/"+c.GetName(), c.GetLicenceText(), c.GetLicence())
		}
	}

	var files []string
	require.NoError(t, filepath.WalkDir(kept, func(p string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		if !d.IsDir() {
			rel, err := filepath.Rel(kept, p)
			require.NoError(t, err)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	}))
	for _, f := range files {
		require.True(t, named[f], "toolchain/licences/%s is named by no pin or component", f)
	}
}

func TestTheTlapmPinNamesEveryBundledPartTheLicenceDirectoryMustCover(t *testing.T) {
	tlapm, err := pins.Find(repositoryPins(t), "tlapm")
	require.NoError(t, err)

	var components []string
	for _, c := range tlapm.GetComponent() {
		components = append(components, c.GetName())
	}
	for _, part := range []string{"isabelle", "polyml", "gmp", "z3", "zenon", "ls4"} {
		require.Contains(t, components, part)
	}
}

// recipeInstructions joins the Dockerfile's continuation lines and drops its
// comments.
func recipeInstructions(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "Dockerfile"))
	require.NoError(t, err)
	var instructions []string
	current := ""
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if current == "" && (trimmed == "" || strings.HasPrefix(trimmed, "#")) {
			continue
		}
		if body, continued := strings.CutSuffix(trimmed, `\`); continued {
			current += body + " "
			continue
		}
		instructions = append(instructions, current+trimmed)
		current = ""
	}
	return instructions
}

var stageName = regexp.MustCompile(`(?i)^FROM .* AS (\S+)$`)

// ariadne-kadmou[image-takes-external-bytes-from-the-pins|tests|kadmos://oikos/invariants/2026/10/INV-00008-every-external-artefact-matches-its-pinned-sha256.md#Statement]
func TestEveryExternalArtefactOfTheImageComesThroughThePins(t *testing.T) {
	set := repositoryPins(t)
	for _, platform := range []pinsv0.Platform{pinsv0.Platform_PLATFORM_LINUX_AMD64, pinsv0.Platform_PLATFORM_LINUX_ARM64} {
		_, err := pins.BaseImageFor(set, platform)
		require.NoError(t, err)
	}
	instructions := recipeInstructions(t)

	require.Contains(t, instructions, "ARG BASE_IMAGE", "the base image has no default beside the pins")
	var froms, stages []string
	finalStage := -1
	for i, ins := range instructions {
		if strings.HasPrefix(ins, "FROM ") {
			froms = append(froms, ins)
			finalStage = i
			if m := stageName.FindStringSubmatch(ins); m != nil {
				stages = append(stages, m[1])
			}
		}
		require.False(t, strings.HasPrefix(ins, "ADD "), "ADD can fetch bytes past supply: %s", ins)
		for _, fetch := range []string{"curl ", "wget ", "apt-get ", "apt ", "git clone"} {
			require.NotContains(t, ins, fetch, "only supply fetches artefacts, against the pins")
		}
	}
	require.Equal(t, "FROM ${BASE_IMAGE} AS image", froms[len(froms)-1])
	for _, from := range froms[:len(froms)-1] {
		parent := strings.Fields(from)[len(strings.Fields(from))-3]
		require.True(t, parent == "scratch" || parent == "${GO_IMAGE}" || slices.Contains(stages, parent),
			"%s builds on an image outside the pins; only the build stages may", from)
		if parent == "${GO_IMAGE}" {
			require.Contains(t, from, "--platform=$BUILDPLATFORM", "the Go image builds, and none of its files enters the image")
		}
	}
	for _, ins := range instructions[finalStage+1:] {
		if !strings.HasPrefix(ins, "COPY ") {
			continue
		}
		fields := strings.Fields(ins)
		if from, ok := strings.CutPrefix(fields[1], "--from="); ok {
			require.Contains(t, []string{"install", "entrypoint"}, from, ins)
			continue
		}
		for _, src := range fields[1 : len(fields)-1] {
			require.Contains(t, []string{"template", "LICENSE", "NOTICE"}, src, "the image takes only this repository's own files from the context: %s", ins)
		}
	}
}
