package modeltemplate

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

var template = fstest.MapFS{
	".gitignore":         {Data: []byte(".build/\n"), Mode: 0o644},
	"Counter.tla":        {Data: []byte("---- MODULE Counter ----\n====\n"), Mode: 0o644},
	"Counter.cfg":        {Data: []byte("SPECIFICATION Spec\n"), Mode: 0o644},
	"spec/Locks.tla":     {Data: []byte("---- MODULE Locks ----\n====\n"), Mode: 0o640},
	"spec/deep/Note.txt": {Data: []byte("note\n"), Mode: 0o600},
}

// tree is every directory and file under dir, with a file's content.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			out[filepath.ToSlash(rel)+"/"] = ""
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			link, err := os.Readlink(p)
			out[filepath.ToSlash(rel)] = "-> " + link
			return err
		}
		data, err := os.ReadFile(p)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	}))
	return out
}

func templateTree() map[string]string {
	out := map[string]string{"spec/": "", "spec/deep/": ""}
	for name, f := range template {
		out[name] = string(f.Data)
	}
	return out
}

var templateFiles = []string{".gitignore", "Counter.cfg", "Counter.tla", "spec/Locks.tla", "spec/deep/Note.txt"}

func TestTheTemplateIsCopiedIntoAnEmptyDirectoryWithItsModes(t *testing.T) {
	target := t.TempDir()

	written, err := Copy(template, target)

	require.NoError(t, err)
	require.Equal(t, templateFiles, written)
	require.Equal(t, templateTree(), tree(t, target))
	info, err := os.Stat(filepath.Join(target, "spec", "Locks.tla"))
	require.NoError(t, err)
	require.Equal(t, fs.FileMode(0o640), info.Mode().Perm())
}

func TestAnAbsentTargetIsCreated(t *testing.T) {
	target := filepath.Join(t.TempDir(), "models", "counter")

	written, err := Copy(template, target)

	require.NoError(t, err)
	require.Equal(t, templateFiles, written)
	require.Equal(t, templateTree(), tree(t, target))
}

func TestFilesTheTemplateDoesNotWriteAndSharedDirectoriesDoNotStopTheCopy(t *testing.T) {
	target := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(target, "notes.md"), []byte("mine\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(target, "spec"), 0o755))

	_, err := Copy(template, target)

	require.NoError(t, err)
	want := templateTree()
	want["notes.md"] = "mine\n"
	require.Equal(t, want, tree(t, target))
}

func TestATargetHoldingAFileTheTemplateWouldWriteIsRefusedAndLeftUnchanged(t *testing.T) {
	tests := []struct {
		name     string
		prepare  func(t *testing.T, target string)
		occupied []string
	}{
		{name: "a file of the template", occupied: []string{"Counter.tla"}, prepare: func(t *testing.T, target string) {
			require.NoError(t, os.WriteFile(filepath.Join(target, "Counter.tla"), []byte("mine\n"), 0o644))
		}},
		{name: "a file in a directory of the template", occupied: []string{"spec/deep/Note.txt"}, prepare: func(t *testing.T, target string) {
			require.NoError(t, os.MkdirAll(filepath.Join(target, "spec", "deep"), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(target, "spec", "deep", "Note.txt"), []byte("mine\n"), 0o644))
		}},
		{name: "a file where the template has a directory", occupied: []string{"spec"}, prepare: func(t *testing.T, target string) {
			require.NoError(t, os.WriteFile(filepath.Join(target, "spec"), []byte("mine\n"), 0o644))
		}},
		{name: "a directory where the template has a file", occupied: []string{"Counter.cfg"}, prepare: func(t *testing.T, target string) {
			require.NoError(t, os.Mkdir(filepath.Join(target, "Counter.cfg"), 0o755))
		}},
		{name: "a symbolic link in place of a file", occupied: []string{".gitignore", "Counter.tla"}, prepare: func(t *testing.T, target string) {
			require.NoError(t, os.Symlink("elsewhere", filepath.Join(target, "Counter.tla")))
			require.NoError(t, os.WriteFile(filepath.Join(target, ".gitignore"), []byte("mine\n"), 0o644))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := t.TempDir()
			tt.prepare(t, target)
			before := tree(t, target)

			_, err := Copy(template, target)

			var occupied *OccupiedError
			require.ErrorAs(t, err, &occupied)
			require.Equal(t, tt.occupied, occupied.Paths)
			require.Equal(t, before, tree(t, target))
		})
	}
}

func TestTheRefusalNamesTheTargetAndEveryFileInTheWay(t *testing.T) {
	err := (&OccupiedError{Target: "/model", Paths: []string{".gitignore", "Counter.tla"}}).Error()

	require.Equal(t, "/model already holds .gitignore, Counter.tla, which the template would write; nothing was written, so that no file of yours is overwritten", err)
}

func TestATargetThatIsAFileIsAFailedCopy(t *testing.T) {
	target := filepath.Join(t.TempDir(), "model")
	require.NoError(t, os.WriteFile(target, nil, 0o644))

	_, err := Copy(template, target)

	require.ErrorContains(t, err, "is not a directory")
	var occupied *OccupiedError
	require.NotErrorAs(t, err, &occupied)
}

func TestAFailurePartWayRemovesWhatTheCopyWrote(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a read-only directory")
	}
	target := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(target, "notes.md"), []byte("mine\n"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(target, "spec"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(target, "spec", "deep"), 0o555))
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(target, "spec", "deep"), 0o755) })
	before := tree(t, target)

	_, err := Copy(template, target)

	require.ErrorContains(t, err, "creating spec/deep/Note.txt in "+target)
	require.Equal(t, before, tree(t, target))
}

// unreadableFile is the template with one file that cannot be opened.
type unreadableFile struct {
	fstest.MapFS
	name string
}

func (u unreadableFile) Open(name string) (fs.File, error) {
	if name == u.name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return u.MapFS.Open(name)
}

func TestAFailurePartWayRemovesATargetTheCopyCreated(t *testing.T) {
	parent := t.TempDir()
	target := filepath.Join(parent, "models", "counter")

	_, err := Copy(unreadableFile{MapFS: template, name: "spec/Locks.tla"}, target)

	require.ErrorContains(t, err, "opening the template's spec/Locks.tla")
	require.Empty(t, tree(t, parent))
}

func TestATemplateEntryThatIsNeitherAFileNorADirectoryStopsTheCopyBeforeAnyWrite(t *testing.T) {
	target := t.TempDir()

	_, err := Copy(fstest.MapFS{"A.tla": {Data: []byte("a\n")}, "B.tla": {Mode: fs.ModeSymlink}}, target)

	require.ErrorContains(t, err, "the template's B.tla is not a regular file or a directory")
	require.Empty(t, tree(t, target))
}
