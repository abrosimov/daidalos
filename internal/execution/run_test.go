package execution

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"

	"github.com/abrosimov/daidalos/internal/layout"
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

var runEnvironment = []string{"TMPDIR", "HOME", "ISABELLE_HOME_USER", JVMArgsVariable, "QUINT_HOME"}

func TestMain(m *testing.M) {
	if mode, ok := os.LookupEnv(fakeToolMode); ok {
		os.Exit(playFakeTool(mode))
	}
	if len(os.Args) == 3 && os.Args[1] == "server" && strings.HasPrefix(os.Args[2], "--port=") {
		os.Exit(serveFake(strings.TrimPrefix(os.Args[2], "--port=")))
	}
	if code, ok := os.LookupEnv(fakeToolExit); ok {
		for _, a := range os.Args[1:] {
			if endpoint, ok := strings.CutPrefix(a, "--server-endpoint="); ok {
				conn, err := net.Dial("tcp", endpoint)
				if err != nil {
					os.Exit(106)
				}
				_ = conn.Close()
			}
		}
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

// serveFake plays the Apalache server: it accepts connections on the port
// until it is killed.
func serveFake(port string) int {
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return 107
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			return 108
		}
		_ = conn.Close()
	}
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

// amd64Artefact is the pins.env lines of the linux/amd64 artefact of the pin
// whose keys start with prefix.
func amd64Artefact(prefix, url, digest string) string {
	return prefix + "_URL_linux_amd64=" + url + "\n" +
		prefix + "_SHA256_linux_amd64=" + digest + "\n" +
		prefix + "_ORIGIN_linux_amd64=release\n"
}

// fakeImage lays out the six pins as the image does, with the test binary in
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
	// Quint's binary is checked against its pin, so it is a copy of the test binary.
	self, err := os.Executable()
	require.NoError(t, err)
	quint, err := os.ReadFile(self)
	require.NoError(t, err)
	writeFile(t, filepath.Join(root, "quint", "quint-linux-amd64"), quint)
	require.NoError(t, os.Chmod(filepath.Join(root, "quint", "quint-linux-amd64"), 0o755))
	linkFakeTool(t, filepath.Join(root, "quint", "quint-home", "apalache-dist-0.62.4", "apalache", "bin", "apalache-mc"))

	const digest = "0000000000000000000000000000000000000000000000000000000000000000"
	set := "PINS=tla2tools apalache tlapm community-modules jdk quint\n" +
		amd64Artefact("TLA2TOOLS", "https://example.org/tla2tools.jar", sha(tla2tools)) +
		amd64Artefact("APALACHE", "https://example.org/apalache-0.62.4.tgz", digest) +
		amd64Artefact("TLAPM", "https://example.org/tlapm.tar.gz", digest) +
		"TLAPM_COMPONENTS=z3 isabelle\n" +
		"TLAPM_COMPONENT_Z3_PATH=tlapm/lib/z3\n" +
		"TLAPM_COMPONENT_Z3_SHA256=" + sha(z3) + "\n" +
		"TLAPM_COMPONENT_ISABELLE_PATH=tlapm/lib/Isabelle\n" +
		amd64Artefact("COMMUNITY_MODULES", "https://example.org/CommunityModules-deps.jar", sha(communityModules)) +
		amd64Artefact("JDK", "https://example.org/jdk.tar.gz", digest) +
		amd64Artefact("QUINT", "https://example.org/quint-linux-amd64", sha(quint)) +
		"QUINT_COMPONENTS=apalache\n" +
		"QUINT_COMPONENT_APALACHE_PATH=quint-home/apalache-dist-0.62.4\n" +
		amd64Artefact("QUINT_COMPONENT_APALACHE", "https://example.org/apalache.tgz", digest)
	reg := &registryv0.LibraryRegistry{Library: []*registryv0.Library{
		{Name: "standard-modules", Implicit: true, Pin: "tla2tools", Location: "tla2tools.jar!/tla2sany/StandardModules",
			Module: []*registryv0.Module{{Name: "Naturals", Tool: []registryv0.Tool{registryv0.Tool_TOOL_SANY, registryv0.Tool_TOOL_TLC}}}},
		{Name: "community-modules", Pin: "community-modules", Location: "CommunityModules-deps.jar!/",
			Module: []*registryv0.Module{{Name: "SequencesExt", Tool: []registryv0.Tool{registryv0.Tool_TOOL_TLC}}}},
	}}
	writeFile(t, filepath.Join(root, layout.PinsFile), []byte(set))
	text, err := prototext.Marshal(reg)
	require.NoError(t, err)
	writeFile(t, filepath.Join(root, layout.RegistryFile), text)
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

func TestRunStartsQuintWithItsHomeAndReachesNoServerForACommandThatNeedsNone(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")

	code, err := runner.Run(Quint, []string{"run", "--invariant=Inv", "spec.qnt"})

	require.NoError(t, err)
	require.Equal(t, 0, code)
	env, args := startedTool(t, stdout)
	require.Equal(t, filepath.Join(root, "quint", "quint-home"), env["QUINT_HOME"])
	require.Equal(t, []string{"run", "--invariant=Inv", "spec.qnt"}, args)
}

func TestRunStartsTheApalacheServerQuintVerifyReachesAndStopsItAfterwards(t *testing.T) {
	root := fakeImage(t)
	runner, stdout := fakeRunner(t, root, "0")

	code, err := runner.Run(Quint, []string{"verify", "--invariant=Inv", "spec.qnt"})

	// The fake Quint exits 106 when no server answers on the endpoint it is given.
	require.NoError(t, err)
	require.Equal(t, 0, code)
	_, args := startedTool(t, stdout)
	require.Len(t, args, 4)
	require.Equal(t, "verify", args[0])
	endpoint, ok := strings.CutPrefix(args[1], "--server-endpoint=localhost:")
	require.True(t, ok, args[1])
	_, err = net.Dial("tcp", "127.0.0.1:"+endpoint)
	require.Error(t, err, "the server still accepts connections after the run")
}

func TestRunRefusesQuintVerifyOfATemporalPropertyWithTheUsageCodeAndStartsNothing(t *testing.T) {
	for _, args := range [][]string{
		{"verify", "--temporal", "Live", "spec.qnt"},
		{"verify", "--temporal=Live", "spec.qnt"},
		{"--temporal=Live", "verify", "spec.qnt"},
		{"--temporal", "Live", "verify", "spec.qnt"},
		{"--max-steps", "10", "verify", "--temporal=Live", "spec.qnt"},
		{"verify", "--backend=tlc", "spec.qnt"},
		{"run", "--backend", "tlc", "spec.qnt"},
	} {
		root := fakeImage(t)
		runner, stdout := fakeRunner(t, root, "0")

		_, err := runner.Run(Quint, args)

		var refused *RefusedError
		require.ErrorAs(t, err, &refused, args)
		require.Equal(t, ExitUsage, refused.Code)
		require.ErrorContains(t, err, "D-078")
		require.Empty(t, printed(t, stdout))
	}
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
