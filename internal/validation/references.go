package validation

import (
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

// Split so that this file declares no code anchor of its own.
const anchorMarker = "ariadne-" + "kadmou"

const relationEvidences = "evidences"

var (
	anchorRelations = []string{"implements", "tests", relationEvidences}
	anchorSlug      = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// kadmos's standards/cross-instance-references.md: an authority, then a
	// note's path in its vault and an optional heading.
	kadmosReference = regexp.MustCompile(`^kadmos://([a-z0-9]+(?:-[a-z0-9]+)*)/([^#]*)(?:#(.+))?$`)
	vaultHandle     = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]+$`)
)

var (
	manifestComment       = []string{"//", "/*"}
	legacyManifestComment = []string{"#"}
	moduleComment         = []string{`\*`, "(*"}
)

// commentOf is the comment syntax of a manifest file, by its name.
func commentOf(manifestFile string) []string {
	if manifestFile == LegacyManifestFile {
		return legacyManifestComment
	}
	return manifestComment
}

type anchor struct {
	slug     string
	relation string
	file     string
	line     int
}

func (a anchor) location() string {
	return a.file + ":" + strconv.Itoa(a.line)
}

// parseAnchor reads a line that carries the anchor marker as kadmos's
// standards/code-anchors.md declares it:
// `<comment> <marker>[<slug>|<relation>|<reference>] [<message>]`. The
// problem is empty when the line is a well-formed anchor.
func parseAnchor(line string, comment []string) (anchor, string) {
	at := strings.Index(line, anchorMarker)
	if lead := strings.TrimSpace(line[:at]); !slices.Contains(comment, lead) {
		return anchor{}, fmt.Sprintf("only the comment syntax, %s, precedes %s on its line", strings.Join(comment, " or "), anchorMarker)
	}
	rest := line[at+len(anchorMarker):]
	end := strings.Index(rest, "]")
	if !strings.HasPrefix(rest, "[") || end < 0 {
		return anchor{}, anchorMarker + " is followed by [<slug>|<relation>|<reference>]"
	}
	body := rest[1:end]
	if strings.ContainsAny(body, " \t") {
		return anchor{}, "the fields inside the brackets contain no whitespace"
	}
	fields := strings.Split(body, "|")
	if len(fields) != 3 {
		return anchor{}, fmt.Sprintf("%d fields; an anchor has exactly three, <slug>|<relation>|<reference>", len(fields))
	}
	a := anchor{slug: fields[0], relation: fields[1]}
	switch {
	case !anchorSlug.MatchString(a.slug):
		return anchor{}, fmt.Sprintf("the slug %q is not lowercase ASCII kebab-case, such as counter-mutex-holds", a.slug)
	case !slices.Contains(anchorRelations, a.relation):
		return anchor{}, fmt.Sprintf("the relation %q is none of %s", a.relation, listNames(anchorRelations))
	}
	if problem := kadmosProblem(fields[2]); problem != "" {
		return anchor{}, problem
	}
	return a, ""
}

// kadmosProblem is empty for the address of a note or of a heading of one.
func kadmosProblem(ref string) string {
	m := kadmosReference.FindStringSubmatch(ref)
	switch {
	case m == nil:
		return fmt.Sprintf("%q is not a kadmos address, kadmos://<oikos or a dependency>/<note path>.md[#<heading>]", ref)
	case m[2] == "":
		return fmt.Sprintf("%q is the address of a code anchor; it names the note itself", ref)
	case !strings.HasSuffix(m[2], ".md") || !fs.ValidPath(m[2]):
		return fmt.Sprintf("%q names no note: the path is the note's path in its vault, with its .md extension", ref)
	}
	return ""
}

// anchors applies R26, INV-00029 and R31: every anchor of the manifest and
// of the listed modules is well formed, its slug is unique among the anchors
// of every manifest and module of the mount, and a held model's manifest
// carries no evidences anchor (INV-00015). Anchors elsewhere in the mount are
// read for uniqueness only; their own model reports their form.
func (v *validator) anchors() error {
	var own []anchor
	ownFiles := map[string]bool{path.Join(v.in.Dir, v.manifestFile): true}
	held := v.manifest.GetStatus() == modelv0.ModelStatus_MODEL_STATUS_HELD
	for _, a := range v.declaredAnchors(v.manifestFile, v.manifestText, commentOf(v.manifestFile), "R26") {
		own = append(own, a)
		if held && a.relation == relationEvidences {
			v.add(Finding{Rule: "R31", File: v.manifestFile, Line: a.line, Message: fmt.Sprintf(
				"the model is MODEL_STATUS_HELD and the anchor %s is an evidences link; a held model is a candidate, not a contract, so its results are no evidence: remove the anchor or make the model MODEL_STATUS_ACTIVE", a.slug)})
		}
	}
	for _, s := range v.sources {
		if text, ok := v.moduleText[s.display]; ok && s.listed {
			ownFiles[s.path] = true
			own = append(own, v.declaredAnchors(s.display, text, moduleComment, "INV-00029")...)
		}
	}
	elsewhere, err := v.mountAnchors(ownFiles)
	if err != nil {
		return err
	}
	reported := map[string]bool{}
	for i, a := range own {
		if reported[a.slug] {
			continue
		}
		var others []string
		for _, b := range slices.Concat(own[i+1:], elsewhere) {
			if b.slug == a.slug {
				others = append(others, b.location())
			}
		}
		if len(others) == 0 {
			continue
		}
		reported[a.slug] = true
		rule := "INV-00029"
		if a.file == v.manifestFile {
			rule = "R26"
		}
		v.add(Finding{Rule: rule, File: a.file, Line: a.line, Message: fmt.Sprintf(
			"the anchor slug %s is also declared at %s; a slug is unique within the mount, so that the note naming it in anchored_by names one place", a.slug, listNames(others))})
	}
	return nil
}

// declaredAnchors reports every malformed anchor of a file of the model and
// returns the well-formed ones.
func (v *validator) declaredAnchors(file string, text []byte, comment []string, rule string) []anchor {
	var out []anchor
	for i, line := range strings.Split(string(text), "\n") {
		if !strings.Contains(line, anchorMarker) {
			continue
		}
		a, problem := parseAnchor(line, comment)
		if problem != "" {
			v.add(Finding{Rule: rule, File: file, Line: i + 1, Message: "not a code anchor: " + problem})
			continue
		}
		a.file, a.line = file, i+1
		out = append(out, a)
	}
	return out
}

// shadowedManifest is a LegacyManifestFile beside a ManifestFile, which no
// reader reads.
func shadowedManifest(mount fs.FS, p string) bool {
	if path.Base(p) != LegacyManifestFile {
		return false
	}
	_, err := fs.Stat(mount, path.Join(path.Dir(p), ManifestFile))
	return err == nil
}

// mountAnchors reads the well-formed anchors of every other manifest and
// module of the mount. A directory or file it cannot read is passed over: it
// belongs to another model, whose own validation reads it.
func (v *validator) mountAnchors(skip map[string]bool) ([]anchor, error) {
	var out []anchor
	err := fs.WalkDir(v.in.Mount, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && p != "." {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != "." && (skippedDirectory(d.Name()) || slices.Contains(reservedDirectories, d.Name())) {
				return fs.SkipDir
			}
			return nil
		}
		comment := moduleComment
		switch {
		case skip[p] || !d.Type().IsRegular() || generatedFile(d.Name()) || shadowedManifest(v.in.Mount, p):
			return nil
		case d.Name() == ManifestFile || d.Name() == LegacyManifestFile:
			comment = commentOf(d.Name())
		case path.Ext(p) != ".tla":
			return nil
		}
		data, err := fs.ReadFile(v.in.Mount, p)
		if err != nil {
			return nil
		}
		for i, line := range strings.Split(string(data), "\n") {
			if !strings.Contains(line, anchorMarker) {
				continue
			}
			if a, problem := parseAnchor(line, comment); problem == "" {
				a.file, a.line = v.display(p), i+1
				out = append(out, a)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the anchors of the mount: %w", err)
	}
	return out, nil
}

// noteReferences applies R27 as D-032 reads it: every entry of notes, the
// manifest's and each check's, is a kadmos address of a note, an http or
// https URL, or a repository-relative path, and never a vault handle alone.
func (v *validator) noteReferences(labels []string) {
	for i, n := range v.manifest.GetNotes() {
		if problem := noteProblem(n); problem != "" {
			v.report("R27", "notes[#"+strconv.Itoa(i+1)+"]", "%s", problem)
		}
	}
	for ci, c := range v.manifest.GetChecks() {
		for i, n := range c.GetNotes() {
			if problem := noteProblem(n); problem != "" {
				v.report("R27", "check["+labels[ci]+"].notes[#"+strconv.Itoa(i+1)+"]", "%s", problem)
			}
		}
	}
}

func noteProblem(n string) string {
	const forms = "a note is a kadmos:// address, an http or https URL, or a repository-relative path (D-032)"
	switch {
	case strings.TrimSpace(n) == "":
		return "empty; " + forms
	case strings.HasPrefix(n, "kadmos:"):
		return kadmosProblem(n)
	case strings.ContainsAny(n, " \t\r\n"):
		return fmt.Sprintf("%q contains whitespace; %s", n, forms)
	case strings.Contains(n, "://"):
		if u, err := url.Parse(n); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return fmt.Sprintf("%q is not an http or https URL; %s", n, forms)
		}
	case vaultHandle.MatchString(n):
		return fmt.Sprintf("%q is a vault handle alone, which is no link form; write the note's kadmos:// address", n)
	case strings.Contains(n, `\`) || !fs.ValidPath(path.Clean(n)):
		return fmt.Sprintf("%q is not a repository-relative path; %s", n, forms)
	}
	return ""
}
