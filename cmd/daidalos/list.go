package main

import (
	"errors"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/listing"
	"github.com/abrosimov/daidalos/internal/selection"
)

type listCmd struct {
	Patterns []selection.Pattern `arg:"" optional:"" name:"pattern" help:"A check id, or a pattern in which * stands for any run of id characters, such as counter.mutex*; every check when none is given."`
	JSON     bool                `name:"json" help:"Write the listing as protobuf JSON, the message daidalos.model.v0.CheckListing."`
}

func (c *listCmd) Run(kctx *kong.Context, validate validateDirectory) error {
	m, findings, err := validate()
	if err != nil {
		return err
	}
	if len(findings) > 0 {
		return refuseInvalid(kctx, findings)
	}
	l, err := listing.Of(workingModelName(), m, c.Patterns)
	var unmatched *selection.UnmatchedError
	if errors.As(err, &unmatched) {
		return &execution.RefusedError{Code: execution.ExitUsage, Err: err}
	}
	if err != nil {
		return err
	}
	if c.JSON {
		return listing.WriteJSON(kctx.Stdout, l)
	}
	return listing.WriteText(kctx.Stdout, l)
}
