% The twenty rules of spikes/ws-00040, in clingo. Each finding is
% finding(Rule, Severity, Subject, Detail). clingo builds no strings, so a
% subject or detail made of several parts is a tuple of fragments that
% bin/run_clingo.py concatenates when it prints the row. The rule numbers
% match rules/RULES.md.

#include "vocabulary.lp".

% ------------------------------------------------------------------ derived
% Level 1: an invariant some test or evidence anchor points at.
evidenced(I) :- anchor(_, "tests", I, _, _, _).
evidenced(I) :- anchor(_, "evidences", I, _, _, _).

anchor_slug(S) :- anchor(S, _, _, _, _, _).

superseded(O, N) :- fm_link(N, "supersedes", O).
superseded(O, N) :- fm_link(O, "superseded_by", N).

superseded_tc(O, N) :- superseded(O, N).
superseded_tc(O, M) :- superseded(O, N), superseded_tc(N, M).

is_superseded(O) :- superseded(O, _).
current(N) :- note(N, _, S, H), S != "superseded", H != "graveyard", not is_superseded(N).

% Level 2
established(I) :- invariant(I, "checked", _), evidenced(I), current(I).

% Level 3
req_weak(R, I) :- fm_link(S, "covers", R), fm_link(S, "exercises", I), invariant(I, _, _), current(S), not established(I).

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

contradicted(H, C, ("observed run failed: ", K)) :- claim(H, C, "run_passed", K), failed(K).
contradicted(H, C, ("observed status ", S)) :- claim(H, C, "invariant_checked", I), invariant(I, S, _), S != "checked".

severity(S) :- invariant(I, _, S), current(I).
slug_file(S, F) :- anchor(S, _, _, _, F, _).

% ----------------------------------------------------------------- findings
% R01 absence
finding("R01", "blocking", I, "status checked, no tests or evidences anchor") :-
    invariant(I, "checked", _), current(I), not evidenced(I).
% R02 absence
cex_tested(C) :- cex_regression(C, _).
finding("R02", "blocking", C, F) :-
    check_expect(C, "violation", _, _, "finding"), kept_counterexample(C, F), not cex_tested(C).
% R03 absence
finding("R03", "warning", N, S) :- anchored_by(N, S), not anchor_slug(S).
% R04 absence
finding("R04", "warning", N, S) :- anchor(S, _, N, _, _, _), note(N, _, _, _), not anchored_by(N, S).
% R05 absence
is_note(N) :- note(N, _, _, _).
finding("R05", "blocking", S, T) :- anchor(S, _, T, _, _, _), not is_note(T).
% R06 transitive
finding("R06", "blocking", S, (N, " -> ", M)) :- anchor(S, _, N, _, _, _), superseded_tc(N, M), current(M).
% R07 transitive
finding("R07", "info", R, "reached by no current decision") :- requirement(R, _), current(R), not decided(R).
% R08 transitive
finding("R08", "blocking", N, "supersedes itself through a chain") :- superseded_tc(N, N).
% R09 counting
finding("R09", "info", S, (K, "/", T, "/", K * 100 / T)) :-
    severity(S),
    T = #count { I : invariant(I, _, S), current(I) },
    K = #count { I : invariant(I, "checked", S), current(I) }.
% R10 counting
finding("R10", "blocking", N, K) :- note_file(N, _), K = #count { P : note_file(N, P) }, K > 1.
% R11 counting
finding("R11", "blocking", S, K) :- slug_file(S, _), K = #count { F : slug_file(S, F) }, K > 1.
% R12 counting
finding("R12", "warning", I, K) :-
    invariant(I, "checked", "critical"), current(I),
    K = #count { S, H, F, L : anchor(S, "tests", I, H, F, L) }, K < 2.
% R13 claim against observation
finding("R13", "blocking", (H, "/", C), (K, " ", X)) :- claim(H, C, K, X), not backed(H, C).
% R14 claim against observation
finding("R14", "blocking", (H, "/", C), W) :- contradicted(H, C, W).
% R15 tool policy
finding("R15", "blocking", C, P) :- check(C, _, "apalache", _, _, _), check_property(C, P, "temporal").
% R16 tool policy
assumed_fair(C) :- assumption(C, "fairness", _).
finding("R16", "warning", C, P) :-
    check(C, U, _, _, M, _), spec_fairness(U, M, _), check_property(C, P, "temporal"), not assumed_fair(C).
% R17 contradiction
finding("R17", "blocking", C, F) :- check_expect(C, "holding", _, _, _), kept_counterexample(C, F).
% R18 contradiction
finding("R18", "warning", O, ("status ", S, ", superseded by ", N)) :-
    superseded(O, N), note(O, _, S, H), S != "superseded", H != "graveyard".
% R19 three levels
finding("R19", "warning", R, I) :- req_weak(R, I), requirement(R, _), current(R).
% R20 two levels
finding("R20", "warning", W, I) :-
    note(W, "workstream", "done", _), fm_link(W, "verifies", I), invariant(I, _, _), not established(I).

% ------------------------------------------------------------------ queries
blocking(R, S, D) :- finding(R, "blocking", S, D).
any_blocking :- blocking(_, _, _).
% G1 acceptance gate
gate("accept", 0) :- not any_blocking.
gate("reject", N) :- N = #count { R, S, D : blocking(R, S, D) }, N > 0.
% M1 what is missing for one handoff
missing(H, "claim not backed", C) :- claim(H, C, _, _), not backed(H, C).
missing(H, "claim contradicted", C) :- contradicted(H, C, _).
missing(H, "invariant not established", I) :- handoff_scope(H, "invariant", I), not established(I).
missing(H, "check without a passing run", K) :- handoff_scope(H, "check", K), not passed(K).

#show finding/4.
#show gate/2.
#show missing/3.
