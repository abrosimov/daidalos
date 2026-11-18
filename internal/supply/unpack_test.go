package supply

import (
	"archive/tar"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func unpackArchive(t *testing.T, members ...member) (string, error) {
	t.Helper()
	dir := t.TempDir()
	archive := filepath.Join(dir, "a.tar.gz")
	require.NoError(t, os.WriteFile(archive, tarGz(t, members...), 0o600))
	dest := filepath.Join(dir, "dest")
	require.NoError(t, os.Mkdir(dest, 0o755))
	return dest, unpack(archive, dest)
}

func TestUnpackKeepsSymlinksAndHardLinksInsideTheDestination(t *testing.T) {
	dest, err := unpackArchive(t,
		member{name: "./", typeflag: tar.TypeDir},
		member{name: "./jdk/legal/java.base/LICENSE", typeflag: tar.TypeReg, body: "licence"},
		member{name: "./jdk/legal/java.xml/LICENSE", typeflag: tar.TypeSymlink, linkname: "../java.base/LICENSE"},
		member{name: "./jdk/lib/copy", typeflag: tar.TypeLink, linkname: "jdk/legal/java.base/LICENSE"},
	)
	require.NoError(t, err)

	linked, err := os.ReadFile(filepath.Join(dest, "jdk", "legal", "java.xml", "LICENSE"))
	require.NoError(t, err)
	require.Equal(t, "licence", string(linked))
	copied, err := os.ReadFile(filepath.Join(dest, "jdk", "lib", "copy"))
	require.NoError(t, err)
	require.Equal(t, "licence", string(copied))
}

func TestUnpackRefusesAMemberThatWouldLeaveTheDestination(t *testing.T) {
	tests := []struct {
		name   string
		member member
		want   string
	}{
		{"a parent path", member{name: "../escape", typeflag: tar.TypeReg, body: "x"}, `member "../escape" lies outside the destination`},
		{"an absolute path", member{name: "/etc/escape", typeflag: tar.TypeReg, body: "x"}, `member "/etc/escape" lies outside the destination`},
		{"a symlink upwards", member{name: "jdk/link", typeflag: tar.TypeSymlink, linkname: "../../etc"}, `member "jdk/link" links to "../../etc", outside the destination`},
		{"an absolute symlink", member{name: "jdk/link", typeflag: tar.TypeSymlink, linkname: "/etc"}, `member "jdk/link" links to the absolute path "/etc"`},
		{"a hard link upwards", member{name: "jdk/link", typeflag: tar.TypeLink, linkname: "../etc/passwd"}, `member "../etc/passwd" lies outside the destination`},
		{"a device", member{name: "jdk/null", typeflag: tar.TypeChar}, `member "jdk/null" has tar type`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := unpackArchive(t, tt.member)
			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestUnpackRefusesAWriteThroughASymlinkThatClimbsOutOfTheDestination(t *testing.T) {
	_, err := unpackArchive(t,
		member{name: "a/b/up", typeflag: tar.TypeSymlink, linkname: ".."},
		member{name: "a/b/up/up2", typeflag: tar.TypeSymlink, linkname: ".."},
		member{name: "a/b/up/up2/up3", typeflag: tar.TypeSymlink, linkname: ".."},
		member{name: "a/b/up/up2/up3/escape", typeflag: tar.TypeReg, body: "x"},
	)

	require.Error(t, err)
}
