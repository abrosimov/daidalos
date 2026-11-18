package supply

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

// PublishedImage is where the release workflow publishes the image (D-026, D-050).
const PublishedImage = "ghcr.io/abrosimov/daidalos"

var (
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)
	digestPattern  = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

var indexMediaTypes = []string{
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
}

// Release is what the release notes of one version are generated from: the
// multi-platform index as the registry will serve it, byte for byte, and the
// smoke results of every platform it names.
type Release struct {
	Version  string
	Revision string
	Index    []byte
	Smoke    []smokeresults.Results
	// Required when the index names more than one platform (SC-00045).
	Comparison *smokeresults.PlatformComparison
}

type imageIndex struct {
	MediaType string `json:"mediaType"`
	Manifests []struct {
		Digest   string `json:"digest"`
		Platform struct {
			OS           string `json:"os"`
			Architecture string `json:"architecture"`
		} `json:"platform"`
	} `json:"manifests"`
}

type platformImage struct {
	platform pinsv0.Platform
	digest   string
	smoke    *smokeresults.Results
}

// ReleaseNotes renders the Markdown notes of a release. It refuses a release
// whose smoke suite did not succeed on every platform of the index, or a pin
// without an artefact for one of them, so that no notes describe an image the
// pipeline did not build and test.
func ReleaseNotes(set *pinsv0.PinSet, r Release) (string, error) {
	if !versionPattern.MatchString(r.Version) {
		return "", fmt.Errorf("the version %q is not a semantic version", r.Version)
	}
	if !commitPattern.MatchString(r.Revision) {
		return "", fmt.Errorf("the revision %q is not a full 40-character lowercase hex commit", r.Revision)
	}
	images, err := indexImages(r.Index)
	if err != nil {
		return "", err
	}
	if err := attachSmoke(images, r.Smoke); err != nil {
		return "", err
	}
	if len(images) > 1 {
		if err := checkComparison(r.Comparison, images); err != nil {
			return "", err
		}
	}
	n := notes{set: set, release: r, images: images, digest: indexDigest(r.Index)}
	return n.render()
}

func indexDigest(index []byte) string {
	sum := sha256.Sum256(index)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func indexImages(index []byte) ([]*platformImage, error) {
	var idx imageIndex
	if err := json.Unmarshal(index, &idx); err != nil {
		return nil, fmt.Errorf("reading the multi-platform index: %w", err)
	}
	if !slices.Contains(indexMediaTypes, idx.MediaType) {
		return nil, fmt.Errorf("the multi-platform index has media type %q, not one of %s", idx.MediaType, strings.Join(indexMediaTypes, ", "))
	}
	var images []*platformImage
	for _, m := range idx.Manifests {
		name := m.Platform.OS + "/" + m.Platform.Architecture
		platform, err := pins.ParsePlatform(name)
		if err != nil {
			return nil, fmt.Errorf("the multi-platform index names a manifest for %s, which the image is not built for", name)
		}
		if slices.ContainsFunc(images, func(i *platformImage) bool { return i.platform == platform }) {
			return nil, fmt.Errorf("the multi-platform index names two manifests for %s", name)
		}
		if !digestPattern.MatchString(m.Digest) {
			return nil, fmt.Errorf("the multi-platform index names %s by digest %q, not sha256:<64 lowercase hex digits>", name, m.Digest)
		}
		images = append(images, &platformImage{platform: platform, digest: m.Digest})
	}
	if len(images) == 0 {
		return nil, errors.New("the multi-platform index names no manifest")
	}
	slices.SortFunc(images, func(a, b *platformImage) int { return cmp.Compare(a.platform, b.platform) })
	return images, nil
}

func attachSmoke(images []*platformImage, smoke []smokeresults.Results) error {
	for i := range smoke {
		s := &smoke[i]
		platform, err := pins.ParsePlatform(s.Platform)
		if err != nil {
			return fmt.Errorf("smoke results of image %s: %w", s.Image, err)
		}
		idx := slices.IndexFunc(images, func(i *platformImage) bool { return i.platform == platform })
		if idx < 0 {
			return fmt.Errorf("smoke results are given for %s, which the multi-platform index does not name", s.Platform)
		}
		if images[idx].smoke != nil {
			return fmt.Errorf("two smoke results are given for %s", s.Platform)
		}
		if !s.Succeeded {
			return fmt.Errorf("the smoke suite of %s did not succeed, so it has no release: %s", s.Platform, strings.Join(s.Problems, "; "))
		}
		images[idx].smoke = s
	}
	for _, img := range images {
		if img.smoke == nil {
			return fmt.Errorf("no smoke results are given for %s", pins.PlatformName(img.platform))
		}
	}
	return nil
}

// checkComparison requires the comparison to be of the records the smoke
// results describe, and to have found them identical but for the platform.
func checkComparison(c *smokeresults.PlatformComparison, images []*platformImage) error {
	if c == nil {
		return errors.New("no comparison of the two platforms' run records is given (SC-00045)")
	}
	if !c.IdenticalExceptPlatform {
		return fmt.Errorf("the two platforms' run records differ in more than the platform field (SC-00045): %s", strings.Join(c.Differences, "; "))
	}
	compared := map[pinsv0.Platform]string{
		pinsv0.Platform_PLATFORM_LINUX_AMD64: c.AMD64RecordSHA256,
		pinsv0.Platform_PLATFORM_LINUX_ARM64: c.ARM64RecordSHA256,
	}
	for _, img := range images {
		if got := compared[img.platform]; got != img.smoke.Template.RecordSHA256 {
			return fmt.Errorf("the comparison is of the %s record %q, but its smoke results describe the record %q", pins.PlatformName(img.platform), got, img.smoke.Template.RecordSHA256)
		}
	}
	return nil
}

type notes struct {
	set     *pinsv0.PinSet
	release Release
	images  []*platformImage
	digest  string
	b       strings.Builder
}

func (n *notes) line(format string, a ...any) {
	fmt.Fprintf(&n.b, format+"\n", a...)
}

func (n *notes) row(cells ...string) {
	n.line("| %s |", strings.Join(cells, " | "))
}

func (n *notes) header(cells ...string) {
	n.row(cells...)
	n.row(slices.Repeat([]string{"---"}, len(cells))...)
}

func (n *notes) render() (string, error) {
	v, rev := n.release.Version, n.release.Revision
	n.line("## Pull")
	n.line("")
	n.line("```sh")
	n.line("docker pull %s:%s", PublishedImage, v)
	n.line("```")
	n.line("")
	n.line("The tag `%s` is never moved: it names the multi-platform digest below for as long as it exists, and a new pin or a rebuild is a new version. To pull these exact bytes:", v)
	n.line("")
	n.line("```sh")
	n.line("docker pull %s@%s", PublishedImage, n.digest)
	n.line("```")
	n.line("")

	n.line("## Image")
	n.line("")
	n.header("Image", "Digest")
	n.row("multi-platform", code(n.digest))
	for _, img := range n.images {
		n.row(pins.PlatformName(img.platform), code(img.digest))
	}
	n.line("")
	if err := n.base(rev); err != nil {
		return "", err
	}
	if err := n.pins(); err != nil {
		return "", err
	}
	n.smoke()
	return n.b.String(), nil
}

func (n *notes) base(rev string) error {
	base := n.set.GetBaseImage()
	if base == nil {
		return errors.New("the pins file names no base image")
	}
	n.line("Built from commit [`%s`](%s/commit/%s) on the base image `%s`, index %s:", rev, ImageSource, rev, cell(base.GetName()), code(base.GetIndexDigest()))
	n.line("")
	n.header("Platform", "Base image manifest")
	for _, img := range n.images {
		ref, err := pins.BaseImageFor(n.set, img.platform)
		if err != nil {
			return err
		}
		_, digest, _ := strings.Cut(ref, "@")
		n.row(pins.PlatformName(img.platform), code(digest))
	}
	n.line("")
	return nil
}

func (n *notes) pins() error {
	n.line("## Pins")
	n.line("")
	n.line("Every external artefact of the image, as `toolchain/pins.txtpb` pins it at that commit. The build verified each against its sha256; the mirror serves the same bytes when upstream no longer does.")
	n.line("")
	n.header("Pin", "Version", "Build", "Commit", "Platform", "sha256", "Mirror")
	for _, pin := range n.set.GetPin() {
		for _, img := range n.images {
			a, err := pins.ArtefactFor(pin, img.platform)
			if err != nil {
				return fmt.Errorf("listing the pins of the release: %w", err)
			}
			n.row(cell(pin.GetName()), cell(pin.GetVersion()), cell(pin.GetBuild().GetBuildId()), code(pin.GetBuild().GetCommit()),
				pins.PlatformName(img.platform), code(a.GetSha256()), cell(a.GetMirrorUrl()))
		}
	}
	n.line("")
	return nil
}

func (n *notes) smoke() {
	n.line("## Smoke suite")
	n.line("")
	n.line("Each platform's image ran the smoke suite on a runner of its own platform, with the network disabled, before the platforms were merged.")
	n.line("")
	columns := []string{""}
	for _, img := range n.images {
		columns = append(columns, pins.PlatformName(img.platform))
	}
	n.header(columns...)
	n.smokeRow("Template validated", func(s *smokeresults.Results) string {
		return fmt.Sprintf("%.1f s", s.Template.ValidationSeconds)
	})
	n.smokeRow("Template judged run", func(s *smokeresults.Results) string {
		return fmt.Sprintf("%.1f s, %d checks", s.Template.JudgedRunSeconds, s.Template.Checks)
	})
	n.smokeRow("Both together", func(s *smokeresults.Results) string {
		return fmt.Sprintf("%.1f s on %d CPUs, budget %d s", s.Template.TotalSeconds, s.Template.CPUs, s.Template.BudgetSeconds)
	})
	n.smokeRow("Run record sha256", func(s *smokeresults.Results) string {
		return code(s.Template.RecordSHA256)
	})
	n.smokeRow("Second judged run", func(s *smokeresults.Results) string {
		if s.Template.RecordsIdentical {
			return "identical record"
		}
		return "different record " + code(s.Template.SecondRecordSHA256)
	})
	n.smokeRow("Verifiers", func(s *smokeresults.Results) string {
		return fmt.Sprintf("%d of %d as expected", passed(s.Verifiers, func(v smokeresults.VerifierCall) bool { return v.Passed }), len(s.Verifiers))
	})
	n.smokeRow("Directory owned by a non-root user", func(s *smokeresults.Results) string {
		o := s.OwnedDirectory
		if len(o.NotOwnedByOwner) == 0 {
			return fmt.Sprintf("%d entries, all owned by %s", o.Entries, cell(o.Owner))
		}
		return fmt.Sprintf("%d entries, %d not owned by %s", o.Entries, len(o.NotOwnedByOwner), cell(o.Owner))
	})
	n.smokeRow("Mutation fixtures", func(s *smokeresults.Results) string {
		return fmt.Sprintf("%d of %d judged as declared, none pass", passed(s.Mutations, func(m smokeresults.Mutation) bool { return m.Passed }), len(s.Mutations))
	})
	if len(n.images) > 1 {
		n.line("")
		n.line("The template's run records of the platforms are identical except for the platform field.")
	}
}

func (n *notes) smokeRow(label string, value func(*smokeresults.Results) string) {
	cells := []string{label}
	for _, img := range n.images {
		cells = append(cells, value(img.smoke))
	}
	n.row(cells...)
}

func passed[T any](items []T, ok func(T) bool) int {
	count := 0
	for _, item := range items {
		if ok(item) {
			count++
		}
	}
	return count
}

// cell keeps a value from the pins or the results inside its table cell.
func cell(s string) string {
	if s == "" {
		return "—"
	}
	return strings.ReplaceAll(s, "|", `\|`)
}

func code(s string) string {
	if s == "" {
		return "—"
	}
	return "`" + s + "`"
}
