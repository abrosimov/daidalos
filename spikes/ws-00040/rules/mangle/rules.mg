# The twenty rules of spikes/ws-00040, in Mangle. Each finding is
# finding(Rule, Severity, Subject, Detail). The facts are added to the store
# by mangle/main.go from the tab-separated files; every value is a string.
# The rule numbers match rules/RULES.md.

# ------------------------------------------------------------------ derived
evidenced(I) :- anchor(_, "tests", I, _, _, _).
evidenced(I) :- anchor(_, "evidences", I, _, _, _).

anchor_slug(S) :- anchor(S, _, _, _, _, _).

superseded(O, N) :- fm_link(N, "supersedes", O).
superseded(O, N) :- fm_link(O, "superseded_by", N).

superseded_tc(O, N) :- superseded(O, N).
superseded_tc(O, M) :- superseded(O, N), superseded_tc(N, M).

is_superseded(O) :- superseded(O, _).
current(N) :- note(N, _, S, H), S != "superseded", H != "graveyard", !is_superseded(N).

established(I) :- invariant(I, "checked", _), evidenced(I), current(I).

req_weak(R, I) :- fm_link(S, "covers", R), fm_link(S, "exercises", I), invariant(I, _, _), current(S), !established(I).

link(A, B) :- fm_link(A, _, B).
link(A, B) :- body_link(A, B).

decision(D) :- note(D, "decision", _, _), current(D).
decided(X) :- decision(D), link(D, X).
decided(X) :- decided(D), decision(D), link(D, X).

passed(C) :- run(_, C, "pass").
failed(C) :- run(_, C, "fail").

backed(H, C) :- claim(H, C, "invariant_checked", I), established(I).
backed(H, C) :- claim(H, C, "test_exists", S), anchor(S, "tests", _, _, _, _).
backed(H, C) :- claim(H, C, "run_passed", K), passed(K).
backed(H, C) :- claim(H, C, "counterexample_kept", K), kept_counterexample(K, _).

contradicted(H, C, W) :- claim(H, C, "run_passed", K), failed(K),
  W = fn:string:concat("observed run failed: ", K).
contradicted(H, C, W) :- claim(H, C, "invariant_checked", I), invariant(I, S, _), S != "checked",
  W = fn:string:concat("observed status ", S).

severity(S) :- invariant(I, _, S), current(I).
slug_file(S, F) :- anchor(S, _, _, _, F, _).

sev_total(S, T) :- invariant(I, _, S), current(I) |> do fn:group_by(S), let T = fn:count().
sev_checked_row(S, I) :- invariant(I, "checked", S), current(I).
sev_checked(S, K) :- sev_checked_row(S, I) |> do fn:group_by(S), let K = fn:count().
sev_checked_or_zero(S, K) :- sev_checked(S, K).
sev_checked_or_zero(S, 0) :- severity(S), !has_checked(S).
has_checked(S) :- sev_checked_row(S, _).

note_files(N, K) :- note_file(N, P) |> do fn:group_by(N), let K = fn:count().
slug_files(S, K) :- slug_file(S, F) |> do fn:group_by(S), let K = fn:count().
test_row(I, S, H, F, L) :- anchor(S, "tests", I, H, F, L).
test_count(I, K) :- test_row(I, S, H, F, L) |> do fn:group_by(I), let K = fn:count().
test_count_or_zero(I, K) :- test_count(I, K).
test_count_or_zero(I, 0) :- invariant(I, _, _), !has_test(I).
has_test(I) :- test_row(I, _, _, _, _).

# ----------------------------------------------------------------- findings
finding("R01", "blocking", I, "status checked, no tests or evidences anchor") :-
  invariant(I, "checked", _), current(I), !evidenced(I).
cex_tested(C) :- cex_regression(C, _).
finding("R02", "blocking", C, F) :-
  check_expect(C, "violation", _, _, "finding"), kept_counterexample(C, F), !cex_tested(C).
finding("R03", "warning", N, S) :- anchored_by(N, S), !anchor_slug(S).
finding("R04", "warning", N, S) :- anchor(S, _, N, _, _, _), note(N, _, _, _), !anchored_by(N, S).
is_note(N) :- note(N, _, _, _).
finding("R05", "blocking", S, T) :- anchor(S, _, T, _, _, _), !is_note(T).
finding("R06", "blocking", S, D) :- anchor(S, _, N, _, _, _), superseded_tc(N, M), current(M),
  D = fn:string:concat(N, " -> ", M).
finding("R07", "info", R, "reached by no current decision") :- requirement(R, _), current(R), !decided(R).
finding("R08", "blocking", N, "supersedes itself through a chain") :- superseded_tc(N, N).
finding("R09", "info", S, D) :- sev_total(S, T), sev_checked_or_zero(S, K),
  P = fn:div(fn:mult(K, 100), T),
  D = fn:string:concat(fn:number:to_string(K), "/", fn:number:to_string(T), "/", fn:number:to_string(P)).
finding("R10", "blocking", N, D) :- note_files(N, K), K > 1, D = fn:number:to_string(K).
finding("R11", "blocking", S, D) :- slug_files(S, K), K > 1, D = fn:number:to_string(K).
finding("R12", "warning", I, D) :- invariant(I, "checked", "critical"), current(I),
  test_count_or_zero(I, K), K < 2, D = fn:number:to_string(K).
finding("R13", "blocking", HC, D) :- claim(H, C, K, X), !backed(H, C),
  HC = fn:string:concat(H, "/", C), D = fn:string:concat(K, " ", X).
finding("R14", "blocking", HC, W) :- contradicted(H, C, W), HC = fn:string:concat(H, "/", C).
finding("R15", "blocking", C, P) :- check(C, _, "apalache", _, _, _), check_property(C, P, "temporal").
assumed_fair(C) :- assumption(C, "fairness", _).
finding("R16", "warning", C, P) :-
  check(C, U, _, _, M, _), spec_fairness(U, M, _), check_property(C, P, "temporal"), !assumed_fair(C).
finding("R17", "blocking", C, F) :- check_expect(C, "holding", _, _, _), kept_counterexample(C, F).
finding("R18", "warning", O, D) :- superseded(O, N), note(O, _, S, H), S != "superseded", H != "graveyard",
  D = fn:string:concat("status ", S, ", superseded by ", N).
finding("R19", "warning", R, I) :- req_weak(R, I), requirement(R, _), current(R).
finding("R20", "warning", W, I) :-
  note(W, "workstream", "done", _), fm_link(W, "verifies", I), invariant(I, _, _), !established(I).

# ------------------------------------------------------------------ queries
blocking(R, S, D) :- finding(R, "blocking", S, D).
any_blocking() :- blocking(_, _, _).
blocking_count(N) :- blocking(R, S, D) |> do fn:group_by(), let N = fn:count().
gate("accept", 0) :- !any_blocking().
gate("reject", N) :- blocking_count(N), N > 0.

missing(H, "claim not backed", C) :- claim(H, C, _, _), !backed(H, C).
missing(H, "claim contradicted", C) :- contradicted(H, C, _).
missing(H, "invariant not established", I) :- handoff_scope(H, "invariant", I), !established(I).
missing(H, "check without a passing run", K) :- handoff_scope(H, "check", K), !passed(K).
