package supply

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

const (
	amd64Manifest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	arm64Manifest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	commit        = "bf665f4d162c1ae5010ca878578cd50a810ec205"
)

var committedAt = time.Date(2026, time.November, 2, 10, 30, 5, 0, time.UTC)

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
	args, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0", commit, committedAt)

	require.NoError(t, err)
	require.Equal(t, []string{
		"--build-arg", "BASE_IMAGE=ubuntu:24.04@" + arm64Manifest,
		"--build-arg", "IMAGE_VERSION=0.1.0",
		"--label", "org.opencontainers.image.created=2026-11-02T10:30:05Z",
		"--label", "org.opencontainers.image.version=0.1.0",
		"--label", "org.opencontainers.image.revision=" + commit,
		"--label", "org.opencontainers.image.source=https://github.com/abrosimov/daidalos",
		"--label", "org.opencontainers.image.licenses=Apache-2.0",
		"--label", "org.opencontainers.image.base.name=ubuntu:24.04",
		"--label", "org.opencontainers.image.base.digest=" + arm64Manifest,
		"--label", "io.daidalos.tool.tla2tools.version=2026.11.15.002146",
		"--label", "io.daidalos.tool.jdk.version=25.0.5+8",
	}, args)
}

func TestBuildArgsLabelTheCreationTimeAsTheSameInstantInUTC(t *testing.T) {
	tests := []struct {
		name    string
		created time.Time
		want    string
	}{
		{name: "east of Greenwich", created: time.Date(2026, time.November, 2, 1, 30, 5, 0, time.FixedZone("", 3*3600)),
			want: "org.opencontainers.image.created=2026-11-01T22:30:05Z"},
		{name: "west of Greenwich across the new year", created: time.Date(2026, time.December, 31, 23, 59, 59, 0, time.FixedZone("", -5*3600)),
			want: "org.opencontainers.image.created=2027-01-01T04:59:59Z"},
		{name: "a half-hour offset", created: time.Date(2026, time.November, 2, 10, 30, 5, 0, time.FixedZone("", 5*3600+1800)),
			want: "org.opencontainers.image.created=2026-11-02T05:00:05Z"},
		{name: "already UTC", created: committedAt,
			want: "org.opencontainers.image.created=2026-11-02T10:30:05Z"},
		{name: "fractions of a second are dropped", created: committedAt.Add(999 * time.Millisecond),
			want: "org.opencontainers.image.created=2026-11-02T10:30:05Z"},
		{name: "the Unix epoch is a time, not an unset one", created: time.Unix(0, 0),
			want: "org.opencontainers.image.created=1970-01-01T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_AMD64, "0.1.0", commit, tt.created)

			require.NoError(t, err)
			require.Equal(t, []string{"--label", tt.want}, args[4:6])
		})
	}
}

func TestImageLabelsPutTheCreationTimeFirst(t *testing.T) {
	labels, err := ImageLabels(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_AMD64, "0.1.0", commit, committedAt)

	require.NoError(t, err)
	require.Equal(t, Label{Key: "org.opencontainers.image.created", Value: "2026-11-02T10:30:05Z"}, labels[0])
	require.Equal(t, Label{Key: "org.opencontainers.image.version", Value: "0.1.0"}, labels[1])
}

func TestTheSameInputsGiveIdenticalLabels(t *testing.T) {
	first, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0", commit, committedAt)
	require.NoError(t, err)

	again, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0", commit, committedAt)
	require.NoError(t, err)
	otherZone, err := BuildArgs(labelledSet(), pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0", commit, committedAt.In(time.FixedZone("", 9*3600)))
	require.NoError(t, err)

	require.Equal(t, first, again)
	require.Equal(t, first, otherZone, "one instant written in another zone is the same label")
}

func TestBuildArgsRefuseWhatTheyCannotLabel(t *testing.T) {
	noArm64 := labelledSet()
	noArm64.BaseImage.Manifest = noArm64.BaseImage.Manifest[:1]
	tests := []struct {
		name     string
		set      *pinsv0.PinSet
		version  string
		revision string
		created  time.Time
		want     string
	}{
		{name: "no base manifest for the platform", set: noArm64, version: "0.1.0", revision: commit, created: committedAt,
			want: "the base image ubuntu:24.04 has no manifest for linux/arm64"},
		{name: "no base image", set: &pinsv0.PinSet{}, version: "0.1.0", revision: commit, created: committedAt,
			want: "the pins file names no base image"},
		{name: "a short commit", set: labelledSet(), version: "0.1.0", revision: "bf665f4", created: committedAt,
			want: `the revision "bf665f4" is not a full 40-character lowercase hex commit`},
		{name: "no version", set: labelledSet(), version: "", revision: commit, created: committedAt,
			want: "the image version is empty"},
		{name: "no creation time", set: labelledSet(), version: "0.1.0", revision: commit,
			want: "the image creation time is not set"},
		{name: "a zero time in another zone is still unset", set: labelledSet(), version: "0.1.0", revision: commit,
			created: time.Time{}.In(time.FixedZone("", 3*3600)), want: "the image creation time is not set"},
		{name: "no version and no creation time reports the version", set: labelledSet(), version: "", revision: commit,
			want: "the image version is empty"},
		{name: "a short commit and no creation time reports the commit", set: labelledSet(), version: "0.1.0", revision: "bf665f4",
			want: `the revision "bf665f4" is not a full 40-character lowercase hex commit`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildArgs(tt.set, pinsv0.Platform_PLATFORM_LINUX_ARM64, tt.version, tt.revision, tt.created)

			require.EqualError(t, err, tt.want)
		})
	}
}

func TestShellWordsQuoteOnlyWhatAShellWouldSplit(t *testing.T) {
	got := ShellWords([]string{"--label", "io.daidalos.tool.jdk.version=25.0.5+8", "a b", "it's"})

	require.Equal(t, strings.Join([]string{"--label", "io.daidalos.tool.jdk.version=25.0.5+8", "'a b'", `'it'\''s'`}, " "), got)
}
