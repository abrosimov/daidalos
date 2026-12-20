package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func archiveOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, text := range files {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(text)), Typeflag: tar.TypeReg}))
		_, err := tw.Write([]byte(text))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func TestOnlyTheLicenceFilesAtTheArchivesTopDirectoryAreTaken(t *testing.T) {
	files, err := rootLicences(archiveOf(t, map[string]string{
		"package/LICENSE":        "MIT\r\n",
		"package/LICENSE-APACHE": "Apache",
		"package/notice.md":      "notice",
		"package/src/LICENSE":    "nested",
		"package/README.md":      "readme",
		"package/licensing.go":   "code",
		"package/COPYING.LESSER": "lgpl",
	}))

	require.NoError(t, err)
	require.Equal(t, []namedText{{"COPYING.LESSER", "lgpl"}, {"LICENSE", "MIT\n"}, {"LICENSE-APACHE", "Apache"}, {"notice.md", "notice"}}, files)
}

func TestTheLinkedCratesAreTheNormalDependenciesWithoutProceduralMacros(t *testing.T) {
	build, dev := "build", "dev"
	dep := func(pkg string, kind *string) cargoDep {
		d := cargoDep{Pkg: pkg}
		d.DepKinds = append(d.DepKinds, struct {
			Kind *string `json:"kind"`
		}{Kind: kind})
		return d
	}
	var meta cargoMetadata
	for id, kind := range map[string]string{"root": "bin", "lib": "lib", "macro": "proc-macro", "builder": "lib", "tester": "lib", "deep": "lib"} {
		meta.Packages = append(meta.Packages, cargoPackage{ID: id, Targets: []cargoTarget{{Kind: []string{kind}}}})
	}
	meta.Resolve.Root = "root"
	meta.Resolve.Nodes = []cargoNode{
		{ID: "root", Deps: []cargoDep{dep("lib", nil), dep("macro", nil), dep("builder", &build), dep("tester", &dev)}},
		{ID: "lib", Deps: []cargoDep{dep("deep", nil)}},
	}

	require.Equal(t, map[string]bool{"root": true, "lib": true, "deep": true}, linkedFrom(meta))
}

func TestTheLinkedCratesAreTheUnionOverTheTargets(t *testing.T) {
	metaFor := func(only string) cargoMetadata {
		var meta cargoMetadata
		for _, id := range []string{"root", "common", only} {
			meta.Packages = append(meta.Packages, cargoPackage{ID: id, Source: "registry", Targets: []cargoTarget{{Kind: []string{"lib"}}}})
		}
		meta.Resolve.Root = "root"
		meta.Resolve.Nodes = []cargoNode{{ID: "root", Deps: []cargoDep{{Pkg: "common", DepKinds: []struct {
			Kind *string `json:"kind"`
		}{{}}}, {Pkg: only, DepKinds: []struct {
			Kind *string `json:"kind"`
		}{{}}}}}}
		return meta
	}

	var ids []string
	for _, p := range linkedPackages([]cargoMetadata{metaFor("x86-only"), metaFor("arm-only")}) {
		ids = append(ids, p.ID)
	}

	require.Equal(t, []string{"arm-only", "common", "root", "x86-only"}, ids)
}

func TestThePackageIdentifiersOfABinaryAreReadFromItsFileSystemAndItsBundle(t *testing.T) {
	data := []byte(`{"Dir":{"n":"@grpc+grpc-js@1.14.7","e":[]}} {"Dir":{"n":"chalk@4.1.2"}} __commonJS({"node_modules/.deno/minimatch@10.2.5/node_modules/x.js"`)
	var ids []string
	for _, re := range []*regexp.Regexp{vfsPackage, bundlePackage} {
		for _, m := range re.FindAllSubmatch(data, -1) {
			ids = append(ids, string(m[1]))
		}
	}

	require.Equal(t, []string{"@grpc+grpc-js@1.14.7", "chalk@4.1.2", "minimatch@10.2.5"}, ids)
}
