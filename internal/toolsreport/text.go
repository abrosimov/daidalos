package toolsreport

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/abrosimov/daidalos/internal/execution"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

// WriteText renders the content of the protobuf JSON form for people; every
// field the JSON form carries appears.
func WriteText(w io.Writer, report *toolsv0.ToolsReport) error {
	t := &textWriter{w: bufio.NewWriter(w)}
	t.line("Image")
	t.field(2, "version", report.GetImageVersion())
	t.field(2, "platform", pins.PlatformName(report.GetPlatform()))

	t.line("")
	t.line("Tools")
	for _, tool := range report.GetTool() {
		t.line("  " + tool.GetName())
		t.field(4, "version", tool.GetVersion())
		t.field(4, "sha256", tool.GetSha256())
		t.field(4, "banner", tool.GetBanner())
		t.build(tool.GetBuild())
		for _, c := range tool.GetComponent() {
			t.line("    component " + c.GetName())
			t.field(6, "version", c.GetVersion())
			t.field(6, "path", c.GetPath())
			t.field(6, "sha256", c.GetSha256())
			t.field(6, "commit", c.GetCommit())
		}
	}

	t.line("")
	t.line("Libraries")
	for _, lib := range report.GetLibrary() {
		t.line(fmt.Sprintf("  %s: %d modules from %s %s", lib.GetName(), lib.GetModuleCount(), lib.GetPin(), lib.GetVersion()))
	}

	t.line("")
	t.line("Defaults a pass-through run adds, each unless the caller gives the same option")
	t.line(fmt.Sprintf("(%s is %s/ in the working directory, or a temporary directory outside a read-only mount; %s is one run's own name)",
		execution.ScratchPlaceholder, execution.ScratchDir, execution.RunPlaceholder))
	for _, d := range report.GetVerifierDefaults() {
		t.line("  " + strings.ToLower(strings.TrimPrefix(d.GetVerifier().String(), "VERIFIER_")))
		for _, injected := range d.GetInjected() {
			t.line(strings.TrimRight("    "+injected.GetOption()+" "+injected.GetValue(), " "))
			t.line("      " + injected.GetReason())
		}
	}
	if err := t.w.Flush(); err != nil {
		return fmt.Errorf("writing the tools report: %w", err)
	}
	return nil
}

type textWriter struct {
	w *bufio.Writer
}

func (t *textWriter) line(s string) {
	_, _ = t.w.WriteString(s + "\n")
}

// field omits an empty value, as the JSON form omits an empty field.
func (t *textWriter) field(indent int, name, value string) {
	if value == "" {
		return
	}
	t.line(fmt.Sprintf("%s%-11s%s", strings.Repeat(" ", indent), name, value))
}

func (t *textWriter) build(b *pinsv0.BuildIdentity) {
	t.field(4, "build", b.GetBuildId())
	t.field(4, "commit", b.GetCommit())
	t.field(4, "repository", b.GetRepository())
	t.field(4, "moving tag", b.GetMovingTag())
	t.field(4, "pinned on", b.GetPinnedOn())
}
