package execution

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/layout"
	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

// The test binary stands in for java, apalache-mc and tlapm: started with
// fakeToolExit set, it prints the variables of runEnvironment and its
// arguments, and exits with its value; with fakeToolMode set, it plays the
// part that mode names instead.
const (
	fakeToolExit = "DAIDALOS_FAKE_TOOL_EXIT"
	fakeToolMode = "DAIDALOS_FAKE_TOOL_MODE"
)

var runEnvironment = []string{"TMPDIR", "HOME", "ISABELLE_HOME_USER", JVMArgsVariable}

func TestMain(m *testing.M) {
	if mode, ok := os.LookupEnv(fakeToolMode); ok {
		os.Exit(playFakeTool(mode))
	}
	if code, ok := os.LookupEnv(fakeToolExit); ok {
		for _, name := range runEnvironment {
			fmt.Println(name + "=" + os.Getenv(name))
		}
		fmt.Println(strings.Join(os.Args[1:], "\n"))
		n, err := strconv.Atoi(code)
		if err != nil {
			os.Exit(100)
		}
		os.Exit(n)
	}
	os.Exit(m.Run())
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, data, 0o644))
}

func linkFakeTool(t *testing.T, path string) {
	t.Helper()
	self, err := os.Executable()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.Symlink(self, path))
}

func unpackedPin(t *testing.T, root, pin, top string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(root, pin, top), 0o755))
	require.NoError(t, os.Symlink(top, filepath.Join(root, pin, layout.HomeLink)))
}

func amd64Artefact(url string, digest string) []*pinsv0.Artefact {
	return []*pinsv0.Artefact{{Platform: pinsv0.Platform_PLATFORM_LINUX_AMD64, Url: url, Sha256: digest}}
}

// fakeImage lays out the five pins as the image does, with the test binary in
// place of each launcher, and returns the root.
func fakeImage(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	tla2tools := []byte("tla2tools bytes")
	communityModules := []byte("community modules bytes")
	z3 := []byte("z3 bytes")
	writeFile(t, filepath.Join(root, "tla2tools", "tla2tools.jar"), tla2tools)
	writeFile(t, filepath.Join(root, "community-modules", "CommunityModules-deps.jar"), communityModules)
	unpackedPin(t, root, "jdk", "jdk-25")
	linkFakeTool(t, filepath.Join(root, "jdk", "jdk-25", "bin", "java"))
	unpackedPin(t, root, "apalache", "apalache-0.62.4")
	linkFakeTool(t, filepath.Join(root, "apalache", "apalache-0.62.4", "bin", "apalache-mc"))
	unpackedPin(t, root, "tlapm", "tlapm")
	linkFakeTool(t, filepath.Join(root, "tlapm", "tlapm", "bin", "tlapm"))
	writeFile(t, filepath.Join(root, "tlapm", "tlapm", "lib", "z3"), z3)

	const digest = "0000000000000000000000000000000000000000000000000000000000000000"
	set := &pinsv0.PinSet{Pin: []*pinsv0.Pin{
		{Name: "tla2tools", Artefact: amd64Artefact("https://example.org/tla2tools.jar", sha(tla2tools))},
		{Name: "apalache", Artefact: amd64Artefact("https://example.org/apalache-0.62.4.tgz", digest)},
		{Name: "tlapm", Artefact: amd64Artefact("https://example.org/tlapm.tar.gz", digest),
			Component: []*pinsv0.Component{
				{Name: "z3", Path: "tlapm/lib/z3", Sha256: sha(z3)},
				{Name: "isabelle", Path: "tlapm/lib/Isabelle"},
			}},
		{Name: "community-modules", Artefact: amd64Artefact("https://example.org/CommunityModules-deps.jar", sha(communityModules))},
		{Name: "jdk", Artefact: amd64Artefact("https://example.org/jdk.tar.gz", digest)},
	}}
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "standard-modules", Implicit: true, Pin: "tla2tools", Location: "tla2tools.jar!/tla2sany/StandardModules",
			Module: []*registryv0.Module{{Name: "Naturals", Tool: []registryv0.Tool{registryv0.Tool_TOOL_SANY, registryv0.Tool_TOOL_TLC}}}},
		{Name: "community-modules", Pin: "community-modules", Location: "CommunityModules-deps.jar!/",
			Module: []*registryv0.Module{{Name: "SequencesExt", Tool: []registryv0.Tool{registryv0.Tool_TOOL_TLC}}}},
	}}
	for name, msg := range map[string]proto.Message{layout.PinsFile: set, layout.RegistryFile: reg} {
		text, err := prototext.Marshal(msg)
		require.NoError(t, err)
		writeFile(t, filepath.Join(root, name), text)
	}
	return root
}

func fakeRunner(t *testing.T, root, exit string) (*Runner, *os.File) {
	t.Helper()
	stdout, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stdout.Close() })
	return &Runner{
		Root:     root,
		Platform: "linux/amd64",
		WorkDir:  t.TempDir(),
		Environ:  append(os.Environ(), fakeToolExit+"="+exit, "TMPDIR=", JVMArgsVariable+"="),
		Stdout:   stdout,
		Stderr:   os.Stderr,
	}, stdout
}

func printed(t *testing.T, stdout *os.File) string {
	t.Helper()
	data, err := os.ReadFile(stdout.Name())
	require.NoError(t, err)
	return string(data)
}

// startedTool is what the fake tool printed: the run environment it saw, and
// its arguments.
func startedTool(t *testing.T, stdout *os.File) (map[string]string, []string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(printed(t, stdout), "\n"), "\n")
	require.GreaterOrEqual(t, len(lines), len(runEnvironment), "the fake tool printed %q", lines)
	env := map[string]string{}
	for _, kv := range lines[:len(runEnvironment)] {
		name, value, _ := strings.Cut(kv, "=")
		env[name] = value
	}
	return env, lines[len(runEnvironment):]
}

func TestRunStartsTLCWithTheDefaultsInTheWorkingDirectoryAndReturnsItsExitStatus(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "12")

	code, err := runner.Run(TLC, []string{"-config", "Counter.cfg", "Counter.tla"})

	require.NoError(t, err)
	require.Equal(t, 12, code)
	_, args := startedTool(t, stdout)
	scratch := filepath.Join(runner.WorkDir, ScratchDir)
	require.Len(t, args, 11)
	tmp := strings.TrimPrefix(args[0], "-Djava.io.tmpdir=")
	require.Equal(t, filepath.Join(scratch, "tmp"), filepath.Dir(tmp))
	require.Equal(t, []string{
		"-DTLA-Library=" + filepath.Join(root, "library-path", "tlc"),
		"-cp", filepath.Join(root, "tla2tools", "tla2tools.jar") + ":" + filepath.Join(root, "community-modules", "CommunityModules-deps.jar"),
		"tlc2.TLC",
		"-metadir", filepath.Join(scratch, "states", filepath.Base(tmp)),
		"-noGenerateSpecTE",
		"-config", "Counter.cfg", "Counter.tla",
	}, args[1:])
	require.NoDirExists(t, tmp, "the run's temporary directory is removed when the tool ends")
}

func TestRunGivesSANYNoLibraryPathWhenTheRegistryServesItNothingBeyondItsOwnModules(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")

	code, err := runner.Run(SANY, []string{"Spec.tla"})

	require.NoError(t, err)
	require.Equal(t, 0, code)
	_, args := startedTool(t, stdout)
	require.Equal(t, []string{"-cp", filepath.Join(root, "tla2tools", "tla2tools.jar"), "tla2sany.SANY", "-error-codes", "Spec.tla"}, args[1:])
}

func TestRunPutsTheModulePathBeforeTheRegistrysLibraryPath(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")
	runner.ModulePath = []string{"/model/spec", "/model/probes"}

	_, err := runner.Run(TLC, []string{"MC.tla"})

	require.NoError(t, err)
	_, args := startedTool(t, stdout)
	require.Equal(t, "-DTLA-Library=/model/spec:/model/probes:"+filepath.Join(root, "library-path", "tlc"), args[1])
}

func TestRunGivesSANYTheModulePathAloneWhenTheRegistryServesItNothingBeyondItsOwnModules(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")
	runner.ModulePath = []string{"/model/spec"}

	_, err := runner.Run(SANY, []string{"/model/spec/Graph.tla"})

	require.NoError(t, err)
	_, args := startedTool(t, stdout)
	require.Equal(t, "-DTLA-Library=/model/spec", args[1])
}

func TestRunStartsApalacheThroughItsLauncherWithATemporaryDirectoryUnderScratch(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")

	code, err := runner.Run(Apalache, []string{"check", "Spec.tla"})

	require.NoError(t, err)
	require.Equal(t, 0, code)
	env, args := startedTool(t, stdout)
	scratch := filepath.Join(runner.WorkDir, ScratchDir)
	require.Equal(t, filepath.Join(scratch, "tmp"), filepath.Dir(env["TMPDIR"]))
	require.Equal(t, []string{
		"check",
		"--config-file=" + filepath.Join(root, layout.ApalacheEmptyConfig),
		"--out-dir=" + filepath.Join(scratch, "apalache-out"),
		"Spec.tla",
	}, args)
}

func TestAHeapOutranksTheCallersJVMOptionsForTheJavaToolsAndApalachesLauncher(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")
	runner.Environ = append(runner.Environ, JVMArgsVariable+"=-Xss4m -Xmx1g")
	runner.Heap = "4g"

	_, err := runner.Run(TLC, []string{"Spec.tla"})

	require.NoError(t, err)
	_, args := startedTool(t, stdout)
	require.Equal(t, []string{"-Xss4m", "-Xmx1g", "-Xmx4g"}, args[:3])

	runner, stdout = fakeRunner(t, root, "0")
	runner.Heap = "512m"

	_, err = runner.Run(Apalache, []string{"check", "Spec.tla"})

	require.NoError(t, err)
	env, _ := startedTool(t, stdout)
	require.Equal(t, "-Xmx512m", env[JVMArgsVariable])
}

func TestTheToolRunsInItsOwnDirectoryWhileTheScratchStaysUnderTheWorkingDirectory(t *testing.T) {
	runner, _ := fakeToolRunner(t, modeBecomeOwner)
	runner.ToolDir = t.TempDir()

	code, err := runner.Run(TLAPS, nil)

	require.NoError(t, err)
	require.Equal(t, 0, code)
	require.FileExists(t, filepath.Join(runner.ToolDir, "created"))
	require.NoFileExists(t, filepath.Join(runner.WorkDir, "created"))
	require.DirExists(t, filepath.Join(runner.WorkDir, ScratchDir, "home"))
}

func TestRunRefusesAJarThatDoesNotMatchItsPinAndStartsNoTool(t *testing.T) {
	root := fakeImage(t)
	jar := filepath.Join(root, "tla2tools", "tla2tools.jar")
	require.NoError(t, os.WriteFile(jar, []byte("another jar"), 0o644))
	runner, stdout := fakeRunner(t, root, "0")

	_, err := runner.Run(TLC, []string{"Counter.tla"})

	var mismatch *PinMismatchError
	require.True(t, errors.As(err, &mismatch), "%v", err)
	require.Equal(t, ExitPinMismatch, ExitCodeOf(err))
	require.Equal(t, "tla2tools", mismatch.Pin)
	require.Equal(t, jar, mismatch.File)
	require.Equal(t, sha([]byte("another jar")), mismatch.Got)
	require.Contains(t, err.Error(), jar)
	require.Empty(t, printed(t, stdout))
}

func TestRunRefusesAComponentThatDoesNotMatchItsPin(t *testing.T) {
	root := fakeImage(t)
	z3 := filepath.Join(root, "tlapm", "tlapm", "lib", "z3")
	require.NoError(t, os.WriteFile(z3, []byte("another z3"), 0o755))
	runner, stdout := fakeRunner(t, root, "0")

	_, err := runner.Run(TLAPS, []string{"Counter_proof.tla"})

	var mismatch *PinMismatchError
	require.True(t, errors.As(err, &mismatch), "%v", err)
	require.Equal(t, z3, mismatch.File)
	require.Empty(t, printed(t, stdout))
}

func TestRunRefusesAMissingJarAndNamesIt(t *testing.T) {
	root := fakeImage(t)
	jar := filepath.Join(root, "community-modules", "CommunityModules-deps.jar")
	require.NoError(t, os.Remove(jar))
	runner, stdout := fakeRunner(t, root, "0")

	_, err := runner.Run(TLC, []string{"Counter.tla"})

	require.ErrorContains(t, err, jar)
	require.Equal(t, ExitPinMismatch, ExitCodeOf(err))
	require.Empty(t, printed(t, stdout))
}

func TestRunDoesNotCheckThePinsOfOtherVerifiers(t *testing.T) {
	root := fakeImage(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, "tlapm", "tlapm", "lib", "z3"), []byte("another z3"), 0o755))
	runner, _ := fakeRunner(t, root, "0")

	code, err := runner.Run(PlusCal, []string{"Counter.tla"})

	require.NoError(t, err)
	require.Equal(t, 0, code)
}
