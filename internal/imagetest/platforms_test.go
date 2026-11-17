//go:build image

package imagetest

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/toolsreport"
)

func toolsReportOf(t *testing.T, tag, onPlatform string) *toolsv0.ToolsReport {
	t.Helper()
	out, err := docker(context.Background(), "run", "--rm", "--platform", onPlatform, "--network", "none",
		"--volume", t.TempDir()+":/model", "--workdir", "/model", tag, "tools", "--json")
	require.NoError(t, err, out)
	var report toolsv0.ToolsReport
	require.NoError(t, protojson.Unmarshal([]byte(out), &report), out)
	return &report
}

// ariadne-kadmou[both-platforms-report-the-same-versions|tests|kadmos://oikos/scenarios/2026/11/SC-00044-both-platform-images-report-the-same-tool-versions.md]
func TestBothPlatformImagesReportTheSameToolVersions(t *testing.T) {
	arm64 := os.Getenv("DAIDALOS_IMAGE_ARM64")
	if arm64 == "" {
		t.Skip("DAIDALOS_IMAGE_ARM64 names no linux/arm64 image; one builds once tlapm has a linux/arm64 artefact (WS-00023)")
	}

	amd64Report := toolsReportOf(t, image(), platform)
	arm64Report := toolsReportOf(t, arm64, "linux/arm64")

	require.Equal(t, pinsv0.Platform_PLATFORM_LINUX_AMD64, amd64Report.GetPlatform())
	require.Equal(t, pinsv0.Platform_PLATFORM_LINUX_ARM64, arm64Report.GetPlatform())
	require.Empty(t, toolsreport.PlatformDifferences(amd64Report, arm64Report))
}
