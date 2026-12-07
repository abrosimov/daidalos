package toolsreport

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/registry"
)

const amd64 = pins.LinuxAMD64

var toolchain = filepath.Join("..", "..", "toolchain")

func committedFiles(t *testing.T) (*pins.Set, *registryv0.LibraryRegistry) {
	t.Helper()
	set, err := pins.Load(filepath.Join("..", "..", layout.PinsFile))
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

	require.Len(t, report.GetTool(), len(set.Pins))
	for i, tool := range report.GetTool() {
		pin := set.Pins[i]
		artefact, err := pins.ArtefactFor(pin, amd64)
		require.NoError(t, err)
		require.Equal(t, pin.Name, tool.GetName())
		require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{64}$`), tool.GetSha256(), tool.GetName())
		require.Equal(t, artefact.SHA256, tool.GetSha256(), tool.GetName())
	}
}

func TestAPinWithNoArtefactForThePlatformIsRefusedRatherThanReportedWithoutASha256(t *testing.T) {
	set, reg := committedFiles(t)
	tlapm, err := pins.Find(set, "tlapm")
	require.NoError(t, err)
	tlapm.Artefacts = slices.DeleteFunc(tlapm.Artefacts, func(a pins.Artefact) bool { return a.Platform == pins.LinuxARM64 })

	_, err = build(layout.Root, set, reg, pins.LinuxARM64, "0.1.0-dev")

	require.ErrorContains(t, err, `pin "tlapm" has no artefact for linux/arm64`)
}

func TestEveryToolCarriesItsPinsVersionBuildBannerAndComponents(t *testing.T) {
	set, _ := committedFiles(t)

	report := imageReport(t)

	require.Equal(t, "0.1.0-dev", report.GetImageVersion())
	require.Equal(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, report.GetPlatform())
	for i, tool := range report.GetTool() {
		pin := set.Pins[i]
		require.Equal(t, pin.Version, tool.GetVersion())
		require.Equal(t, pin.Build.Commit, tool.GetBuild().GetCommit())
		require.Equal(t, pin.Banner, tool.GetBanner())
		require.NotEmpty(t, tool.GetBanner(), "pin %q records no banner", pin.Name)
		require.Len(t, tool.GetComponent(), len(pin.Components))
	}
}

// The pins file at the change that replaced toolchain/pins.txtpb, read by
// this package, gives the tool entries master's code read from the txtpb,
// in its JSON and in its wire form, but for the tla2tools and tlapm pins that
// change refreshed.
func TestTheToolEntriesOfThePinsFileAreThoseOfTheTxtpbItReplaced(t *testing.T) {
	dir := filepath.Join("testdata", "txtpb-equivalence")
	var fromJSON, fromWire toolsv0.ToolsReport
	data, err := os.ReadFile(filepath.Join(dir, "master-tools-report.json"))
	require.NoError(t, err)
	require.NoError(t, protojson.Unmarshal(data, &fromJSON))
	data, err = os.ReadFile(filepath.Join(dir, "master-tools-report.binpb"))
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(data, &fromWire))
	require.Empty(t, fromWire.ProtoReflect().GetUnknown())
	require.True(t, proto.Equal(&fromJSON, &fromWire), "the wire form names a field by another number than the JSON form")
	tla2tools, tlapm := fromJSON.GetTool()[0], fromJSON.GetTool()[2]
	require.Equal(t, []string{"tla2tools", "tlapm"}, []string{tla2tools.GetName(), tlapm.GetName()})
	tla2tools.Version = "2026.11.19.180144"
	tla2tools.Build.BuildId = "2026.11.19.180144"
	tla2tools.Build.PinnedOn = "2026-11-20"
	tla2tools.Sha256 = "fdffef247f563ef6edbfd44958d2a82db79e7564e07cb673262d896353fa6713"
	tla2tools.Banner = "TLC2 Version 2026.11.19.180144 (rev: bc1b506)"
	tlapm.Build.BuildId = "44365053958"
	tlapm.Build.Commit = "9a52fafb00245ace0877ec8d91c4a09a7caa8061"
	tlapm.Build.PinnedOn = "2026-11-20"
	tlapm.Sha256 = "d9c06a04eb6b1b4192d3e22d5378143d09c9801414b9ad7ff6e918d34093c1f0"
	tlapm.Banner = "9a52faf"
	rebuilt := map[string]string{
		"zenon":      "3673300ace809a4d5b57a4027ffa7dbe29a67d86d121bd738e86ff4739605791",
		"ls4":        "7f9d2f543a419eec6dcc4fe34d36eac9174c214e91d9415285f571e8a6fa1f47",
		"ptl_to_trp": "f1b3ee27e5330a999c3d9122083df875839b4d31972e977862422ead4b23063c",
	}
	for _, c := range tlapm.GetComponent() {
		if sha, ok := rebuilt[c.GetName()]; ok {
			c.Sha256 = sha
		}
	}
	set, err := pins.Load(filepath.Join("..", "pins", "testdata", "txtpb-equivalence", pins.FileName))
	require.NoError(t, err)
	got := &toolsv0.ToolsReport{Platform: toolsv0.Platform_PLATFORM_LINUX_AMD64}

	for _, pin := range set.Pins {
		entry, err := toolEntry(pin, amd64)
		require.NoError(t, err)
		got.Tool = append(got.Tool, entry)
	}

	want, err := jsonOf(&fromJSON)
	require.NoError(t, err)
	gotJSON, err := jsonOf(got)
	require.NoError(t, err)
	require.Equal(t, want, gotJSON)
}

func TestEveryPlatformOfThePinsFileIsTheReportPlatformOfTheSameNumber(t *testing.T) {
	require.Equal(t, "PLATFORM_UNSPECIFIED", toolsv0.Platform(pins.PlatformUnspecified).String())
	require.Equal(t, "PLATFORM_LINUX_AMD64", toolsv0.Platform(pins.LinuxAMD64).String())
	require.Equal(t, "PLATFORM_LINUX_ARM64", toolsv0.Platform(pins.LinuxARM64).String())
	require.Len(t, toolsv0.Platform_name, 3, "the report names a platform the pins file does not")
}

func jsonOf(report *toolsv0.ToolsReport) (string, error) {
	var out bytes.Buffer
	err := WriteJSON(&out, report)
	return out.String(), err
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
		require.Equal(t, pin.Version, lib.GetVersion())
		require.Equal(t, uint32(len(want.GetModule())), lib.GetModuleCount())
	}
}

// ariadne-kadmou[reported-defaults-are-the-added-ones|tests|kadmos://oikos/invariants/2026/10/INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give.md#Statement]
func TestTheReportedDefaultsOfEveryVerifierAreThoseTheEntrypointAddsToARunWithNoOptionOfTheCallers(t *testing.T) {
	image := execution.Image{
		Java:                  "/opt/daidalos/jdk/home/bin/java",
		Tla2tools:             "/opt/daidalos/tla2tools/tla2tools.jar",
		CommunityModules:      "/opt/daidalos/community-modules/CommunityModules-deps.jar",
		ApalacheLauncher:      "/opt/daidalos/apalache/home/bin/apalache-mc",
		ApalacheConfig:        "/opt/daidalos/apalache-empty-config.json",
		Tlapm:                 "/opt/daidalos/tlapm/home/bin/tlapm",
		Quint:                 "/opt/daidalos/quint/quint-linux-amd64",
		QuintHome:             "/opt/daidalos/quint/quint-home",
		QuintApalacheLauncher: "/opt/daidalos/quint/quint-home/apalache-dist-0.62.4/apalache/bin/apalache-mc",
		LibraryPath: map[execution.Verifier]string{
			execution.SANY: "/opt/daidalos/library-path/sany",
			execution.TLC:  "/opt/daidalos/library-path/tlc",
		},
	}

	report := imageReport(t)

	require.Len(t, report.GetVerifierDefaults(), len(execution.Verifiers))
	for i, v := range execution.Verifiers {
		inv, err := execution.Build(execution.Request{
			Verifier:   v,
			Getenv:     func(string) string { return "" },
			Image:      image,
			Scratch:    execution.ReportedScratch,
			ServerPort: execution.PortPlaceholder,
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
			if c.GetPath() != "" {
				require.Contains(t, text, "path       "+c.GetPath()+"\n")
			}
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
