# The core relations, three rules and the gate of spikes/ws-00041/vocabulary-v1.md, section 10, in Mangle
# syntax and the common Datalog subset of D-077. Run by run.sh; output in run.txt.

# core: notes
note_superseded(O, N) :- note_link(N, "supersedes", O).
note_superseded(O, N) :- note_link(O, "superseded-by", N).
note_is_superseded(O) :- note_superseded(O, N).
note_current(N) :- note(N, T, S), note_retention(N, "active"), S != "superseded", !note_is_superseded(N).
note_agreed(A) :- note(A, "assumption", "agreed"), note_current(A).
inv_holds_under(I, A) :- note_link(I, "holds-under", A).

# core: runs bound to the snapshot by source digests
file_exists(F) :- file(F, K).
run_bound(R) :- run_source(R, F, D).
run_stale(R) :- run_source(R, F, D), file_digest(F, E), D != E.
run_stale(R) :- run_source(R, F, D), !file_exists(F).
run_admissible(R) :- run_origin(R, "gate").
run_admissible(R) :- run_origin(R, "ci").
run_current(R) :- run(R, U, Ok), run_bound(R), run_admissible(R), !run_stale(R).
check_passed_now(C) :- run_check(R, C, "pass"), run_current(R).
check_failed_now(C) :- run_check(R, C, "fail"), run_current(R).

# core: test runs bound to the snapshot by commit
testrun_admissible(X) :- testrun(X, "ci").
testrun_admissible(X) :- testrun(X, "gate").
testrun_current(X) :- testrun_snapshot(X, K), src_snapshot(Repo, K), testrun_admissible(X).
test_passed_now(T) :- testrun_result(X, T, "pass"), testrun_current(X).

# core: evidence for an invariant
inv_property(I, P) :- anchor(S, "evidences", I), anchor_heading(S, "Statement"), anchor_on_definition(S, P).
inv_check_raw(I, C) :- inv_property(I, P), model_check_property(C, P, Role), model_check(C, U, Tool, Mode, M),
  model_unit(U, "active"), model_check_expects_holding(C, Class), check_passed_now(C),
  inv_kind(I, K), ref_kind_checkable(K, Role, Tool).
check_encodes(C, A) :- model_check_uses(C, F), anchor_on_definition(S, F), anchor(S, "implements", A), note(A, "assumption", St).
inv_check_overassumes(I, C) :- inv_check_raw(I, C), check_encodes(C, A), asm_kind(A, K), ref_asm_polarity(K, "restricts"), !inv_holds_under(I, A).
inv_check_underfaults(I, C) :- inv_check_raw(I, C), inv_holds_under(I, A), asm_kind(A, K), ref_asm_polarity(K, "admits"), !check_encodes(C, A).
inv_check_sound(I, C) :- inv_check_raw(I, C), !inv_check_overassumes(I, C), !inv_check_underfaults(I, C).
inv_rests_on_proposed(I) :- inv_holds_under(I, A), !note_agreed(A).
inv_test_evidence(I, T) :- anchor(S, "tests", I), anchor_heading(S, "Statement"), anchor_on_test(S, T), test_passed_now(T),
  inv_kind(I, K), ref_kind_testable(K).
inv_evidence_any(I) :- inv_check_sound(I, C).
inv_evidence_any(I) :- inv_test_evidence(I, T).
inv_evidenced(I) :- inv_evidence_any(I), !inv_rests_on_proposed(I).
inv_evidenced_provisionally(I) :- inv_evidence_any(I), inv_rests_on_proposed(I).

# core: counterexample regressions
cex_violates_inv(C, I) :- model_check_violates(C, P), inv_property(I, P).
cex_model_regressed(C, D) :- model_check_expects_violation(C, Class, K), kept_cex(C, "approved", F, D),
  run_kept(R, C, "matched"), run_check(R, C, "pass"), run_current(R).
cex_code_regressed(C, D, I) :- testrun_replayed(X, T, C, D), testrun_result(X, T, "pass"), testrun_current(X),
  anchor_on_test(S, T), anchor(S, "tests", I), anchor_heading(S, "Statement").

# ---------------------------------------------------------------- rule 1
evidence__declared_checked(I) :- note(I, "invariant", "checked"), note_current(I).
inv_unit(I, U) :- inv_property(I, P), model_check_property(C, P, Role), model_check(C, U, Tool, Mode, M).
inv_unobserved(I) :- inv_unit(I, U), !src_runs_ingested(U).
finding("inv.checked-unevidenced", "blocking", I, "declared checked; no sound, current evidence") :-
  evidence__declared_checked(I), !inv_evidenced(I), !inv_evidenced_provisionally(I), !inv_unobserved(I).
finding("inv.checked-provisional", "warning", I, A) :-
  evidence__declared_checked(I), inv_evidenced_provisionally(I), inv_holds_under(I, A), !note_agreed(A).
undecided("inv.checked-unevidenced", I, "runs") :-
  evidence__declared_checked(I), !inv_evidenced(I), !inv_evidenced_provisionally(I), inv_unobserved(I).

# ---------------------------------------------------------------- rule 2
regress__needs(C, L) :- model_check_expects_violation(C, Class, K), ref_regression_required(K, L).
regress__model_any(C) :- cex_model_regressed(C, D).
regress__unit_observed(C) :- model_check(C, U, Tool, Mode, M), src_runs_ingested(U).
testrun_ingested_now() :- src_snapshot(Repo, K), src_testruns_ingested(K).
finding("cex.no-model-regression", "blocking", C, "no current run matched the approved counterexample") :-
  regress__needs(C, "model"), !regress__model_any(C), regress__unit_observed(C).
undecided("cex.no-model-regression", C, "runs") :-
  regress__needs(C, "model"), !regress__model_any(C), !regress__unit_observed(C).
finding("cex.no-code-regression", "blocking", C, I) :-
  regress__needs(C, "code"), cex_model_regressed(C, D), cex_violates_inv(C, I), !cex_code_regressed(C, D, I), testrun_ingested_now().
undecided("cex.no-code-regression", C, "testruns") :-
  regress__needs(C, "code"), cex_model_regressed(C, D), cex_violates_inv(C, I), !cex_code_regressed(C, D, I), !testrun_ingested_now().

# ---------------------------------------------------------------- rule 3
claim_backed(C) :- claim_note(C, H, "inv-checked", I), inv_evidenced(I).
claim_backed(C) :- claim_check(C, H, "check-holds", K), check_passed_now(K).
claim_backed(C) :- claim_check(C, H, "cex-kept", K), kept_cex(K, "approved", F, D).
claim_backed(C) :- claim_check(C, H, "cex-replayed", K), cex_model_regressed(K, D), cex_code_regressed(K, D, I).
claim_backed(C) :- claim_test(C, H, "test-passes", T), test_passed_now(T).
claim_provisional(C) :- claim_note(C, H, "inv-checked", I), inv_evidenced_provisionally(I).
claim_contradicted(C, "a current run of the check failed") :- claim_check(C, H, "check-holds", K), check_failed_now(K).
claim_unobservable(C, "runs") :- claim_check(C, H, K, X), model_check(X, U, Tool, Mode, M), !src_runs_ingested(U).
claim_unobservable(C, "runs") :- claim_note(C, H, "inv-checked", I), inv_unobserved(I).
claim_unobservable(C, "testruns") :- claim_test(C, H, K, T), !testrun_ingested_now().
claims__unobservable(C) :- claim_unobservable(C, F).
claim_any(C, K) :- claim_note(C, H, K, X).
claim_any(C, K) :- claim_check(C, H, K, X).
claim_any(C, K) :- claim_test(C, H, K, X).
claim_any(C, K) :- claim_path(C, H, K, X).
claim_checkable(C, K) :- claim_any(C, K), ref_claim_class(K, "evidential").
claim_checkable(C, K) :- claim_any(C, K), ref_claim_class(K, "artefactual").
claims__contradicted(C) :- claim_contradicted(C, W).
finding("claim.unbacked", "blocking", C, K) :-
  claim_checkable(C, K), !claim_backed(C), !claim_provisional(C), !claims__unobservable(C), !claims__contradicted(C).
finding("claim.contradicted", "blocking", C, W) :- claim_contradicted(C, W).
undecided("claim.unbacked", C, F) :- claim_checkable(C, K), !claim_backed(C), claim_unobservable(C, F).

# ---------------------------------------------------------------- gate
gate__scope(W, X) :- handoff_workstream(H, W), handoff_scope_note(H, X).
gate__scope(W, X) :- handoff_workstream(H, W), handoff_scope_check(H, X).
gate__scope(W, C) :- handoff_workstream(H, W), claim_note(C, H, K, X).
gate__scope(W, C) :- handoff_workstream(H, W), claim_check(C, H, K, X).
gate__scope(W, C) :- handoff_workstream(H, W), claim_test(C, H, K, X).
gate__scope(W, K) :- gate__scope(W, I), cex_violates_inv(K, I).
gate__blocking(W) :- gate__scope(W, X), finding(R, "blocking", X, D).
gate__undecided(W) :- gate__scope(W, X), undecided(R, X, F).
gate__reviewed(W) :- claim_note(C, H, "review-no-blocking", W), handoff(H, "code-reviewer"), handoff_workstream(H, W).
gate__gated(W) :- handoff_workstream(H, W), src_handoffs_ingested(W).
gate(W, "reject") :- gate__gated(W), gate__blocking(W).
gate(W, "incomplete") :- gate__gated(W), !gate__blocking(W), gate__undecided(W).
gate(W, "incomplete") :- gate__gated(W), !gate__blocking(W), !gate__undecided(W), !gate__reviewed(W).
gate(W, "accept") :- gate__gated(W), !gate__blocking(W), !gate__undecided(W), gate__reviewed(W).
