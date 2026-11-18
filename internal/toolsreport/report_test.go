package toolsreport

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/registry"
)

const amd64 = pinsv0.Platform_PLATFORM_LINUX_AMD64

var toolchain = filepath.Join("..", "..", "toolchain")

func committedFiles(t *testing.T) (*pinsv0.PinSet, *registryv0.LibraryRegistry) {
	t.Helper()
	set, err := pins.Load(filepath.Join(toolchain, layout.PinsFile))
	require.NoError(t, err)
	reg, err := registry.Load(filepath.Join(toolchain, layout.RegistryFile))
	require.NoError(t, err)
	return set, reg
}

func imageReport(t *testing.T) *toolsv0.ToolsReport {
	t.Helper()
	set, reg := committedFiles(t)
	report, err := build(layout.Root, set, reg, amd64, "0.1.0-dev")
	require.NoError(t, err)
	return report
}

// ariadne-kadmou[tools-report-entries-carry-a-sha256|tests|kadmos://oikos/invariants/2026/10/INV-00008-every-external-artefact-matches-its-pinned-sha256.md]
func TestNoEntryOfTheReportLacksTheSha256ItsPinGivesThePlatform(t *testing.T) {
	set, _ := committedFiles(t)

	report := imageReport(t)

	require.Len(t, report.GetTool(), len(set.GetPin()))
	for i, tool := range report.GetTool() {
		pin := set.GetPin()[i]
		artefact, err := pins.ArtefactFor(pin, amd64)
		require.NoError(t, err)
		require.Equal(t, pin.GetName(), tool.GetName())
		require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{64}$`), tool.GetSha256(), tool.GetName())
		require.Equal(t, artefact.GetSha256(), tool.GetSha256(), tool.GetName())
	}
}

func TestAPinWithNoArtefactForThePlatformIsRefusedRatherThanReportedWithoutASha256(t *testing.T) {
	set, reg := committedFiles(t)

	_, err := build(layout.Root, set, reg, pinsv0.Platform_PLATFORM_LINUX_ARM64, "0.1.0-dev")

	require.ErrorContains(t, err, `pin "tla2tools" has no artefact for linux/arm64`)
}

func TestEveryToolCarriesItsPinsVersionBuildBannerAndComponents(t *testing.T) {
	set, _ := committedFiles(t)

	report := imageReport(t)

	require.Equal(t, "0.1.0-dev", report.GetImageVersion())
	require.Equal(t, amd64, report.GetPlatform())
	for i, tool := range report.GetTool() {
		pin := set.GetPin()[i]
		require.Equal(t, pin.GetVersion(), tool.GetVersion())
		require.Equal(t, pin.GetBuild().GetCommit(), tool.GetBuild().GetCommit())
		require.Equal(t, pin.GetBanner(), tool.GetBanner())
		require.NotEmpty(t, tool.GetBanner(), "pin %q records no banner", pin.GetName())
		require.Len(t, tool.GetComponent(), len(pin.GetComponent()))
	}
}

func TestEveryLibraryOfTheRegistryIsListedWithItsPinsVersionAndModuleCount(t *testing.T) {
	set, reg := committedFiles(t)

	report := imageReport(t)

	require.Len(t, report.GetLibrary(), len(reg.GetLibrary()))
	for i, lib := range report.GetLibrary() {
		want := reg.GetLibrary()[i]
		pin, err := pins.Find(set, want.GetPin())
		require.NoError(t, err)
		require.Equal(t, want.GetName(), lib.GetName())
		require.Equal(t, pin.GetVersion(), lib.GetVersion())
		require.Equal(t, uint32(len(want.GetModule())), lib.GetModuleCount())
	}
}

// ariadne-kadmou[reported-defaults-are-the-added-ones|tests|kadmos://oikos/invariants/2026/10/INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give.md#Statement]
func TestTheReportedDefaultsOfEveryVerifierAreThoseTheEntrypointAddsToARunWithNoOptionOfTheCallers(t *testing.T) {
	image := execution.Image{
		Java:             "/opt/daidalos/jdk/home/bin/java",
		Tla2tools:        "/opt/daidalos/tla2tools/tla2tools.jar",
		CommunityModules: "/opt/daidalos/community-modules/CommunityModules-deps.jar",
		ApalacheLauncher: "/opt/daidalos/apalache/home/bin/apalache-mc",
		ApalacheConfig:   "/opt/daidalos/apalache-empty-config.json",
		Tlapm:            "/opt/daidalos/tlapm/home/bin/tlapm",
		LibraryPath: map[execution.Verifier]string{
			execution.SANY: "/opt/daidalos/library-path/sany",
			execution.TLC:  "/opt/daidalos/library-path/tlc",
		},
	}

	report := imageReport(t)

	require.Len(t, report.GetVerifierDefaults(), len(execution.Verifiers))
	for i, v := range execution.Verifiers {
		inv, err := execution.Build(execution.Request{
			Verifier: v,
			Getenv:   func(string) string { return "" },
			Image:    image,
			Scratch:  execution.ReportedScratch,
		})
		require.NoError(t, err)
		reported := report.GetVerifierDefaults()[i]
		require.Equal(t, "VERIFIER_"+strings.ToUpper(string(v)), reported.GetVerifier().String())
		require.Len(t, reported.GetInjected(), len(inv.Injected), v)
		for j, want := range inv.Injected {
			got := reported.GetInjected()[j]
			require.Equal(t, want, execution.InjectedDefault{Option: got.GetOption(), Value: got.GetValue(), Reason: got.GetReason()}, v)
		}
	}
}

func TestTheReportIsTheSameOnEveryRunOfTheSameImage(t *testing.T) {
	var first, second bytes.Buffer

	require.NoError(t, WriteJSON(&first, imageReport(t)))
	require.NoError(t, WriteJSON(&second, imageReport(t)))

	require.Equal(t, first.String(), second.String())
	require.NotContains(t, first.String(), "/.build/", "no run's own scratch directory is named")
}

func TestTheJSONFormIsLaidOutAsTheConformanceExampleOfTheSchema(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", "tools", "v0", "testdata", "conformance.json"))
	require.NoError(t, err)
	var report toolsv0.ToolsReport
	require.NoError(t, protojson.UnmarshalOptions{}.Unmarshal(example, &report))
	var out bytes.Buffer

	require.NoError(t, WriteJSON(&out, &report))

	require.Equal(t, string(example), out.String())
}

func TestTheTextFormRendersEveryFieldTheJSONFormCarries(t *testing.T) {
	report := imageReport(t)
	var out bytes.Buffer

	require.NoError(t, WriteText(&out, report))

	text := out.String()
	require.Contains(t, text, "version    0.1.0-dev\n")
	require.Contains(t, text, "platform   linux/amd64\n")
	for _, tool := range report.GetTool() {
		require.Contains(t, text, "\n  "+tool.GetName()+"\n")
		require.Contains(t, text, "version    "+tool.GetVersion()+"\n")
		require.Contains(t, text, "sha256     "+tool.GetSha256()+"\n")
		require.Contains(t, text, "banner     "+tool.GetBanner()+"\n")
		require.Contains(t, text, "build      "+tool.GetBuild().GetBuildId()+"\n")
		require.Contains(t, text, "repository "+tool.GetBuild().GetRepository()+"\n")
		for _, c := range tool.GetComponent() {
			require.Contains(t, text, "component "+c.GetName()+"\n")
			require.Contains(t, text, "path       "+c.GetPath()+"\n")
		}
	}
	for _, lib := range report.GetLibrary() {
		require.Contains(t, text, lib.GetName()+": ")
	}
	for _, d := range report.GetVerifierDefaults() {
		for _, injected := range d.GetInjected() {
			require.Contains(t, text, strings.TrimSpace(injected.GetOption()+" "+injected.GetValue())+"\n")
			require.Contains(t, text, "      "+injected.GetReason()+"\n")
		}
	}
}
