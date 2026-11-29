"""facts.py OUT_DIR -- writes the worked example's facts (final state) and one variant per fires case.

Subjects named syn-* are synthetic; the template checks, files, digests and trace digest are those of the checkout."""
import os, sys, copy

C = "9c5f6d4a782276ce19d0c81dc86229d483497401"
INV, ASM, WS, DEC, PC = "syn-inv-1", "syn-asm-1", "syn-ws-1", "syn-dec-1", "syn-pc-1"
K1, K2 = "template:counter.mutex", "template:counter.mutex.no-lock"
MX = "template/Counter.tla#MutualExclusion"
SPEC = "template/Counter.tla#Spec"
TRACE = "df32ca1bac4bad385077126a58bfe8095d2d30cbbb425537c1ad31e0afb31696"
T = "go:example.org/counter.TestNoLockScenarioIsRefused"
DIG = {
    "template/Counter.tla": "8dcaeba89ab5c6df6558279962f9bc938a2b9a0945b990948895d527ea49698d",
    "template/Counter.cfg": "c006812ab04a534c2c5bbf521bc65ed8d9d6dd047611562c52dbb5a847d80822",
    "template/Counter_nolock.cfg": "6fb4eb30a9d50b3a6b76874b0d6a781f3a1bacb31a8ad4f64f47ee9b7b744b30",
}

base = {
    "src_snapshot": [("abrosimov/daidalos", C)],
    "src_runs_ingested": [("template",)],
    "src_testruns_ingested": [(C,)],
    "src_handoffs_ingested": [(WS,)],
    "file": [(p, k) for p, k in [("template/Counter.tla", "tla"), ("template/Counter.cfg", "tla-config"),
                                 ("template/Counter_nolock.cfg", "tla-config"), ("internal/counter/counter_test.go", "go-test")]],
    "file_digest": list(DIG.items()),
    "note": [(INV, "invariant", "checked"), (ASM, "assumption", "agreed"), (DEC, "decision", "accepted"),
             (WS, "workstream", "in-progress"), (PC, "problem-card", "open")],
    "note_retention": [(n, "active") for n in (INV, ASM, DEC, WS, PC)],
    "note_link": [(INV, "holds-under", ASM), (DEC, "decides", ASM), (WS, "verifies", INV)],
    "inv_kind": [(INV, "safety")],
    "inv_severity": [(INV, "critical")],
    "inv_predicate_stated": [(INV,)],
    "asm_kind": [(ASM, "fault-excluded")],
    "anchor": [("counter-mutual-exclusion", "evidences", INV), ("counter-no-lock-scenario-refused", "tests", INV)],
    "anchor_heading": [("counter-mutual-exclusion", "Statement"), ("counter-no-lock-scenario-refused", "Statement")],
    "anchor_on_definition": [("counter-mutual-exclusion", MX)],
    "anchor_on_test": [("counter-no-lock-scenario-refused", T)],
    "model_unit": [("template", "active")],
    "model_check": [(K1, "template", "tlc", "exhaustive", "template/Counter.tla"),
                    (K2, "template", "tlc", "exhaustive", "template/Counter.tla")],
    "model_check_expects_holding": [(K1, "holds")],
    "model_check_expects_violation": [(K2, "invariant-violated", "finding")],
    "model_check_violates": [(K2, MX)],
    "model_check_property": [(K1, MX, "invariant"), (K2, MX, "invariant")],
    "model_check_uses": [(K1, SPEC), (K2, SPEC)],
    "kept_cex": [(K2, "approved", "template/counterexamples/counter.mutex.no-lock.json", TRACE)],
    "run": [("syn-run-2", "template", "true")],
    "run_origin": [("syn-run-2", "ci")],
    "run_check": [("syn-run-2", K1, "pass"), ("syn-run-2", K2, "pass")],
    "run_kept": [("syn-run-2", K1, "not-applicable"), ("syn-run-2", K2, "matched")],
    "run_source": [("syn-run-2", p, d) for p, d in DIG.items()],
    "test": [(T, "go", "internal/counter/counter_test.go", "41")],
    "testrun": [("syn-testrun-1", "ci")],
    "testrun_snapshot": [("syn-testrun-1", C)],
    "testrun_result": [("syn-testrun-1", T, "pass")],
    "testrun_replayed": [("syn-testrun-1", T, K2, TRACE)],
    "handoff": [("H3", "formal-model-writer"), ("H5", "unit-test-writer"), ("H6", "code-reviewer")],
    "handoff_workstream": [("H3", WS), ("H5", WS), ("H6", WS)],
    "handoff_scope_note": [("H3", INV), ("H5", INV)],
    "handoff_scope_check": [("H3", K1), ("H3", K2)],
    "claim_note": [("H3/3", "H3", "inv-checked", INV), ("H6/1", "H6", "review-no-blocking", WS)],
    "claim_check": [("H3/1", "H3", "check-holds", K1), ("H3/2", "H3", "cex-kept", K2), ("H5/1", "H5", "cex-replayed", K2)],
    "claim_test": [("H5/2", "H5", "test-passes", T)],
    "ref_kind_checkable": [("safety", "invariant", "tlc"), ("safety", "invariant", "apalache"), ("safety", "temporal", "tlc"),
                           ("safety", "theorem", "tlaps"), ("bounded-response", "invariant", "tlc"),
                           ("bounded-response", "invariant", "apalache"), ("bounded-response", "temporal", "tlc"),
                           ("liveness", "temporal", "tlc"), ("liveness", "theorem", "tlaps")],
    "ref_kind_testable": [("safety",), ("bounded-response",)],
    "ref_asm_polarity": [("fairness", "restricts"), ("fault-excluded", "restricts"), ("bound", "restricts"), ("fault-admitted", "admits")],
    "ref_regression_required": [("finding", "model"), ("finding", "code"), ("contrast", "model"), ("witness", "model"), ("probe", "model")],
    "ref_claim_class": [(k, "evidential") for k in ("inv-checked", "check-holds", "check-violates-as-expected",
                        "cex-kept", "cex-replayed", "test-passes", "defect-confirmed")]
                       + [(k, "artefactual") for k in ("inv-stated", "inv-formalised", "inv-implemented",
                        "requirement-implemented", "assumption-proposed", "test-exists", "file-changed")]
                       + [("review-no-blocking", "attestation")],
}


def write(name, facts):
    d = os.path.join(sys.argv[1], name)
    os.makedirs(d, exist_ok=True)
    for f in os.listdir(d):
        os.remove(os.path.join(d, f))
    for rel, rows in facts.items():
        with open(os.path.join(d, rel + ".facts"), "w") as fh:
            for r in rows:
                fh.write("\t".join(r) + "\n")


def variant(**changes):
    f = copy.deepcopy(base)
    for k, v in changes.items():
        f[k] = v
    return f


write("final", base)
# rule 1 fires: the file changed after the run, so the run is stale
write("r1_stale_run", variant(file_digest=[(p, ("0" * 64 if p.endswith("Counter.tla") else d)) for p, d in DIG.items()]))
# rule 1 fires: the same, and the replay test no longer passes
write("r1_unevidenced", variant(file_digest=[(p, ("0" * 64 if p.endswith("Counter.tla") else d)) for p, d in DIG.items()],
                                testrun_result=[("syn-testrun-1", T, "fail")]))
# rule 1 warning: the assumption is still proposed (before D-9001)
write("r1_proposed_asm", variant(note=[(INV, "invariant", "checked"), (ASM, "assumption", "proposed"), (DEC, "decision", "proposed"),
                                       (WS, "workstream", "in-progress"), (PC, "problem-card", "open")]))
# rule 1 fires: liveness kind cannot be evidenced by an invariant check
write("r1_wrong_kind", variant(inv_kind=[(INV, "liveness")]))
# rule 1 undecided: runs of the unit not ingested, and no test evidence
write("r1_undecided", variant(src_runs_ingested=[], run=[], run_origin=[], run_check=[], run_kept=[], run_source=[],
                              testrun_result=[], testrun_replayed=[]))
# rule 2 fires: the counterexample was rewritten, the replay is of the old trace
write("r2_old_replay", variant(testrun_replayed=[("syn-testrun-1", T, K2, "1" * 64)]))
# rule 3 fires: a claim of a run that failed
write("r3_failed_run", variant(run_check=[("syn-run-2", K1, "fail"), ("syn-run-2", K2, "pass")]))
