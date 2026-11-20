package supply

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

const (
	ImageSource   = "https://github.com/abrosimov/daidalos"
	ImageLicences = "Apache-2.0"
)

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type Label struct {
	Key   string
	Value string
}

func ToolVersionLabel(pin string) string {
	return "io.daidalos.tool." + pin + ".version"
}

// ImageLabels are the labels of the image for one platform: the OCI
// annotations, the base image it is built on and every pin's version. The
// creation time is the committer time of the revision, in UTC, so that a
// rebuild of one commit carries the same labels and the base image's own
// creation time does not show through.
func ImageLabels(set *pinsv0.PinSet, platform pinsv0.Platform, version, revision string, created time.Time) ([]Label, error) {
	if version == "" {
		return nil, errors.New("the image version is empty")
	}
	if !commitPattern.MatchString(revision) {
		return nil, fmt.Errorf("the revision %q is not a full 40-character lowercase hex commit", revision)
	}
	if created.IsZero() {
		return nil, errors.New("the image creation time is not set")
	}
	base, err := pins.BaseImageFor(set, platform)
	if err != nil {
		return nil, err
	}
	name, digest, _ := strings.Cut(base, "@")
	labels := []Label{
		{"org.opencontainers.image.created", created.UTC().Format(time.RFC3339)},
		{"org.opencontainers.image.version", version},
		{"org.opencontainers.image.revision", revision},
		{"org.opencontainers.image.source", ImageSource},
		{"org.opencontainers.image.licenses", ImageLicences},
		{"org.opencontainers.image.base.name", name},
		{"org.opencontainers.image.base.digest", digest},
	}
	for _, pin := range set.GetPin() {
		labels = append(labels, Label{ToolVersionLabel(pin.GetName()), pin.GetVersion()})
	}
	return labels, nil
}

// BuildArgs are the arguments `docker buildx build` takes from the pins for
// one platform: the base image by its digest, the image's version and its
// labels, so that the recipe names no version.
func BuildArgs(set *pinsv0.PinSet, platform pinsv0.Platform, version, revision string, created time.Time) ([]string, error) {
	base, err := pins.BaseImageFor(set, platform)
	if err != nil {
		return nil, err
	}
	labels, err := ImageLabels(set, platform, version, revision, created)
	if err != nil {
		return nil, err
	}
	args := []string{"--build-arg", "BASE_IMAGE=" + base, "--build-arg", "IMAGE_VERSION=" + version}
	for _, l := range labels {
		args = append(args, "--label", l.Key+"="+l.Value)
	}
	return args, nil
}

// ShellWords quotes each argument for a POSIX shell and joins them.
func ShellWords(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = shellQuote(a)
	}
	return strings.Join(quoted, " ")
}
