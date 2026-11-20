package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

// maxListedDifferences keeps a comparison of two unrelated records readable.
const maxListedDifferences = 20

// ariadne-kadmou[smoke-template-records-differ-only-in-the-platform|tests|kadmos://oikos/scenarios/2026/11/SC-00045-the-template-records-of-both-platforms-differ-only-in-the-platform.md]

// comparePlatforms compares the template's records of the two platforms byte
// for byte with the platform field removed from both. Each record must be of
// its platform and in the stable layout, so that the comparison is of the
// bytes the judge wrote.
func comparePlatforms(amd64, arm64 []byte) (smokeresults.PlatformComparison, error) {
	c := smokeresults.PlatformComparison{
		AMD64RecordSHA256: fmt.Sprintf("%x", sha256.Sum256(amd64)),
		ARM64RecordSHA256: fmt.Sprintf("%x", sha256.Sum256(arm64)),
		Differences:       []string{},
	}
	a, err := withoutPlatform(amd64, toolsv0.Platform_PLATFORM_LINUX_AMD64)
	if err != nil {
		return c, fmt.Errorf("the linux/amd64 record: %w", err)
	}
	b, err := withoutPlatform(arm64, toolsv0.Platform_PLATFORM_LINUX_ARM64)
	if err != nil {
		return c, fmt.Errorf("the linux/arm64 record: %w", err)
	}
	c.Differences = lineDifferences(a, b)
	c.IdenticalExceptPlatform = len(c.Differences) == 0
	return c, nil
}

// withoutPlatform is the record laid out again with its platform field
// cleared, after checking that it names the platform and that its bytes are
// the stable layout of what it holds.
func withoutPlatform(data []byte, platform toolsv0.Platform) ([]byte, error) {
	var r evidencev0.RunRecord
	if err := protojson.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("reading it as a daidalos.evidence.v0.RunRecord: %w", err)
	}
	if r.GetPlatform() != platform {
		return nil, fmt.Errorf("it is the record of %s, not of %s", pins.PlatformName(pins.Platform(r.GetPlatform())), pins.PlatformName(pins.Platform(platform)))
	}
	stable, err := jsonform.Stable(&r)
	if err != nil {
		return nil, fmt.Errorf("laying it out: %w", err)
	}
	if !bytes.Equal(stable, data) {
		return nil, fmt.Errorf("it is not in the stable layout the judge writes, so its bytes cannot be compared")
	}
	r.Platform = toolsv0.Platform_PLATFORM_UNSPECIFIED
	return jsonform.Stable(&r)
}

// lineDifferences names the lines at which two layouts differ, up to
// maxListedDifferences.
func lineDifferences(a, b []byte) []string {
	if bytes.Equal(a, b) {
		return []string{}
	}
	la := strings.Split(string(a), "\n")
	lb := strings.Split(string(b), "\n")
	differences := []string{}
	for i := 0; i < max(len(la), len(lb)) && len(differences) < maxListedDifferences; i++ {
		var x, y string
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if x != y {
			differences = append(differences, fmt.Sprintf("line %d: linux/amd64 %q, linux/arm64 %q", i+1, strings.TrimSpace(x), strings.TrimSpace(y)))
		}
	}
	if len(la) != len(lb) {
		differences = append(differences, fmt.Sprintf("the linux/amd64 record has %d lines, the linux/arm64 record %d", len(la), len(lb)))
	}
	return differences
}
