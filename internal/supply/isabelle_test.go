package supply

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestObserveIsabelleNamesTheLauncherTheJVMPolyMLAndTheHeaps(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"contrib/polyml-5.9.1/x86_64-linux/poly":         "poly",
		"heaps/polyml-5.9.1_x86_64_32-linux/Pure":        "pure",
		"heaps/polyml-5.9.1_x86_64_32-linux/log/Pure.db": "db",
		"etc/settings": "settings",
		"contrib/jdk-21/x86_64-linux/lib/server/libjvm.so": "jvm",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
	}

	obs, err := ObserveIsabelle(dir)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, obs.Print(&out))

	require.False(t, obs.IsabelleLauncher)
	require.Equal(t, []string{"contrib/jdk-21/x86_64-linux/lib/server/libjvm.so"}, obs.JVM)
	require.Equal(t, []string{"contrib/polyml-5.9.1/x86_64-linux/poly"}, obs.PolyML)
	require.ElementsMatch(t, []string{
		"heaps/polyml-5.9.1_x86_64_32-linux/Pure (4 bytes)",
		"heaps/polyml-5.9.1_x86_64_32-linux/log/Pure.db (2 bytes)",
	}, obs.Heaps)
	require.Equal(t, []string{"contrib/", "contrib/jdk-21/", "contrib/polyml-5.9.1/", "etc/", "etc/settings", "heaps/", "heaps/polyml-5.9.1_x86_64_32-linux/"}, obs.Entries)
	require.Contains(t, out.String(), "IsabelleInstall bin/isabelle: absent\n")
}

func TestObserveIsabelleFindsTheLauncher(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "bin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bin", "isabelle"), []byte("#!/bin/bash\n"), 0o755))

	obs, err := ObserveIsabelle(dir)

	require.NoError(t, err)
	require.True(t, obs.IsabelleLauncher)
	require.Empty(t, obs.JVM)
}
