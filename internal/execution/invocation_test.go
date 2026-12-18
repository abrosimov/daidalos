package execution

// ariadne-kadmou[defaults-the-caller-did-not-give|tests|kadmos://oikos/invariants/2026/10/INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give.md#Statement]

import (
	"testing"

	"github.com/stretchr/testify/require"
)

var testImage = Image{
	Java:                  "/i/jdk/home/bin/java",
	Tla2tools:             "/i/tla2tools/tla2tools.jar",
	CommunityModules:      "/i/community-modules/CommunityModules-deps.jar",
	ApalacheLauncher:      "/i/apalache/home/bin/apalache-mc",
	ApalacheConfig:        "/i/apalache-empty-config.json",
	Tlapm:                 "/i/tlapm/home/bin/tlapm",
	Quint:                 "/i/quint/quint-linux-amd64",
	QuintHome:             "/i/quint/quint-home",
	QuintApalacheLauncher: "/i/quint/quint-home/apalache-dist-0.62.4/apalache/bin/apalache-mc",
	LibraryPath:           map[Verifier]string{SANY: "/i/library-path/sany", TLC: "/i/library-path/tlc"},
}

var testScratch = Scratch{
	TmpDir:  "/m/.build/tmp/run",
	MetaDir: "/m/.build/states/run",
	OutDir:  "/m/.build/apalache-out",
}

func environment(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func options(injected []InjectedDefault) []string {
	var opts []string
	for _, d := range injected {
		opts = append(opts, d.Option)
	}
	return opts
}

func TestTheStartedCommandLineHoldsTheCallersArgumentsAndExactlyTheDefaultsTheCallerDidNotGive(t *testing.T) {
	const (
		java      = "/i/jdk/home/bin/java"
		tmpdir    = "-Djava.io.tmpdir=/m/.build/tmp/run"
		sanyLib   = "-DTLA-Library=/i/library-path/sany"
		tlcLib    = "-DTLA-Library=/i/library-path/tlc"
		tla2tools = "/i/tla2tools/tla2tools.jar"
		withCM    = "/i/tla2tools/tla2tools.jar:/i/community-modules/CommunityModules-deps.jar"
		apalache  = "/i/apalache/home/bin/apalache-mc"
		config    = "--config-file=/i/apalache-empty-config.json"
		outDir    = "--out-dir=/m/.build/apalache-out"
		tlapm     = "/i/tlapm/home/bin/tlapm"
	)
	tests := []struct {
		name         string
		verifier     Verifier
		args         []string
		env          map[string]string
		image        *Image
		wantPath     string
		wantArgs     []string
		wantEnv      []string
		wantInjected []string
	}{
		{
			name:         "SANY with no flag of the caller's",
			verifier:     SANY,
			args:         []string{"Spec.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, sanyLib, "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Spec.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-DTLA-Library", "-error-codes"},
		},
		{
			name:         "SANY with the caller's -error-codes",
			verifier:     SANY,
			args:         []string{"-error-codes", "Spec.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, sanyLib, "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Spec.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-DTLA-Library"},
		},
		{
			name:         "SANY with the caller's heap and temporary directory in JVM_ARGS",
			verifier:     SANY,
			args:         []string{"Spec.tla"},
			env:          map[string]string{"JVM_ARGS": " -Xmx4g  -Djava.io.tmpdir=/mine "},
			wantPath:     java,
			wantArgs:     []string{"-Xmx4g", "-Djava.io.tmpdir=/mine", sanyLib, "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Spec.tla"},
			wantInjected: []string{"-DTLA-Library", "-error-codes"},
		},
		{
			name:         "SANY with the caller's own library path in JVM_ARGS",
			verifier:     SANY,
			args:         []string{"Spec.tla"},
			env:          map[string]string{"JVM_ARGS": "-DTLA-Library=/mine"},
			wantPath:     java,
			wantArgs:     []string{"-DTLA-Library=/mine", tmpdir, "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Spec.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-error-codes"},
		},
		{
			name:         "SANY when the registry serves it nothing beyond its own modules",
			verifier:     SANY,
			args:         []string{"Spec.tla"},
			image:        &Image{Java: java, Tla2tools: tla2tools},
			wantPath:     java,
			wantArgs:     []string{tmpdir, "-cp", tla2tools, "tla2sany.SANY", "-error-codes", "Spec.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-error-codes"},
		},
		{
			name:         "TLC with a configuration",
			verifier:     TLC,
			args:         []string{"-config", "Counter.cfg", "Counter.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, tlcLib, "-cp", withCM, "tlc2.TLC", "-metadir", "/m/.build/states/run", "-noGenerateSpecTE", "-config", "Counter.cfg", "Counter.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-DTLA-Library", "-cp", "-metadir", "-noGenerateSpecTE"},
		},
		{
			name:         "TLC with the caller's metadata directory and trace exploration spec",
			verifier:     TLC,
			args:         []string{"-metadir", "mine", "-generateSpecTE", "Counter.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, tlcLib, "-cp", withCM, "tlc2.TLC", "-metadir", "mine", "-generateSpecTE", "Counter.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-DTLA-Library", "-cp"},
		},
		{
			name:         "TLC with the caller's -noGenerateSpecTE and a named dump",
			verifier:     TLC,
			args:         []string{"-simulate", "num=100", "-depth", "50", "-seed", "7", "-noGenerateSpecTE", "-dump", "dot,actionlabels", ".build/counter.dot", "Counter.tla"},
			env:          map[string]string{"JVM_ARGS": "-Xmx4g"},
			wantPath:     java,
			wantArgs:     []string{"-Xmx4g", tmpdir, tlcLib, "-cp", withCM, "tlc2.TLC", "-metadir", "/m/.build/states/run", "-simulate", "num=100", "-depth", "50", "-seed", "7", "-noGenerateSpecTE", "-dump", "dot,actionlabels", ".build/counter.dot", "Counter.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-DTLA-Library", "-cp", "-metadir"},
		},
		{
			name:         "the PlusCal translator",
			verifier:     PlusCal,
			args:         []string{"Counter.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, "-cp", tla2tools, "pcal.trans", "-nocfg", "-noold", "Counter.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-nocfg", "-noold"},
		},
		{
			name:         "the PlusCal translator with the caller's -nocfg",
			verifier:     PlusCal,
			args:         []string{"-nocfg", "-unixEOL", "Counter.tla"},
			wantPath:     java,
			wantArgs:     []string{tmpdir, "-cp", tla2tools, "pcal.trans", "-noold", "-nocfg", "-unixEOL", "Counter.tla"},
			wantInjected: []string{"-Djava.io.tmpdir", "-noold"},
		},
		{
			name:         "Apalache check",
			verifier:     Apalache,
			args:         []string{"check", "--length=5", "Spec.tla"},
			env:          map[string]string{"JVM_ARGS": "-Xmx4g"},
			wantPath:     apalache,
			wantArgs:     []string{"check", config, outDir, "--length=5", "Spec.tla"},
			wantEnv:      []string{"TMPDIR=/m/.build/tmp/run"},
			wantInjected: []string{"TMPDIR", "--config-file", "--out-dir"},
		},
		{
			name:         "Apalache version",
			verifier:     Apalache,
			args:         []string{"version"},
			wantPath:     apalache,
			wantArgs:     []string{"version", config, outDir},
			wantEnv:      []string{"TMPDIR=/m/.build/tmp/run"},
			wantInjected: []string{"TMPDIR", "--config-file", "--out-dir"},
		},
		{
			name:         "Apalache with a general option before the subcommand",
			verifier:     Apalache,
			args:         []string{"--debug", "typecheck", "Spec.tla"},
			wantPath:     apalache,
			wantArgs:     []string{config, outDir, "--debug", "typecheck", "Spec.tla"},
			wantEnv:      []string{"TMPDIR=/m/.build/tmp/run"},
			wantInjected: []string{"TMPDIR", "--config-file", "--out-dir"},
		},
		{
			name:         "Apalache with the caller's output directory and configuration",
			verifier:     Apalache,
			args:         []string{"simulate", "--out-dir", "mine", "--config-file=my.json", "Spec.tla"},
			wantPath:     apalache,
			wantArgs:     []string{"simulate", "--out-dir", "mine", "--config-file=my.json", "Spec.tla"},
			wantEnv:      []string{"TMPDIR=/m/.build/tmp/run"},
			wantInjected: []string{"TMPDIR"},
		},
		{
			name:     "Apalache with the caller's variables in place of the options",
			verifier: Apalache,
			args:     []string{"test", "Counter.tla", "PreLocked", "Release", "PostUnlocked"},
			env:      map[string]string{"OUT_DIR": "mine", "CONFIG_FILE": "my.json", "TMPDIR": "/tmp"},
			wantPath: apalache,
			wantArgs: []string{"test", "Counter.tla", "PreLocked", "Release", "PostUnlocked"},
		},
		{
			name:         "TLAPS",
			verifier:     TLAPS,
			args:         []string{"Counter_proof.tla"},
			wantPath:     tlapm,
			wantArgs:     []string{"--strict", "Counter_proof.tla"},
			wantInjected: []string{"--strict"},
		},
		{
			name:     "TLAPS with the caller's --strict",
			verifier: TLAPS,
			args:     []string{"--strict", "--threads", "2", "Counter_proof.tla"},
			wantPath: tlapm,
			wantArgs: []string{"--strict", "--threads", "2", "Counter_proof.tla"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			image := testImage
			if tt.image != nil {
				image = *tt.image
			}

			inv, err := Build(Request{Verifier: tt.verifier, Args: tt.args, Getenv: environment(tt.env), Image: image, Scratch: testScratch})

			require.NoError(t, err)
			require.Equal(t, tt.verifier, inv.Verifier)
			require.Equal(t, tt.args, inv.CallerArgs)
			require.Equal(t, tt.wantPath, inv.Path)
			require.Equal(t, tt.wantArgs, inv.Args)
			require.Equal(t, tt.wantEnv, inv.Env)
			require.Equal(t, tt.wantInjected, options(inv.Injected))
		})
	}
}

func TestEachVerifierInjectsTheDocumentedTableWhenTheCallerGivesNothing(t *testing.T) {
	tests := []struct {
		verifier Verifier
		want     []InjectedDefault
	}{
		{SANY, []InjectedDefault{
			{Option: "-Djava.io.tmpdir", Value: "/m/.build/tmp/run", Reason: reasonTmpdir},
			{Option: "-DTLA-Library", Value: "/i/library-path/sany", Reason: reasonLibraryPath},
			{Option: "-error-codes", Reason: reasonErrorCodes},
		}},
		{TLC, []InjectedDefault{
			{Option: "-Djava.io.tmpdir", Value: "/m/.build/tmp/run", Reason: reasonTmpdir},
			{Option: "-DTLA-Library", Value: "/i/library-path/tlc", Reason: reasonLibraryPath},
			{Option: "-cp", Value: "/i/community-modules/CommunityModules-deps.jar", Reason: reasonOverrides},
			{Option: "-metadir", Value: "/m/.build/states/run", Reason: reasonMetadir},
			{Option: "-noGenerateSpecTE", Reason: reasonNoSpecTE},
		}},
		{PlusCal, []InjectedDefault{
			{Option: "-Djava.io.tmpdir", Value: "/m/.build/tmp/run", Reason: reasonTmpdir},
			{Option: "-nocfg", Reason: reasonNoCfg},
			{Option: "-noold", Reason: reasonNoOld},
		}},
		{Apalache, []InjectedDefault{
			{Option: "TMPDIR", Value: "/m/.build/tmp/run", Reason: reasonApalacheTmp},
			{Option: "--config-file", Value: "/i/apalache-empty-config.json", Reason: reasonConfigFile},
			{Option: "--out-dir", Value: "/m/.build/apalache-out", Reason: reasonOutDir},
		}},
		{TLAPS, []InjectedDefault{
			{Option: "--strict", Reason: reasonStrict},
		}},
		{Quint, []InjectedDefault{
			{Option: "QUINT_HOME", Value: "/i/quint/quint-home", Reason: reasonQuintHome},
			{Option: "--server-endpoint", Value: "localhost:8822", Reason: reasonServer},
		}},
	}
	for _, tt := range tests {
		t.Run(string(tt.verifier), func(t *testing.T) {
			inv, err := Build(Request{Verifier: tt.verifier, Getenv: environment(nil), Image: testImage, Scratch: testScratch, ServerPort: "8822"})

			require.NoError(t, err)
			require.Equal(t, tt.want, inv.Injected)
		})
	}
}

func TestQuintStartsAServerOnlyForCompileAndVerifyAndNotWhenTheCallerNamesOne(t *testing.T) {
	tests := []struct {
		args       []string
		wantArgs   []string
		wantServer *Server
	}{
		{[]string{"typecheck", "a.qnt"}, []string{"typecheck", "a.qnt"}, nil},
		{[]string{"test", "a.qnt"}, []string{"test", "a.qnt"}, nil},
		{[]string{"run", "a.qnt"}, []string{"run", "a.qnt"}, nil},
		{[]string{"compile", "a.qnt"}, []string{"compile", "--server-endpoint=localhost:8822", "a.qnt"},
			&Server{Path: testImage.QuintApalacheLauncher, Args: []string{"server", "--port=8822"}, Port: "8822"}},
		{[]string{"verify", "a.qnt"}, []string{"verify", "--server-endpoint=localhost:8822", "a.qnt"},
			&Server{Path: testImage.QuintApalacheLauncher, Args: []string{"server", "--port=8822"}, Port: "8822"}},
		{[]string{"verify", "--server-endpoint=localhost:9000", "a.qnt"}, []string{"verify", "--server-endpoint=localhost:9000", "a.qnt"}, nil},
	}
	for _, tt := range tests {
		inv, err := Build(Request{Verifier: Quint, Args: tt.args, Getenv: environment(nil), Image: testImage, Scratch: testScratch, ServerPort: "8822"})

		require.NoError(t, err)
		require.Equal(t, testImage.Quint, inv.Path)
		require.Equal(t, tt.wantArgs, inv.Args)
		require.Equal(t, []string{"QUINT_HOME=/i/quint/quint-home"}, inv.Env)
		require.Equal(t, tt.wantServer, inv.Server, tt.args)
	}
}

func TestBuildRefusesAnUnknownVerifier(t *testing.T) {
	_, err := Build(Request{Verifier: "tlcc", Getenv: environment(nil), Image: testImage, Scratch: testScratch})

	require.ErrorContains(t, err, `"tlcc" names no verifier`)
}

func TestParseVerifierAcceptsEveryVerifierAndNothingElse(t *testing.T) {
	for _, v := range Verifiers {
		got, err := ParseVerifier(string(v))
		require.NoError(t, err)
		require.Equal(t, v, got)
	}
	_, err := ParseVerifier("tlcc")
	require.Error(t, err)
}

func TestOnlyQuintsCompileAndVerifyNeedTheApalacheServer(t *testing.T) {
	require.True(t, NeedsServer(Quint, []string{"compile", "m.qnt"}))
	require.True(t, NeedsServer(Quint, []string{"verify", "m.qnt"}))
	require.False(t, NeedsServer(Quint, []string{"run", "m.qnt"}))
	require.True(t, NeedsServer(Quint, []string{"--verbosity=1", "verify", "m.qnt"}))
	require.True(t, NeedsServer(Quint, []string{"--max-steps", "10", "verify", "m.qnt"}))
	require.False(t, NeedsServer(Quint, []string{"--version"}))
	require.False(t, NeedsServer(Apalache, []string{"check", "M.tla"}))
}
