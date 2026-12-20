//go:build image

package imagetest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/toolsreport"
)

func committedPins(t *testing.T) *pins.Set {
	t.Helper()
	set, err := pins.Load(filepath.Join(repositoryRoot(t), pins.FileName))
	require.NoError(t, err)
	return set
}

func requireImageVersion(t *testing.T, got string) {
	t.Helper()
	require.NotEmpty(t, got, "the image names its version")
	if want := os.Getenv("DAIDALOS_IMAGE_VERSION"); want != "" {
		require.Equal(t, want, got)
	}
}

// ariadne-kadmou[tools-report-lists-every-pin|tests|kadmos://oikos/scenarios/2026/11/SC-00010-the-tools-report-lists-every-pinned-tool-with-its-digest.md]
func TestTheToolsReportListsEveryPinnedToolWithItsDigest(t *testing.T) {
	_, out, code := runInImage(t, "testdata", "tools")

	require.Equal(t, 0, code, out)
	header, _, found := strings.Cut(out, "\n\nTools\n")
	require.True(t, found, out)
	require.Contains(t, header, "\n  platform   "+platform)
	version, found := strings.CutPrefix(strings.Split(header, "\n")[1], "  version    ")
	require.True(t, found, header)
	requireImageVersion(t, version)
	set := committedPins(t)
	for _, name := range []string{"tla2tools", "apalache", "tlapm", "community-modules", "jdk", "quint"} {
		pin, err := pins.Find(set, name)
		require.NoError(t, err)
		artefact, err := pins.ArtefactFor(pin, pins.LinuxAMD64)
		require.NoError(t, err)
		require.NotEmpty(t, pin.Banner, "pin %q records no banner", name)
		require.Contains(t, out, "\n  "+name+"\n    version    "+pin.Version+"\n    sha256     "+artefact.SHA256+"\n    banner     "+pin.Banner+"\n")
	}
	for _, backEnd := range []string{"z3", "isabelle", "zenon", "ls4", "deno", "evaluator"} {
		require.Contains(t, out, "\n    component "+backEnd+"\n")
	}
}

// The Community Modules jar has no tool to ask; its manifest stands in.
func TestEveryBannerOfThePinsIsTheFirstLineItsToolPrintsInTheImage(t *testing.T) {
	asked := map[string][]string{
		"tla2tools": {"--entrypoint", "java", image(), "-cp", tla2tools, "tlc2.TLC", "-version"},
		"apalache":  {"--entrypoint", "apalache-mc", image(), "version"},
		"tlapm":     {"--entrypoint", "tlapm", image(), "--version"},
		"jdk":       {"--entrypoint", "java", image(), "-version"},
		"quint":     {"--entrypoint", "/opt/daidalos/quint/quint-" + strings.ReplaceAll(platform, "/", "-"), image(), "--version"},
		"community-modules": {"--entrypoint", "bash", image(), "-c",
			"cd /tmp && jar xf /opt/daidalos/community-modules/CommunityModules-deps.jar META-INF/MANIFEST.MF && grep '^Created-By:' META-INF/MANIFEST.MF"},
	}
	set := committedPins(t)
	for name, args := range asked {
		t.Run(name, func(t *testing.T) {
			pin, err := pins.Find(set, name)
			require.NoError(t, err)

			out, _ := docker(context.Background(), append([]string{"run", "--rm", "--platform", platform, "--network", "none"}, args...)...)

			first, _, _ := strings.Cut(out, "\n")
			require.Equal(t, strings.TrimSpace(first), pin.Banner, out)
		})
	}
}

// ariadne-kadmou[tools-report-json-lists-the-defaults|tests|kadmos://oikos/scenarios/2026/11/SC-00011-the-tools-report-as-protobuf-json-lists-the-injected-defaults.md]
func TestTheToolsReportAsProtobufJSONListsTheInjectedDefaults(t *testing.T) {
	_, text, code := runInImage(t, "testdata", "tools")
	require.Equal(t, 0, code, text)

	_, out, code := runInImage(t, "testdata", "tools", "--json")

	require.Equal(t, 0, code, out)
	var report toolsv0.ToolsReport
	require.NoError(t, protojson.Unmarshal([]byte(out), &report), out)
	var laidOut, rendered bytes.Buffer
	require.NoError(t, toolsreport.WriteJSON(&laidOut, &report))
	require.Equal(t, laidOut.String(), out, "the JSON is in the writer's own layout")
	require.NoError(t, toolsreport.WriteText(&rendered, &report))
	require.Equal(t, text, rendered.String(), "the JSON carries the content of the text form")
	requireImageVersion(t, report.GetImageVersion())
	require.Equal(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, report.GetPlatform())

	// D-029's table, as the entrypoint resolves it in this image.
	want := map[toolsv0.Verifier][]string{
		toolsv0.Verifier_VERIFIER_SANY: {
			"-Djava.io.tmpdir <scratch>/tmp/<run>",
			"-DTLA-Library /opt/daidalos/library-path/sany",
			"-error-codes",
		},
		toolsv0.Verifier_VERIFIER_TLC: {
			"-Djava.io.tmpdir <scratch>/tmp/<run>",
			"-DTLA-Library /opt/daidalos/library-path/tlc",
			"-cp /opt/daidalos/community-modules/CommunityModules-deps.jar",
			"-metadir <scratch>/states/<run>",
			"-noGenerateSpecTE",
		},
		toolsv0.Verifier_VERIFIER_PCAL: {
			"-Djava.io.tmpdir <scratch>/tmp/<run>",
			"-nocfg",
			"-noold",
		},
		toolsv0.Verifier_VERIFIER_APALACHE: {
			"TMPDIR <scratch>/tmp/<run>",
			"--config-file /opt/daidalos/apalache-empty-config.json",
			"--out-dir <scratch>/apalache-out",
		},
		toolsv0.Verifier_VERIFIER_TLAPM: {
			"--strict",
		},
		toolsv0.Verifier_VERIFIER_QUINT: {
			"QUINT_HOME /opt/daidalos/quint/quint-home",
			"--server-endpoint localhost:<port>",
		},
	}
	got := map[toolsv0.Verifier][]string{}
	for _, d := range report.GetVerifierDefaults() {
		for _, injected := range d.GetInjected() {
			require.NotEmpty(t, injected.GetReason(), "%s %s", d.GetVerifier(), injected.GetOption())
			got[d.GetVerifier()] = append(got[d.GetVerifier()], strings.TrimSpace(injected.GetOption()+" "+injected.GetValue()))
		}
	}
	require.Equal(t, want, got)
}
