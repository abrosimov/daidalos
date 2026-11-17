//go:build image

package imagetest

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

func inImage(t *testing.T, script string) string {
	t.Helper()
	out, err := docker(context.Background(), "run", "--rm", "--platform", platform, "--network", "none",
		"--entrypoint", "bash", image(), "-c", script)
	require.NoError(t, err, out)
	return out
}

// textName is where the licence directory keeps a text: under its base name,
// the member's for a jar member.
func textName(lt *pinsv0.LicenceText) string {
	if f := lt.GetRepositoryFile(); f != "" {
		return path.Base(f)
	}
	_, member, inJar := strings.Cut(lt.GetPath(), "!/")
	if inJar {
		return path.Base(member)
	}
	return path.Base(lt.GetPath())
}

// ariadne-kadmou[licence-directory-lists-every-pin|tests|kadmos://oikos/requirements/2026/10/REQ-00028-anyone-can-pull-it.md]
func TestTheLicenceDirectoryHoldsTheTextsOfThisRepositoryAndOfEveryPinAndComponent(t *testing.T) {
	listing := inImage(t, "cd /opt/daidalos/licenses && find . -type f -size +0 | sed 's|^\\./||' | sort")
	files := strings.Split(strings.TrimSpace(listing), "\n")
	present := func(name string) bool {
		return slices.ContainsFunc(files, func(f string) bool { return f == name || strings.HasPrefix(f, name+"/") })
	}

	require.True(t, present("daidalos/LICENSE"), listing)
	require.True(t, present("daidalos/NOTICE"), listing)
	for _, pin := range committedPins(t).GetPin() {
		for _, lt := range pin.GetLicenceText() {
			require.True(t, present(pin.GetName()+"/"+textName(lt)), "%s: %v\n%s", pin.GetName(), lt, listing)
		}
		for _, c := range pin.GetComponent() {
			for _, lt := range c.GetLicenceText() {
				require.True(t, present(pin.GetName()+"/"+c.GetName()+"/"+textName(lt)), "%s/%s: %v\n%s", pin.GetName(), c.GetName(), lt, listing)
			}
		}
	}
	for _, part := range []string{"tlapm/isabelle", "tlapm/polyml", "tlapm/gmp", "tlapm/z3", "tlapm/zenon", "tlapm/ls4", "jdk/legal"} {
		require.True(t, present(part), "%s\n%s", part, listing)
	}
	own, err := os.ReadFile(filepath.Join(repositoryRoot(t), "LICENSE"))
	require.NoError(t, err)
	require.Equal(t, string(own), inImage(t, "cat /opt/daidalos/licenses/daidalos/LICENSE"))
}
