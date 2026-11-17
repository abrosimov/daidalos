package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/abrosimov/daidalos/internal/execution"
	"github.com/abrosimov/daidalos/internal/smokeresults"
)

// The ways the owned directory is laid out: a host directory bound into the
// container, which on a Linux host keeps its Linux ownership, or a named
// volume, which keeps it inside Docker Desktop's VM, where a bind mount from
// macOS shows every file as root's.
const (
	modeAuto   = "auto"
	modeBind   = "bind"
	modeVolume = "volume"
)

// volumeOwner is the owner the helper gives a volume: a uid and gid with no
// entry in the image's passwd or group.
const volumeOwner = "1234:1234"

// passThroughException is tlapm's cache, which a pass-through run writes
// beside the proof module: the one documented exception to scratch under
// .build/ (D-029), and ignored by the template's .gitignore.
const passThroughException = ".tlacache"

// entry is one file or directory of the owned directory, by its path
// relative to it ("." for the directory itself) and its owner as uid:gid.
type entry struct {
	owner string
	path  string
}

// change is one difference from the template as copied: a git status code,
// or added, removed or changed, and the path.
type change struct {
	status string
	path   string
}

func (c change) String() string {
	return c.status + " " + c.path
}

// ownedDirectory is the template copied into a directory owned by a non-root
// user, with a baseline that later changes are measured against.
type ownedDirectory interface {
	mount() mount
	owner() string
	mode() string
	// baseline records the directory as it is now.
	baseline(ctx context.Context) error
	// inspect lists every entry with its owner and every change since the
	// baseline.
	inspect(ctx context.Context) ([]entry, []change, error)
	remove(ctx context.Context)
}

func chooseMode(mode, goos string) string {
	if mode != modeAuto {
		return mode
	}
	if goos == "linux" {
		return modeBind
	}
	return modeVolume
}

func newOwnedDirectory(ctx context.Context, d docker, mode, workDir string) (ownedDirectory, error) {
	if mode == modeVolume {
		return newVolumeDirectory(ctx, d)
	}
	return newBindDirectory(workDir)
}

// bindDirectory is a host directory owned by the user running the suite, with
// git's view of it as the baseline.
type bindDirectory struct {
	dir   string
	owned string
}

func newBindDirectory(workDir string) (*bindDirectory, error) {
	dir, err := os.MkdirTemp(workDir, "owned-")
	if err != nil {
		return nil, fmt.Errorf("creating the owned directory: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("reading the owner of %s: %w", dir, err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid == 0 {
		return nil, fmt.Errorf("%s belongs to root, so it cannot show a root-owned file; run the suite as a non-root user, or with --owned-directory volume", dir)
	}
	return &bindDirectory{dir: dir, owned: fmt.Sprintf("%d:%d", st.Uid, st.Gid)}, nil
}

func (b *bindDirectory) mount() mount  { return mount{hostDir: b.dir} }
func (b *bindDirectory) owner() string { return b.owned }
func (b *bindDirectory) mode() string  { return modeBind }

func (b *bindDirectory) git(ctx context.Context, args ...string) (string, error) {
	// The caller's git configuration must not sign, hook or rename anything here.
	full := slices.Concat([]string{"-C", b.dir, "-c", "init.defaultBranch=main", "-c", "commit.gpgsign=false",
		"-c", "core.hooksPath=/dev/null", "-c", "user.name=daidalos smoke suite", "-c", "user.email=smoke@daidalos.invalid"}, args)
	r, err := command(ctx, "git", full...)
	if err != nil {
		return "", err
	}
	if r.exit != 0 {
		return "", fmt.Errorf("git %s exited %d: %s", strings.Join(args, " "), r.exit, r.output())
	}
	return r.stdout, nil
}

func (b *bindDirectory) baseline(ctx context.Context) error {
	for _, args := range [][]string{{"init", "--quiet"}, {"add", "--all"}, {"commit", "--quiet", "--message", "The template as the image copies it"}} {
		if _, err := b.git(ctx, args...); err != nil {
			return fmt.Errorf("committing the template in %s: %w", b.dir, err)
		}
	}
	return nil
}

func (b *bindDirectory) inspect(ctx context.Context) ([]entry, []change, error) {
	status, err := b.git(ctx, "status", "--porcelain=v1", "-z", "--ignored=matching", "--untracked-files=all")
	if err != nil {
		return nil, nil, err
	}
	changes, err := parseGitStatus(status)
	if err != nil {
		return nil, nil, err
	}
	entries, err := walkOwners(b.dir)
	if err != nil {
		return nil, nil, err
	}
	return entries, changes, nil
}

func (b *bindDirectory) remove(context.Context) {}

// parseGitStatus reads `git status --porcelain=v1 -z`: entries "XY path",
// a rename or copy followed by its original path.
func parseGitStatus(out string) ([]change, error) {
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	var changes []change
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if f == "" {
			continue
		}
		if len(f) < 4 || f[2] != ' ' {
			return nil, fmt.Errorf("git status printed %q, which is not an entry of its porcelain format", f)
		}
		changes = append(changes, change{status: f[:2], path: f[3:]})
		if f[0] == 'R' || f[0] == 'C' {
			i++
		}
	}
	return changes, nil
}

func walkOwners(dir string) ([]entry, error) {
	var entries []entry
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("%s has no owner this system reports", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		entries = append(entries, entry{owner: fmt.Sprintf("%d:%d", st.Uid, st.Gid), path: filepath.ToSlash(rel)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the owners in %s: %w", dir, err)
	}
	return entries, nil
}

// volumeDirectory is a named volume owned by volumeOwner, with a listing of
// every path and the sha256 of every file outside .build/ as the baseline,
// since no git runs in the image.
type volumeDirectory struct {
	d      docker
	volume string
	before map[string]string
}

func newVolumeDirectory(ctx context.Context, d docker) (*volumeDirectory, error) {
	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return nil, fmt.Errorf("naming the volume: %w", err)
	}
	v := &volumeDirectory{d: d, volume: "daidalos-smoke-" + hex.EncodeToString(suffix)}
	r, err := command(ctx, "docker", "volume", "create", v.volume)
	if err != nil {
		return nil, err
	}
	if r.exit != 0 {
		return nil, fmt.Errorf("creating the volume %s: %s", v.volume, r.output())
	}
	if _, err := d.helper(ctx, v.mount(), "chown", volumeOwner, mountDir); err != nil {
		v.remove(ctx)
		return nil, fmt.Errorf("giving the volume %s to %s: %w", v.volume, volumeOwner, err)
	}
	return v, nil
}

func (v *volumeDirectory) mount() mount  { return mount{volume: v.volume} }
func (v *volumeDirectory) owner() string { return volumeOwner }
func (v *volumeDirectory) mode() string  { return modeVolume }

func (v *volumeDirectory) baseline(ctx context.Context) error {
	_, contents, err := v.list(ctx)
	if err != nil {
		return err
	}
	v.before = contents
	return nil
}

func (v *volumeDirectory) inspect(ctx context.Context) ([]entry, []change, error) {
	entries, after, err := v.list(ctx)
	if err != nil {
		return nil, nil, err
	}
	return entries, contentChanges(v.before, after), nil
}

// list is every entry with its owner, and every path outside .build/ with
// its type and, for a file, its sha256.
func (v *volumeDirectory) list(ctx context.Context) ([]entry, map[string]string, error) {
	listing, err := v.d.helper(ctx, v.mount(), "find", mountDir, "-printf", `%U:%G %y %P\n`)
	if err != nil {
		return nil, nil, fmt.Errorf("listing the volume %s: %w", v.volume, err)
	}
	sums, err := v.d.helper(ctx, v.mount(), "find", mountDir, "-path", mountDir+"/"+execution.ScratchDir, "-prune",
		"-o", "-type", "f", "-exec", "sha256sum", "{}", "+")
	if err != nil {
		return nil, nil, fmt.Errorf("digesting the files of the volume %s: %w", v.volume, err)
	}
	return parseFindListing(listing.stdout, sums.stdout)
}

// parseFindListing reads `find -printf '%U:%G %y %P\n'` and the sha256sum
// lines of the files outside .build/.
func parseFindListing(listing, sums string) ([]entry, map[string]string, error) {
	digests := map[string]string{}
	for line := range strings.Lines(sums) {
		sum, path, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "  ")
		if !ok {
			return nil, nil, fmt.Errorf("sha256sum printed %q", line)
		}
		digests[strings.TrimPrefix(strings.TrimPrefix(path, mountDir), "/")] = sum
	}
	var entries []entry
	contents := map[string]string{}
	for line := range strings.Lines(listing) {
		fields := strings.SplitN(strings.TrimSuffix(line, "\n"), " ", 3)
		if len(fields) != 3 {
			return nil, nil, fmt.Errorf("find printed %q", line)
		}
		owner, kind, path := fields[0], fields[1], fields[2]
		if path == "" {
			path = "."
		}
		entries = append(entries, entry{owner: owner, path: path})
		if path != "." && !underScratch(path) {
			contents[path] = strings.TrimSpace(kind + " " + digests[path])
		}
	}
	return entries, contents, nil
}

func contentChanges(before, after map[string]string) []change {
	var changes []change
	for path, content := range after {
		old, ok := before[path]
		switch {
		case !ok:
			changes = append(changes, change{status: "added", path: path})
		case old != content:
			changes = append(changes, change{status: "changed", path: path})
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			changes = append(changes, change{status: "removed", path: path})
		}
	}
	slices.SortFunc(changes, func(a, b change) int { return strings.Compare(a.path, b.path) })
	return changes
}

func (v *volumeDirectory) remove(ctx context.Context) {
	_, _ = command(context.WithoutCancel(ctx), "docker", "volume", "rm", "--force", v.volume)
}

func underScratch(path string) bool {
	return under(path, execution.ScratchDir)
}

func under(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+"/")
}

// assessTree sorts the changes into those outside .build/, which fail
// SC-00047, and the documented pass-through exception, and lists every entry
// not owned by the directory's owner.
func assessTree(owner string, entries []entry, changes []change) smokeresults.OwnedDirectory {
	o := smokeresults.OwnedDirectory{
		Owner:                 owner,
		Entries:               len(entries),
		EntriesByOwner:        map[string]int{},
		NotOwnedByOwner:       []string{},
		ChangesOutsideScratch: []string{},
		PassThroughExceptions: []string{},
	}
	for _, e := range entries {
		o.EntriesByOwner[e.owner]++
		if e.owner != owner {
			o.NotOwnedByOwner = append(o.NotOwnedByOwner, e.owner+" "+e.path)
		}
	}
	for _, c := range changes {
		path := strings.TrimSuffix(c.path, "/")
		switch {
		case underScratch(path):
		case under(path, passThroughException):
			o.PassThroughExceptions = append(o.PassThroughExceptions, c.String())
		default:
			o.ChangesOutsideScratch = append(o.ChangesOutsideScratch, c.String())
		}
	}
	return o
}
