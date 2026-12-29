package pins

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// FileName is the pins file's name, at the repository's root and in the image.
const FileName = "pins.env"

// PinsKey lists the pins, separated by spaces, in the order the reports use.
const PinsKey = "PINS"

const BaseImagePinnedOnKey = "BASE_IMAGE_PINNED_ON"

var (
	ErrMalformedLine = errors.New("not a KEY=value line")
	ErrDuplicateKey  = errors.New("declared twice")
	ErrUnknownKey    = errors.New("read by no pin")
)

// envLine is the whole grammar of a line: the value is the rest of the line,
// neither quoted nor expanded.
var envLine = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=(.*)$`)

// KeyPrefix is the start of every key of the pin or component name: upper
// case, hyphens as underscores.
func KeyPrefix(name string) string {
	return strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
}

func SHA256Key(pin string, platform Platform) string {
	return KeyPrefix(pin) + "_SHA256_" + platformKey(platform)
}

func componentPrefix(pin, component string) string {
	return KeyPrefix(pin) + "_COMPONENT_" + KeyPrefix(component)
}

// ComponentFileSHA256Key names the digest of a bundled component's file on
// one platform, apart from the _SHA256_<os>_<arch> of a component's own
// download.
func ComponentFileSHA256Key(pin, component string, platform Platform) string {
	return componentPrefix(pin, component) + "_FILE_SHA256_" + platformKey(platform)
}

func BuildCommitKey(pin string) string {
	return KeyPrefix(pin) + "_BUILD_COMMIT"
}

func BuildPinnedOnKey(pin string) string {
	return KeyPrefix(pin) + "_BUILD_PINNED_ON"
}

func BaseImageDigestKey(platform Platform) string {
	return "BASE_IMAGE_DIGEST_" + platformKey(platform)
}

func platformKey(platform Platform) string {
	for _, p := range platformNames {
		if p.platform == platform {
			return p.key
		}
	}
	return fmt.Sprintf("platform_%d", platform)
}

type entry struct {
	value string
	line  int
}

func readEntries(data []byte) (map[string]entry, error) {
	entries := map[string]entry{}
	for i, line := range strings.Split(string(data), "\n") {
		number := i + 1
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := envLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("line %d: %w: %s", number, ErrMalformedLine, line)
		}
		key, value := m[1], m[2]
		if strings.TrimSpace(value) != value {
			return nil, fmt.Errorf("line %d: %w: the value of %s starts or ends with a blank", number, ErrMalformedLine, key)
		}
		if first, ok := entries[key]; ok {
			return nil, fmt.Errorf("line %d: %s is %w, first on line %d", number, key, ErrDuplicateKey, first.line)
		}
		entries[key] = entry{value: value, line: number}
	}
	return entries, nil
}

// Parse reads a pins file and validates the set it names.
func Parse(data []byte) (*Set, error) {
	entries, err := readEntries(data)
	if err != nil {
		return nil, err
	}
	d := &decoder{entries: entries, read: map[string]bool{}}
	set := &Set{}
	names := d.list(PinsKey)
	for _, name := range names {
		if !pinNamePattern.MatchString(name) {
			return nil, fmt.Errorf("%s: pin name %q is not lowercase and hyphenated", PinsKey, name)
		}
	}
	if dup, ok := duplicate(names); ok {
		return nil, fmt.Errorf("%s: pin %q appears twice", PinsKey, dup)
	}
	for _, name := range names {
		set.Pins = append(set.Pins, d.pin(name))
	}
	set.BaseImage = d.baseImage()
	if d.err != nil {
		return nil, d.err
	}
	if err := d.unread(); err != nil {
		return nil, err
	}
	if err := Validate(set); err != nil {
		return nil, err
	}
	return set, nil
}

func duplicate(names []string) (string, bool) {
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			return n, true
		}
		seen[n] = true
	}
	return "", false
}

type decoder struct {
	entries map[string]entry
	read    map[string]bool
	err     error
}

// value marks the key read; a key absent from the file reads as empty.
func (d *decoder) value(key string) string {
	if d.read[key] {
		d.fail(fmt.Errorf("%s is the key of two pins or components; rename one", key))
	}
	d.read[key] = true
	return d.entries[key].value
}

func (d *decoder) list(key string) []string {
	return strings.Fields(d.value(key))
}

func (d *decoder) declared(keys ...string) bool {
	for _, k := range keys {
		if _, ok := d.entries[k]; ok {
			return true
		}
	}
	return false
}

func (d *decoder) fail(err error) {
	if d.err == nil {
		d.err = err
	}
}

func (d *decoder) unread() error {
	var unread []string
	for key := range d.entries {
		if !d.read[key] {
			unread = append(unread, key)
		}
	}
	if len(unread) == 0 {
		return nil
	}
	slices.SortFunc(unread, func(a, b string) int { return cmp.Compare(d.entries[a].line, d.entries[b].line) })
	first := unread[0]
	return fmt.Errorf("line %d: %s is %w", d.entries[first].line, first, ErrUnknownKey)
}

func (d *decoder) pin(name string) *Pin {
	p := KeyPrefix(name)
	pin := &Pin{
		Name:    name,
		Version: d.value(p + "_VERSION"),
		Build: BuildIdentity{
			Repository: d.value(p + "_BUILD_REPOSITORY"),
			BuildID:    d.value(p + "_BUILD_ID"),
			Commit:     d.value(BuildCommitKey(name)),
			MovingTag:  d.value(p + "_BUILD_MOVING_TAG"),
			PinnedOn:   d.value(BuildPinnedOnKey(name)),
		},
		Banner:       d.value(p + "_BANNER"),
		Licence:      d.value(p + "_LICENCE"),
		LicenceTexts: d.licenceTexts(p),
	}
	pin.Artefacts = d.artefacts(p)
	components := d.list(p + "_COMPONENTS")
	if dup, ok := duplicate(components); ok {
		d.fail(fmt.Errorf("pin %q: component %q appears twice", name, dup))
	}
	for _, c := range components {
		if !componentNamePattern.MatchString(c) {
			d.fail(fmt.Errorf("pin %q: component name %q is not lowercase letters and digits joined by hyphens or underscores", name, c))
			continue
		}
		pin.Components = append(pin.Components, d.component(name, c))
	}
	return pin
}

// artefacts reads the per-platform keys under prefix; a platform with none
// of them has no artefact.
func (d *decoder) artefacts(prefix string) []Artefact {
	var out []Artefact
	for _, pl := range platformNames {
		url, mirror, sha, origin := prefix+"_URL_"+pl.key, prefix+"_MIRROR_URL_"+pl.key, prefix+"_SHA256_"+pl.key, prefix+"_ORIGIN_"+pl.key
		if !d.declared(url, mirror, sha, origin) {
			continue
		}
		out = append(out, Artefact{
			Platform:  pl.platform,
			URL:       d.value(url),
			MirrorURL: d.value(mirror),
			SHA256:    d.value(sha),
			Origin:    Origin(d.value(origin)),
		})
	}
	return out
}

func (d *decoder) component(pin, name string) Component {
	prefix := componentPrefix(pin, name)
	return Component{
		Name:           name,
		Version:        d.value(prefix + "_VERSION"),
		Path:           d.value(prefix + "_PATH"),
		SHA256:         d.value(prefix + "_SHA256"),
		PlatformSHA256: d.fileDigests(pin, name),
		Commit:         d.value(prefix + "_COMMIT"),
		Artefacts:      d.artefacts(prefix),
		Licence:        d.value(prefix + "_LICENCE"),
		LicenceTexts:   d.licenceTexts(prefix),
	}
}

func (d *decoder) fileDigests(pin, component string) []PlatformDigest {
	var out []PlatformDigest
	for _, pl := range platformNames {
		key := ComponentFileSHA256Key(pin, component, pl.platform)
		if d.declared(key) {
			out = append(out, PlatformDigest{Platform: pl.platform, SHA256: d.value(key)})
		}
	}
	return out
}

func (d *decoder) licenceTexts(prefix string) []LicenceText {
	var texts []LicenceText
	for _, p := range d.list(prefix + "_LICENCE_PATHS") {
		texts = append(texts, LicenceText{Path: p})
	}
	for _, f := range d.list(prefix + "_LICENCE_REPOSITORY_FILES") {
		texts = append(texts, LicenceText{RepositoryFile: f})
	}
	return texts
}

func (d *decoder) baseImage() *BaseImage {
	const name, index = "BASE_IMAGE_NAME", "BASE_IMAGE_INDEX_DIGEST"
	keys := []string{name, index, BaseImagePinnedOnKey}
	for _, pl := range platformNames {
		keys = append(keys, BaseImageDigestKey(pl.platform))
	}
	if !d.declared(keys...) {
		return nil
	}
	base := &BaseImage{Name: d.value(name), IndexDigest: d.value(index), PinnedOn: d.value(BaseImagePinnedOnKey)}
	for _, pl := range platformNames {
		key := BaseImageDigestKey(pl.platform)
		if d.declared(key) {
			base.Manifests = append(base.Manifests, ImageManifest{Platform: pl.platform, Digest: d.value(key)})
		}
	}
	return base
}

// Rewrite replaces the value of each key in values and keeps every other
// byte of data; it returns the keys whose value changed, in file order. It
// refuses a key the file does not declare and a result that does not parse.
func Rewrite(data []byte, values map[string]string) ([]byte, []string, error) {
	for key, value := range values {
		if strings.ContainsAny(value, "\r\n") || strings.TrimSpace(value) != value {
			return nil, nil, fmt.Errorf("the value %q for %s does not fit on one line without surrounding blanks", value, key)
		}
	}
	lines := strings.Split(string(data), "\n")
	found := map[string]bool{}
	var changed []string
	for i, line := range lines {
		body, crlf := strings.CutSuffix(line, "\r")
		if strings.HasPrefix(body, "#") {
			continue
		}
		m := envLine.FindStringSubmatch(body)
		if m == nil {
			continue
		}
		value, ok := values[m[1]]
		if !ok {
			continue
		}
		found[m[1]] = true
		if value == m[2] {
			continue
		}
		lines[i] = m[1] + "=" + value
		if crlf {
			lines[i] += "\r"
		}
		changed = append(changed, m[1])
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if !found[key] {
			return nil, nil, fmt.Errorf("%s is not declared, so there is no line to write it to", key)
		}
	}
	out := []byte(strings.Join(lines, "\n"))
	if _, err := Parse(out); err != nil {
		return nil, nil, fmt.Errorf("the rewritten pins file: %w", err)
	}
	return out, changed, nil
}
