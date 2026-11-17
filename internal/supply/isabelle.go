package supply

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// IsabelleObservation is what tlapm's Isabelle-install holds, the fact D-043
// asks the first image build to record.
type IsabelleObservation struct {
	Path string
	// Entries lists the paths at depth one and two; directories end in "/".
	Entries          []string
	IsabelleLauncher bool
	JVM              []string
	PolyML           []string
	Heaps            []string
}

func ObserveIsabelle(dir string) (IsabelleObservation, error) {
	obs := IsabelleObservation{Path: dir}
	if _, err := os.Stat(filepath.Join(dir, "bin", "isabelle")); err == nil {
		obs.IsabelleLauncher = true
	}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil || rel == "." {
			return err
		}
		rel = filepath.ToSlash(rel)
		if depth := strings.Count(rel, "/") + 1; depth <= 2 {
			if d.IsDir() {
				obs.Entries = append(obs.Entries, rel+"/")
			} else {
				obs.Entries = append(obs.Entries, rel)
			}
		}
		if d.IsDir() {
			return nil
		}
		switch d.Name() {
		case "java", "libjvm.so":
			obs.JVM = append(obs.JVM, rel)
		case "poly":
			obs.PolyML = append(obs.PolyML, rel)
		}
		if strings.Contains("/"+path.Dir(rel)+"/", "/heaps/") {
			info, err := d.Info()
			if err != nil {
				return err
			}
			obs.Heaps = append(obs.Heaps, fmt.Sprintf("%s (%d bytes)", rel, info.Size()))
		}
		return nil
	})
	if err != nil {
		return IsabelleObservation{}, fmt.Errorf("observing %s: %w", dir, err)
	}
	sort.Strings(obs.Entries)
	return obs, nil
}

func (o IsabelleObservation) Print(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "IsabelleInstall %s\n", o.Path)
	for _, e := range o.Entries {
		fmt.Fprintf(&b, "IsabelleInstall entry %s\n", e)
	}
	launcher := "absent"
	if o.IsabelleLauncher {
		launcher = "present"
	}
	fmt.Fprintf(&b, "IsabelleInstall bin/isabelle: %s\n", launcher)
	fmt.Fprintf(&b, "IsabelleInstall JVM (files named java or libjvm.so): %s\n", listOrNone(o.JVM))
	fmt.Fprintf(&b, "IsabelleInstall Poly/ML (files named poly): %s\n", listOrNone(o.PolyML))
	fmt.Fprintf(&b, "IsabelleInstall heaps (files under a heaps directory): %s\n", listOrNone(o.Heaps))
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("writing the observation: %w", err)
	}
	return nil
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}
