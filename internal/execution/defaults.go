package execution

// ariadne-kadmou[reported-defaults|implements|kadmos://oikos/invariants/2026/10/INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give.md#Statement]

import (
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

// The tools report names a run's scratch directory and the run itself by
// these placeholders, so that it is the same on every run.
const (
	ScratchPlaceholder = "<scratch>"
	RunPlaceholder     = "<run>"
)

var ReportedScratch = scratchUnder(ScratchPlaceholder, RunPlaceholder)

type VerifierDefaults struct {
	Verifier Verifier
	Injected []InjectedDefault
}

// Defaults are, per verifier, what Build adds to a pass-through run whose
// caller gives no option and sets no variable, in the image under root.
func Defaults(root string, set *pinsv0.PinSet, reg *registryv0.LibraryRegistry, platform pinsv0.Platform) ([]VerifierDefaults, error) {
	image, err := imageOf(root, set, reg, platform)
	if err != nil {
		return nil, err
	}
	noVariables := func(string) string { return "" }
	defaults := make([]VerifierDefaults, 0, len(Verifiers))
	for _, v := range Verifiers {
		inv, err := Build(Request{Verifier: v, Getenv: noVariables, Image: image, Scratch: ReportedScratch})
		if err != nil {
			return nil, err
		}
		defaults = append(defaults, VerifierDefaults{Verifier: v, Injected: inv.Injected})
	}
	return defaults, nil
}
