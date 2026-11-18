package supply

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

func pathText(p string) *pinsv0.LicenceText {
	return &pinsv0.LicenceText{Source: &pinsv0.LicenceText_Path{Path: p}}
}

func repositoryText(p string) *pinsv0.LicenceText {
	return &pinsv0.LicenceText{Source: &pinsv0.LicenceText_RepositoryFile{RepositoryFile: p}}
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
	}
}

func jarWith(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// installedTree lays out two installed pins as supply install leaves them: an
// unpacked JDK behind its home link, and a tool archive with a jar inside.
func installedTree(t *testing.T) (dest, repository string) {
	t.Helper()
	dest = t.TempDir()
	writeTree(t, filepath.Join(dest, "jdk", "jdk-25"), map[string]string{
		"NOTICE":                  "temurin notice",
		"legal/java.base/LICENSE": "gpl with classpath exception",
	})
	require.NoError(t, os.Mkdir(filepath.Join(dest, "jdk", "jdk-25", "legal", "java.xml"), 0o755))
	require.NoError(t, os.Symlink("../java.base/LICENSE", filepath.Join(dest, "jdk", "jdk-25", "legal", "java.xml", "LICENSE")))
	require.NoError(t, os.Symlink("jdk-25", filepath.Join(dest, "jdk", "home")))
	writeTree(t, filepath.Join(dest, "tool", "tool"), map[string]string{"doc/LICENSE": "bsd", "lib/README": "tool"})
	require.NoError(t, os.WriteFile(filepath.Join(dest, "tool", "tool", "lib", "bundled.jar"),
		jarWith(t, map[string]string{"License.txt": "mit", "META-INF/LICENSE.md": "epl"}), 0o644))
	repository = t.TempDir()
	writeTree(t, repository, map[string]string{"tool/back-end/COPYING": "lgpl"})
	return dest, repository
}

func assembled(t *testing.T, dest string) map[string]string {
	t.Helper()
	got := map[string]string{}
	root := filepath.Join(dest, "licenses")
	require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		require.NoError(t, err)
		require.True(t, info.Mode().IsRegular(), "%s is copied as a file", p)
		body, err := os.ReadFile(p)
		require.NoError(t, err)
		rel, err := filepath.Rel(root, p)
		require.NoError(t, err)
		got[filepath.ToSlash(rel)] = string(body)
		return nil
	}))
	return got
}

func TestAssembleCopiesEveryPinsAndComponentsLicenceTextsUnderTheirNames(t *testing.T) {
	dest, repository := installedTree(t)
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{
		{Name: "jdk", LicenceText: []*pinsv0.LicenceText{pathText("home/legal"), pathText("home/NOTICE")}},
		{
			Name:        "tool",
			LicenceText: []*pinsv0.LicenceText{pathText("tool/doc/LICENSE")},
			Component: []*pinsv0.Component{
				{Name: "bundled", LicenceText: []*pinsv0.LicenceText{
					pathText("tool/lib/bundled.jar!/License.txt"),
					pathText("tool/lib/bundled.jar!/META-INF/LICENSE.md"),
				}},
				{Name: "back-end", LicenceText: []*pinsv0.LicenceText{repositoryText("tool/back-end/COPYING")}},
			},
		},
	}}
	var log bytes.Buffer

	err := LicenceAssembler{Dest: dest, Repository: repository, Log: &log}.Assemble(set)

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"jdk/NOTICE":                  "temurin notice",
		"jdk/legal/java.base/LICENSE": "gpl with classpath exception",
		"jdk/legal/java.xml/LICENSE":  "gpl with classpath exception",
		"tool/LICENSE":                "bsd",
		"tool/bundled/License.txt":    "mit",
		"tool/bundled/LICENSE.md":     "epl",
		"tool/back-end/COPYING":       "lgpl",
	}, assembled(t, dest))
	require.Equal(t, strings.Join([]string{
		"LicenceText jdk from jdk:home/legal",
		"LicenceText jdk from jdk:home/NOTICE",
		"LicenceText tool from tool:tool/doc/LICENSE",
		"LicenceText tool/bundled from tool:tool/lib/bundled.jar!/License.txt",
		"LicenceText tool/bundled from tool:tool/lib/bundled.jar!/META-INF/LICENSE.md",
		"LicenceText tool/back-end from repository:tool/back-end/COPYING",
	}, "\n")+"\n", log.String())
}

func TestAssembleStopsWhenATextCannotBeCopied(t *testing.T) {
	tests := []struct {
		name string
		pin  *pinsv0.Pin
		want string
	}{
		{
			name: "a pin without a licence text",
			pin:  &pinsv0.Pin{Name: "tool"},
			want: "licence texts of tool: the pins file names none",
		},
		{
			name: "a component without a licence text",
			pin: &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{pathText("tool/doc/LICENSE")},
				Component: []*pinsv0.Component{{Name: "z3"}}},
			want: "licence texts of tool/z3: the pins file names none",
		},
		{
			name: "a path the artefact does not ship",
			pin:  &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{pathText("tool/COPYING")}},
			want: "licence texts of tool: path tool/COPYING:",
		},
		{
			name: "a jar member the jar does not hold",
			pin:  &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{pathText("tool/lib/bundled.jar!/LICENSE")}},
			want: "licence texts of tool: jar tool/lib/bundled.jar has no file LICENSE",
		},
		{
			name: "two texts under one name",
			pin: &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{
				pathText("tool/doc/LICENSE"), pathText("tool/lib/bundled.jar!/META-INF/LICENSE.md"), pathText("tool/doc/LICENSE"),
			}},
			want: "file exists",
		},
		{
			name: "a component name that is a path",
			pin: &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{pathText("tool/doc/LICENSE")},
				Component: []*pinsv0.Component{{Name: "../jdk", LicenceText: []*pinsv0.LicenceText{pathText("tool/doc/LICENSE")}}}},
			want: "the component's name is not a single path element",
		},
		{
			name: "a path through a link that leaves the pin's directory",
			pin:  &pinsv0.Pin{Name: "tool", LicenceText: []*pinsv0.LicenceText{pathText("escape/NOTICE")}},
			want: "licence texts of tool: path escape/NOTICE:",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest, repository := installedTree(t)
			require.NoError(t, os.Symlink("../jdk/jdk-25", filepath.Join(dest, "tool", "escape")))

			err := LicenceAssembler{Dest: dest, Repository: repository, Log: &bytes.Buffer{}}.Assemble(&pinsv0.PinSet{Pin: []*pinsv0.Pin{tt.pin}})

			require.ErrorContains(t, err, tt.want)
		})
	}
}
