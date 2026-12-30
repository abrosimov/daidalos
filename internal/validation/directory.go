package validation

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

const keptDirectory = "counterexamples"

// The suffixes of the native documents kept beside the counterexamples, after
// the check id (D-087).
const (
	nativeTLCSuffix = ".native.tlc.txt"
	nativeITFSuffix = ".native.itf.json"
)

// NativeSuffix is what follows the check id in the name of the native document
// a kept counterexample of the check's tool is derived from; empty for a tool
// that reports no trace.
func NativeSuffix(tool modelv0.Tool) string {
	switch tool {
	case modelv0.Tool_TOOL_TLC:
		return nativeTLCSuffix
	case modelv0.Tool_TOOL_APALACHE, modelv0.Tool_TOOL_QUINT:
		return nativeITFSuffix
	}
	return ""
}

// The tools' own output, which R5 keeps out of the repository and the
// manifest never names: TLC's states/ and *_TTrace_* files, Apalache's
// _apalache-out/ and tlapm's .tlacache/.
var generatedDirectories = []string{"states", "_apalache-out", ".tlacache"}

const generatedFileMarker = "_TTrace_"

func generatedFile(name string) bool {
	return strings.Contains(name, generatedFileMarker)
}

// skippedDirectory is a directory no rule reads at any depth: the tools'
// output and git's own.
func skippedDirectory(name string) bool {
	return name == ".git" || slices.Contains(generatedDirectories, name)
}

// inMount is the path inside the mount of p, a path relative to the model
// directory; ok is false when it lies outside the mount.
func (v *validator) inMount(p string) (string, bool) {
	joined := path.Join(v.in.Dir, p)
	return joined, joined != ".." && !strings.HasPrefix(joined, "../")
}

// display names a path inside the mount as the report does: relative to the
// model directory.
func (v *validator) display(mountPath string) string {
	rel, err := filepath.Rel(filepath.FromSlash(v.in.Dir), filepath.FromSlash(mountPath))
	if err != nil {
		return mountPath
	}
	return filepath.ToSlash(rel)
}

// directoryListing applies the second half of R3 (INV-00017): every .tla and
// .cfg file of the directory is named by the manifest, outside the reserved
// directories and the tools' generated files. A named file that is missing is
// reported where the manifest names it.
func (v *validator) directoryListing() error {
	named := map[string]bool{}
	for p := range v.modules {
		named[p] = true
	}
	for _, c := range v.manifest.GetChecks() {
		if c.GetConfig() != "" {
			named[path.Clean(c.GetConfig())] = true
		}
	}
	for _, dep := range v.manifest.GetDependsOn() {
		if p, ok := v.inMount(dep); ok && dep != "" {
			named[v.display(p)] = true
		}
	}
	return fs.WalkDir(v.dir, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("listing the model directory at %s: %w", p, err)
		}
		if d.IsDir() {
			if p != "." && (skippedDirectory(d.Name()) || slices.Contains(reservedDirectories, p)) {
				return fs.SkipDir
			}
			return nil
		}
		if named[p] || generatedFile(d.Name()) {
			return nil
		}
		// Every .tla file is a module of the unit (D-072), so only an unnamed
		// configuration is left over.
		if path.Ext(p) == ".cfg" {
			v.add(Finding{Rule: "R3", File: p, Message: "no check names this configuration, so it is never checked; name it in a check's config, or remove it"})
		}
		return nil
	})
}

// keptCounterexamples applies R24 (INV-00034, D-039): every file under
// counterexamples/ is counterexamples/<check id>.json of a check that
// expects a violation, or the native document of its tool beside it (D-087).
// An orphan is reported and never deleted (D-046), once for the two files of
// one counterexample.
func (v *validator) keptCounterexamples() error {
	info, err := fs.Stat(v.dir, keptDirectory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", keptDirectory, err)
	}
	if !info.IsDir() {
		v.add(Finding{Rule: "R24", File: keptDirectory, Message: "the name is reserved for the directory of kept counterexamples, and this is a file"})
		return nil
	}
	known := map[string]bool{}
	owns := map[string]bool{}
	ownedNative := map[string]bool{}
	for _, c := range v.manifest.GetChecks() {
		known[c.GetId()] = true
		owns[c.GetId()] = owns[c.GetId()] || c.GetExpect().GetViolation() != nil
		if suffix := NativeSuffix(c.GetTool()); suffix != "" && c.GetExpect().GetViolation() != nil {
			ownedNative[c.GetId()+suffix] = true
		}
	}
	return fs.WalkDir(v.dir, keptDirectory, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("listing %s at %s: %w", keptDirectory, p, err)
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, keptDirectory+"/")
		id, isJSON := strings.CutSuffix(rel, ".json")
		native := false
		// A check id may itself end like a native document's name.
		if !known[id] {
			for _, suffix := range []string{nativeTLCSuffix, nativeITFSuffix} {
				if of, ok := strings.CutSuffix(rel, suffix); ok {
					id, native = of, true
				}
			}
		}
		if native && !owns[id] {
			if _, err := fs.Stat(v.dir, keptDirectory+"/"+id+".json"); err == nil {
				return nil
			}
		}
		var why string
		switch {
		case !isJSON && !native || strings.Contains(rel, "/"):
			why = "a kept counterexample is counterexamples/<check id>.json with its native document beside it, and no check owns this file"
		case ownedNative[rel] || owns[id] && !native:
			return nil
		case owns[id]:
			why = "check " + id + " runs another tool, whose native document has another name; delete this file"
		case known[id]:
			why = "check " + id + " expects a holding outcome, so it owns no kept counterexample; an unexpected violation left this file. Make the check an expected violation of kind KIND_FINDING whose notes name the problem card or discovery note that records it, or repair the model and delete the file, with the native document beside it (D-046)"
		default:
			why = "no check of the manifest has the id " + id + "; a renamed or removed check left it"
		}
		v.add(Finding{Rule: "R24", File: p, Message: "orphan: " + why + "; the tool never deletes a kept counterexample"})
		return nil
	})
}
