package judging

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/abrosimov/daidalos/internal/execution"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func templateManifest(t *testing.T) *modelv0.Manifest {
	t.Helper()
	var m modelv0.Manifest
	require.NoError(t, prototext.Unmarshal(templateManifestText(t), &m))
	return &m
}

// templateManifestText is the template's manifest as validation reads it.
func templateManifestText(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "template", "manifest.txtpb"))
	require.NoError(t, err)
	return data
}

func checkOf(t *testing.T, m *modelv0.Manifest, id string) *modelv0.Check {
	t.Helper()
	for _, c := range m.GetChecks() {
		if c.GetId() == id {
			return c
		}
	}
	require.Failf(t, "no such check", "%s", id)
	return nil
}

func TestEveryTemplateCheckRunsItsToolWithItsDeclaredModeModuleConfigurationAndOptions(t *testing.T) {
	const dir = "/model/.build/checks/ID"
	tests := []struct {
		id       string
		verifier execution.Verifier
		args     []string
	}{
		{"counter.parse", execution.SANY, []string{"Counter.tla"}},
		{"counter.translation", execution.PlusCal, []string{"Counter.tla"}},
		{"counter.mutex", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "1", "-config", "Counter.cfg", "Counter.tla"}},
		{"counter.mutex.no-lock", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "1", "-config", "Counter_nolock.cfg", "Counter.tla"}},
		{"counter.done.reachable", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "1", "-config", "Counter_done.cfg", "Counter.tla"}},
		{"counter.mutex.simulate", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "20261117", "-simulate", "num=1000", "-depth", "50", "-config", "Counter_sim.cfg", "Counter.tla"}},
		{"counter.apalache.typecheck", execution.Apalache, []string{"typecheck", "--out-dir=" + dir + "/apalache-out", "ApaCounterMin.tla"}},
		{"counter.apalache.mutex", execution.Apalache, []string{"check", "--cinit=CInit", "--inv=MutualExclusion", "--length=18",
			"--out-dir=" + dir + "/apalache-out", "ApaCounterMin.tla"}},
		{"counter.apalache.mutex.no-lock", execution.Apalache, []string{"check", "--cinit=CInitNoLock", "--inv=MutualExclusion", "--length=10",
			"--out-dir=" + dir + "/apalache-out", "ApaCounterMin.tla"}},
		{"counter.apalache.write", execution.Apalache, []string{"test", "--cinit=CInit", "--out-dir=" + dir + "/apalache-out",
			"ApaCounterMin.tla", "TestBefore", "TestAction", "TestAssertion"}},
		{"counter.proof", execution.TLAPS, []string{"Counter_proof.tla"}},
		{"counter.quint.typecheck", execution.Quint, []string{"typecheck", "counter.qnt"}},
		{"counter.quint.tests", execution.Quint, []string{"test", "counter.qnt", "--main=counterLock", "--max-samples=100", "--seed=20261207", "--verbosity=1"}},
		{"counter.quint.both-read", execution.Quint, []string{"test", "counter.qnt", "--main=counterNoLock", "--match=bothReadTest",
			"--max-samples=1", "--seed=20261207", "--verbosity=1"}},
		{"counter.quint.simulate", execution.Quint, []string{"run", "counter.qnt", "--backend=rust", "--n-threads=1", "--main=counterLock",
			"--max-steps=30", "--max-samples=1000", "--seed=20261207", "--verbosity=1", "--out-itf=" + dir + "/trace.itf.json", "--invariants", "MutualExclusion"}},
		{"counter.quint.mutex", execution.Quint, []string{"verify", "counter.qnt", "--main=counterLock", "--max-steps=18", "--verbosity=1",
			"--out-itf=" + dir + "/trace.itf.json", "--invariants", "MutualExclusion", "TypeOK"}},
		{"counter.quint.mutex.no-lock", execution.Quint, []string{"verify", "counter.qnt", "--main=counterNoLock", "--max-steps=10", "--verbosity=1",
			"--out-itf=" + dir + "/trace.itf.json", "--invariants", "MutualExclusion"}},
		{"counter.quint.done.reachable", execution.Quint, []string{"run", "counter.qnt", "--backend=rust", "--n-threads=1", "--main=counterLock",
			"--max-steps=30", "--max-samples=100", "--seed=20261207", "--verbosity=1", "--out-itf=" + dir + "/trace.itf.json", "--invariants", "NeverAllDone"}},
		{"counter.quint.translation", execution.Quint, []string{"compile", "counter.qnt", "--target=tlaplus", "--main=counterLock",
			"--invariant=MutualExclusion", "--temporal=FairTermination,Termination", "--verbosity=1"}},
		{"counter.quint.termination", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "1", "-config", "counterLock.cfg", "counterLock.tla"}},
		{"counter.quint.termination.unfair", execution.TLC, []string{"-tool", "-dumpTrace", "json", dir + "/trace.json",
			"-workers", "1", "-fp", "1", "-seed", "1", "-config", "counterLock_unfair.cfg", "counterLock.tla"}},
	}
	m := templateManifest(t)
	require.Len(t, tests, len(m.GetChecks()))
	snapshot := &Snapshot{Dir: "/model/.build/snapshot", SearchPath: []string{"/model/.build/snapshot"}}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			inv, err := invocation(checkOf(t, m, tt.id), snapshot, dir)

			require.NoError(t, err)
			require.Equal(t, tt.verifier, inv.Verifier)
			require.Equal(t, tt.args, inv.Args)
			require.Equal(t, 900*time.Second, inv.Deadline)
			require.Empty(t, inv.Heap)
			if tt.verifier == execution.PlusCal {
				require.Equal(t, dir+"/translation", inv.Dir, "the translator rewrites a copy, never the snapshot")
			} else {
				require.Equal(t, snapshot.Dir, inv.Dir)
			}
		})
	}
}

func TestACheckRunsWithItsWorkersHeapTimeoutAndStateGraph(t *testing.T) {
	c := &modelv0.Check{Id: "big", Tool: modelv0.Tool_TOOL_TLC, Mode: modelv0.Mode_MODE_EXHAUSTIVE, Module: "spec/Big.tla", Config: "spec/Big.cfg",
		Expect: holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS), Workers: proto.Uint32(8), Heap: "8g", Timeout: proto.Uint32(3600), DumpDot: true}

	inv, err := invocation(c, &Snapshot{Dir: "/m"}, "/m/.build/checks/big")

	require.NoError(t, err)
	require.Equal(t, []string{"-tool", "-dumpTrace", "json", "/m/.build/checks/big/trace.json", "-workers", "8", "-fp", "1", "-seed", "1",
		"-dump", "dot", "/m/.build/checks/big/state-graph.dot", "-config", "spec/Big.cfg", "spec/Big.tla"}, inv.Args)
	require.Equal(t, "8g", inv.Heap)
	require.Equal(t, time.Hour, inv.Deadline)
}

func TestAnExpectedViolationAndASimulationRunWithOneWorkerWhateverTheyDeclare(t *testing.T) {
	contrast := tlcCheck(violation(modelv0.ViolationClass_VIOLATION_CLASS_INVARIANT_VIOLATED, "MutualExclusion"))
	contrast.Workers = proto.Uint32(4)
	simulation := tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS))
	simulation.Mode, simulation.Workers = modelv0.Mode_MODE_SIMULATE, proto.Uint32(4)
	holds := tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS))
	holds.Workers = proto.Uint32(4)

	require.Equal(t, uint32(1), Workers(contrast))
	require.Equal(t, uint32(1), Workers(simulation))
	require.Equal(t, uint32(4), Workers(holds))
	require.Equal(t, uint32(1), Workers(tlcCheck(holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS))))
}

func TestAnApalacheCheckPassesEveryOptionItDeclares(t *testing.T) {
	c := &modelv0.Check{Id: "a", Tool: modelv0.Tool_TOOL_APALACHE, Mode: modelv0.Mode_MODE_SIMULATE, Module: "Apa.tla",
		Expect: holding(modelv0.HoldingClass_HOLDING_CLASS_HOLDS), Heap: "2g",
		Apalache: &modelv0.ApalacheOptions{Init: "Init2", Next: "Next2", Cinit: "CInit", Inv: []string{"A", "B"},
			Temporal: []string{"Live"}, Length: proto.Uint32(7), MaxRun: proto.Uint32(3), Deadlock: proto.Bool(false)}}

	inv, err := invocation(c, &Snapshot{Dir: "/m"}, "/c")

	require.NoError(t, err)
	require.Equal(t, []string{"simulate", "--init=Init2", "--next=Next2", "--cinit=CInit", "--inv=A,B", "--temporal=Live",
		"--length=7", "--max-run=3", "--no-deadlock", "--out-dir=/c/apalache-out", "Apa.tla"}, inv.Args)
	require.Equal(t, "2g", inv.Heap)
}
