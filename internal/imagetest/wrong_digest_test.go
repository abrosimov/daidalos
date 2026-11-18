//go:build image

package imagetest

// ariadne-kadmou[wrong-digest-stops-the-build|tests|kadmos://oikos/scenarios/2026/11/SC-00002-a-wrong-digest-stops-the-image-build.md]

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

func TestAWrongDigestStopsTheImageBuild(t *testing.T) {
	root := repositoryRoot(t)
	pinsFile := filepath.Join(root, "toolchain", "pins.txtpb")
	set, err := pins.Load(pinsFile)
	require.NoError(t, err)
	// The first pin of the file: the build stops before it downloads the others.
	pin, err := pins.Find(set, "tla2tools")
	require.NoError(t, err)
	artefact, err := pins.ArtefactFor(pin, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	require.NoError(t, err)
	pinned := artefact.GetSha256()
	last := "0"
	if pinned[63] == '0' {
		last = "1"
	}
	altered := pinned[:63] + last
	artefact.Sha256 = altered

	text, err := prototext.MarshalOptions{Multiline: true}.Marshal(set)
	require.NoError(t, err)
	pinsDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(pinsDir, "pins.txtpb"), text, 0o644))
	suffix := make([]byte, 4)
	_, err = rand.Read(suffix)
	require.NoError(t, err)
	tag := "daidalos:sc-00002-" + hex.EncodeToString(suffix)

	base, err := pins.BaseImageFor(set, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	require.NoError(t, err)

	out, err := docker(context.Background(), "build", "--platform", platform, "--progress", "plain",
		"--build-arg", "BASE_IMAGE="+base, "--build-context", "pins="+pinsDir, "--tag", tag, root)

	require.Error(t, err, out)
	// tla2tools is a moving-tag build: the mirror refuses it once it holds the file, upstream until then.
	require.Regexp(t, "ArtefactRejected tla2tools "+regexp.QuoteMeta(pin.GetVersion())+" linux/amd64: ("+
		regexp.QuoteMeta(artefact.GetUrl())+"|"+regexp.QuoteMeta(artefact.GetMirrorUrl())+") has sha256 ", out)
	require.Contains(t, out, "the pin says "+altered+"; refusing it")
	_, err = docker(context.Background(), "image", "inspect", tag)
	require.Error(t, err, "no image is produced")
}
