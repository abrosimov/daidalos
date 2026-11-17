package supply

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

const (
	amd64Manifest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	arm64Manifest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	commit        = "bf665f4d162c1ae5010ca878578cd50a810ec205"
)

func labelledSet() *pinsv0.PinSet {
	return &pinsv0.PinSet{
		Pin: []*pinsv0.Pin{{Name: "tla2tools", Version: "2026.11.15.002146"}, {Name: "jdk", Version: "25.0.5+8"}},
		BaseImage: &pinsv0.BaseImage{Name: "ubuntu:24.04", Manifest: []*pinsv0.ImageManifest{
			{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Digest: amd64Manifest},
			{Platform: pinsv0.Platform_PLATFORM_LINUX_ARM64, Digest: arm64Manifest},
		}},
	}
}

func TestBuildArgsTakeTheBaseImageOfThePlatformAndLabelEveryPinsVersion(t *testing.T) {
	args, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0", commit)

	require.NoError(t, err)
	require.Equal(t, []string{
		"--build-arg", "BASE_IMAGE=ubuntu:24.04@" + arm64Manifest,
		"--build-arg", "IMAGE_VERSION=0.1.0",
		"--label", "org.opencontainers.image.version=0.1.0",
		"--label", "org.opencontainers.image.revision=" + commit,
		"--label", "org.opencontainers.image.source=https://github.com/abrosimov/daidalos",
		"--label", "org.opencontainers.image.licenses=Apache-2.0",
		"--label", "org.opencontainers.image.base.name=ubuntu:24.04",
		"--label", "org.opencontainers.image.base.digest=" + arm64Manifest,
		"--label", "io.daidalos.tool.tla2tools.version=2026.11.15.002146",
		"--label", "io.daidalos.tool.jdk.version=25.0.5+8",
	}, args)
	for _, a := range args {
		require.NotContains(t, a, "org.opencontainers.image.created", "no creation time, so that a rebuild carries the same labels")
	}
}

func TestBuildArgsRefuseWhatTheyCannotLabel(t *testing.T) {
	noArm64 := labelledSet()
	noArm64.BaseImage.Manifest = noArm64.BaseImage.Manifest[:1]
	tests := []struct {
		name     string
		set      *pinsv0.PinSet
		version  string
		revision string
		want     string
	}{
		{name: "no base manifest for the platform", set: noArm64, version: "0.1.0", revision: commit,
			want: "the base image ubuntu:24.04 has no manifest for linux/arm64"},
		{name: "no base image", set: &pinsv0.PinSet{}, version: "0.1.0", revision: commit,
			want: "the pins file names no base image"},
		{name: "a short commit", set: labelledSet(), version: "0.1.0", revision: "bf665f4",
			want: `the revision "bf665f4" is not a full 40-character lowercase hex commit`},
		{name: "no version", set: labelledSet(), version: "", revision: commit,
			want: "the image version is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildArgs(tt.set, pinsv0.Platform_PLATFORM_LINUX_ARM64, tt.version, tt.revision)

			require.EqualError(t, err, tt.want)
		})
	}
}

func TestShellWordsQuoteOnlyWhatAShellWouldSplit(t *testing.T) {
	got := ShellWords([]string{"--label", "io.daidalos.tool.jdk.version=25.0.5+8", "a b", "it's"})

	require.Equal(t, strings.Join([]string{"--label", "io.daidalos.tool.jdk.version=25.0.5+8", "'a b'", `'it'\''s'`}, " "), got)
}
