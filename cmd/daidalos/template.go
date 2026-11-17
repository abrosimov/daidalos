package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/layout"
	"github.com/abrosimov/daidalos/internal/modeltemplate"
)

type templateCmd struct {
	Dir string `arg:"" optional:"" default:"." help:"The directory to copy the template into, relative to the working directory; created when absent."`
}

// copyTemplate copies the template into dir and returns the files written.
type copyTemplate func(dir string) ([]string, error)

func (c *templateCmd) Run(kctx *kong.Context, copyTo copyTemplate) error {
	written, err := copyTo(c.Dir)
	var occupied *modeltemplate.OccupiedError
	if errors.As(err, &occupied) {
		return &execution.RefusedError{Code: execution.ExitCopyRefused, Err: err}
	}
	if err != nil {
		return err
	}
	for _, f := range written {
		if _, err := fmt.Fprintln(kctx.Stdout, f); err != nil {
			return fmt.Errorf("writing the list of copied files: %w", err)
		}
	}
	return nil
}

func copyTemplateInto(dir string) ([]string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("reading the working directory: %w", err)
	}
	if err := execution.BecomeOwnerOf(wd); err != nil {
		return nil, err
	}
	target := dir
	if !filepath.IsAbs(target) {
		target = filepath.Join(wd, target)
	}
	target = filepath.Clean(target)
	mount, err := mountOf(wd, deviceOf)
	if err != nil {
		return nil, err
	}
	if !inside(mount, target) {
		return nil, &execution.RefusedError{Code: execution.ExitUsage,
			Err: fmt.Errorf("%s lies outside the mount %s, so the copy would be lost with the container; name a directory inside it", target, mount)}
	}
	return modeltemplate.Copy(os.DirFS(filepath.Join(layout.Root, layout.TemplateDir)), target)
}

func inside(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
