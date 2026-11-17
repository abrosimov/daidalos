// Package toolsreport projects the pins file, the registry and the
// entrypoint's default table baked into the image onto the tools report.
package toolsreport

// ariadne-kadmou[tools-report|implements|kadmos://oikos/requirements/2026/10/REQ-00013-report-the-tools-inside.md]

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/jsonform"
	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/registry"
)

func Load(root string, platform pinsv0.Platform, imageVersion string) (*toolsv0.ToolsReport, error) {
	set, err := pins.Load(filepath.Join(root, layout.PinsFile))
	if err != nil {
		return nil, err
	}
	reg, err := registry.Load(filepath.Join(root, layout.RegistryFile))
	if err != nil {
		return nil, err
	}
	return build(root, set, reg, platform, imageVersion)
}

func build(root string, set *pinsv0.PinSet, reg *registryv0.LibraryRegistry, platform pinsv0.Platform, imageVersion string) (*toolsv0.ToolsReport, error) {
	report := &toolsv0.ToolsReport{ImageVersion: imageVersion, Platform: platform}
	for _, pin := range set.GetPin() {
		tool, err := toolEntry(pin, platform)
		if err != nil {
			return nil, fmt.Errorf("reporting the tools: %w", err)
		}
		report.Tool = append(report.Tool, tool)
	}
	for _, lib := range reg.GetLibrary() {
		pin, err := pins.Find(set, lib.GetPin())
		if err != nil {
			return nil, fmt.Errorf("reporting library %q: %w", lib.GetName(), err)
		}
		report.Library = append(report.Library, &toolsv0.LibraryEntry{
			Name:        lib.GetName(),
			Pin:         pin.GetName(),
			Version:     pin.GetVersion(),
			ModuleCount: uint32(len(lib.GetModule())),
		})
	}
	defaults, err := execution.Defaults(root, set, reg, platform)
	if err != nil {
		return nil, fmt.Errorf("reporting the defaults: %w", err)
	}
	for _, d := range defaults {
		entry, err := verifierDefaults(d)
		if err != nil {
			return nil, fmt.Errorf("reporting the defaults: %w", err)
		}
		report.VerifierDefaults = append(report.VerifierDefaults, entry)
	}
	slices.SortStableFunc(report.VerifierDefaults, func(a, b *toolsv0.VerifierDefaults) int {
		return int(a.GetVerifier()) - int(b.GetVerifier())
	})
	return report, nil
}

func toolEntry(pin *pinsv0.Pin, platform pinsv0.Platform) (*toolsv0.ToolEntry, error) {
	a, err := pins.ArtefactFor(pin, platform)
	if err != nil {
		return nil, err
	}
	if a.GetSha256() == "" {
		return nil, fmt.Errorf("pin %q has no sha256 for %s", pin.GetName(), pins.PlatformName(platform))
	}
	return &toolsv0.ToolEntry{
		Name:      pin.GetName(),
		Version:   pin.GetVersion(),
		Build:     pin.GetBuild(),
		Sha256:    a.GetSha256(),
		Banner:    pin.GetBanner(),
		Component: pin.GetComponent(),
	}, nil
}

func verifierDefaults(d execution.VerifierDefaults) (*toolsv0.VerifierDefaults, error) {
	value, ok := toolsv0.Verifier_value["VERIFIER_"+strings.ToUpper(string(d.Verifier))]
	if !ok {
		return nil, fmt.Errorf("verifier %q has no value in daidalos.tools.v0.Verifier", d.Verifier)
	}
	entry := &toolsv0.VerifierDefaults{Verifier: toolsv0.Verifier(value)}
	for _, injected := range d.Injected {
		entry.Injected = append(entry.Injected, &toolsv0.InjectedDefault{
			Option: injected.Option,
			Value:  injected.Value,
			Reason: injected.Reason,
		})
	}
	return entry, nil
}

// WriteJSON writes the report in the stable layout every file a program
// writes has (D-057): protojson varies its whitespace on purpose (D-002).
func WriteJSON(w io.Writer, report *toolsv0.ToolsReport) error {
	if err := jsonform.Write(w, report); err != nil {
		return fmt.Errorf("writing the tools report: %w", err)
	}
	return nil
}
