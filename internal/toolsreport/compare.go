package toolsreport

// ariadne-kadmou[platforms-carry-the-same-versions|implements|kadmos://oikos/invariants/2026/10/INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions.md#Statement]

import (
	"fmt"
	"strings"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
)

// PlatformDifferences lists every way the tools reports of two platforms'
// images of one version disagree on a version: of the image, of a tool and the
// build it comes from, of a bundled component, of a library. Digests are
// compared only for presence, since an artefact built per platform has its own.
func PlatformDifferences(a, b *toolsv0.ToolsReport) []string {
	d := differences{a: pins.PlatformName(a.GetPlatform()), b: pins.PlatformName(b.GetPlatform())}
	if a.GetPlatform() == b.GetPlatform() {
		d.list = append(d.list, "both reports are of "+d.a)
	}
	d.compare("image version", a.GetImageVersion(), b.GetImageVersion())
	toolName := func(t *toolsv0.ToolEntry) string { return t.GetName() }
	if d.compare("tools", joined(a.GetTool(), toolName), joined(b.GetTool(), toolName)) {
		for i, ta := range a.GetTool() {
			d.tool(ta, b.GetTool()[i])
		}
	}
	library := func(l *toolsv0.LibraryEntry) string {
		return fmt.Sprintf("%s (pin %s %s, %d modules)", l.GetName(), l.GetPin(), l.GetVersion(), l.GetModuleCount())
	}
	d.compare("libraries", joined(a.GetLibrary(), library), joined(b.GetLibrary(), library))
	return d.list
}

type differences struct {
	a, b string
	list []string
}

// compare records a difference and reports whether the two values agree.
func (d *differences) compare(what, va, vb string) bool {
	if va == vb {
		return true
	}
	d.list = append(d.list, fmt.Sprintf("%s: %q on %s, %q on %s", what, va, d.a, vb, d.b))
	return false
}

func (d *differences) tool(ta, tb *toolsv0.ToolEntry) {
	tool := fmt.Sprintf("tool %q ", ta.GetName())
	d.compare(tool+"version", ta.GetVersion(), tb.GetVersion())
	d.compare(tool+"build repository", ta.GetBuild().GetRepository(), tb.GetBuild().GetRepository())
	d.compare(tool+"build", ta.GetBuild().GetBuildId(), tb.GetBuild().GetBuildId())
	d.compare(tool+"build commit", ta.GetBuild().GetCommit(), tb.GetBuild().GetCommit())
	d.compare(tool+"banner", ta.GetBanner(), tb.GetBanner())
	if ta.GetSha256() == "" {
		d.list = append(d.list, tool+"has no sha256 on "+d.a)
	}
	if tb.GetSha256() == "" {
		d.list = append(d.list, tool+"has no sha256 on "+d.b)
	}
	name := func(c *pinsv0.Component) string { return c.GetName() }
	if !d.compare(tool+"components", joined(ta.GetComponent(), name), joined(tb.GetComponent(), name)) {
		return
	}
	for i, ca := range ta.GetComponent() {
		cb := tb.GetComponent()[i]
		component := fmt.Sprintf("%scomponent %q ", tool, ca.GetName())
		d.compare(component+"version", ca.GetVersion(), cb.GetVersion())
		d.compare(component+"commit", ca.GetCommit(), cb.GetCommit())
	}
}

func joined[T any](items []T, f func(T) string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = f(item)
	}
	return strings.Join(parts, ", ")
}
