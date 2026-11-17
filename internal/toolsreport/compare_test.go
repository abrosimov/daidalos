package toolsreport

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
)

// The two files are `tools --json` outputs: amd64 as the image printed it,
// arm64 the same with the platform and the digests of the JDK and tlapm that a
// per-platform build has.
func reportFile(t *testing.T, name string) *toolsv0.ToolsReport {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	var report toolsv0.ToolsReport
	require.NoError(t, protojson.Unmarshal(data, &report))
	return &report
}

// ariadne-kadmou[platform-reports-agree|tests|kadmos://oikos/invariants/2026/10/INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions.md#Statement]
func TestTheReportsOfBothPlatformsOfOneVersionListTheSameVersions(t *testing.T) {
	amd64Report, arm64Report := reportFile(t, "tools-linux-amd64.json"), reportFile(t, "tools-linux-arm64.json")
	require.NotEqual(t, amd64Report.GetTool()[4].GetSha256(), arm64Report.GetTool()[4].GetSha256(), "the JDK has a digest per platform")

	require.Empty(t, PlatformDifferences(amd64Report, arm64Report))
}

func TestPlatformDifferencesNameEveryVersionThePlatformsDisagreeOn(t *testing.T) {
	tests := []struct {
		name   string
		change func(arm64 *toolsv0.ToolsReport)
		want   []string
	}{
		{
			name:   "a back end of another version",
			change: func(r *toolsv0.ToolsReport) { r.GetTool()[2].GetComponent()[0].Version = "4.13.0" },
			want:   []string{`tool "tlapm" component "z3" version: "4.8.9" on linux/amd64, "4.13.0" on linux/arm64`},
		},
		{
			name: "a tool built from another commit",
			change: func(r *toolsv0.ToolsReport) {
				r.GetTool()[2].GetBuild().Commit = "1111111111111111111111111111111111111111"
			},
			want: []string{`tool "tlapm" build commit: "bf665f4d162c1ae5010ca878578cd50a810ec205" on linux/amd64, ` +
				`"1111111111111111111111111111111111111111" on linux/arm64`},
		},
		{
			name:   "a tool missing",
			change: func(r *toolsv0.ToolsReport) { r.Tool = r.GetTool()[:4] },
			want: []string{`tools: "tla2tools, apalache, tlapm, community-modules, jdk" on linux/amd64, ` +
				`"tla2tools, apalache, tlapm, community-modules" on linux/arm64`},
		},
		{
			name:   "another image version",
			change: func(r *toolsv0.ToolsReport) { r.ImageVersion = "0.1.0" },
			want:   []string{`image version: "0.1.0-dev" on linux/amd64, "0.1.0" on linux/arm64`},
		},
		{
			name:   "a library of another version",
			change: func(r *toolsv0.ToolsReport) { r.GetLibrary()[1].Version = "202501010000" },
			want: []string{`libraries: "standard-modules (pin tla2tools 2026.11.15.002146, 21 modules), community-modules (pin community-modules 202610262215, 34 modules), ` +
				`apalache (pin apalache 0.62.4, 14 modules), tlaps (pin tlapm 1.6.0-pre, 11 modules)" on linux/amd64, ` +
				`"standard-modules (pin tla2tools 2026.11.15.002146, 21 modules), community-modules (pin community-modules 202501010000, 34 modules), ` +
				`apalache (pin apalache 0.62.4, 14 modules), tlaps (pin tlapm 1.6.0-pre, 11 modules)" on linux/arm64`},
		},
		{
			name:   "an artefact without a digest",
			change: func(r *toolsv0.ToolsReport) { r.GetTool()[4].Sha256 = "" },
			want:   []string{`tool "jdk" has no sha256 on linux/arm64`},
		},
		{
			name:   "the same platform twice",
			change: func(r *toolsv0.ToolsReport) { r.Platform = pinsv0.Platform_PLATFORM_LINUX_AMD64 },
			want:   []string{"both reports are of linux/amd64"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arm64Report := reportFile(t, "tools-linux-arm64.json")
			tt.change(arm64Report)

			require.Equal(t, tt.want, PlatformDifferences(reportFile(t, "tools-linux-amd64.json"), arm64Report))
		})
	}
}
