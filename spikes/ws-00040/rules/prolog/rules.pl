% The twenty rules of spikes/ws-00040, in SWI-Prolog with tabling. Each
% finding is finding(Rule, Severity, Subject, Detail). The rule numbers match
% rules/RULES.md. The facts are loaded into user by load.pl.

:- table superseded_tc/2, finding/4, missing/3.
% R07 asks decided(R) for one requirement at a time. Variant tabling would
% build a table per requirement, each the whole closure again (Q8: more than
% 300 s at 1.1 million facts); a subsumptive table answers every such call
% from the one table of decided(_).
:- table decided/1 as subsumptive.

% ------------------------------------------------------------------ derived
% Level 1: an invariant some test or evidence anchor points at.
evidenced(I) :- anchor(_, tests, I, _, _, _).
evidenced(I) :- anchor(_, evidences, I, _, _, _).

anchor_slug(S) :- anchor(S, _, _, _, _, _).

superseded(O, N) :- fm_link(N, supersedes, O).
superseded(O, N) :- fm_link(O, superseded_by, N).

superseded_tc(O, N) :- superseded(O, N).
superseded_tc(O, M) :- superseded(O, N), superseded_tc(N, M).

current(N) :- note(N, _, S, H), S \== superseded, H \== graveyard, \+ superseded(N, _).

% Level 2: a checked, current invariant that evidence backs.
established(I) :- invariant(I, checked, _), evidenced(I), current(I).

% Level 3: a requirement a scenario covers whose exercised invariant is not
% established.
req_weak(R, I) :- fm_link(S, covers, R), fm_link(S, exercises, I), invariant(I, _, _), current(S), \+ established(I).

link(A, B) :- fm_link(A, _, B).
link(A, B) :- body_link(A, B).

decision(D) :- note(D, decision, _, _), current(D).

decided(X) :- decision(D), link(D, X).
decided(X) :- decided(D), decision(D), link(D, X).

passed(C) :- run(_, C, pass).
failed(C) :- run(_, C, fail).

backed(H, C) :- claim(H, C, invariant_checked, I), established(I).
backed(H, C) :- claim(H, C, test_exists, S), anchor(S, tests, _, _, _, _).
backed(H, C) :- claim(H, C, run_passed, K), passed(K).
backed(H, C) :- claim(H, C, counterexample_kept, K), kept_counterexample(K, _).

contradicted(H, C, W) :- claim(H, C, run_passed, K), failed(K), atom_concat('observed run failed: ', K, W).
contradicted(H, C, W) :- claim(H, C, invariant_checked, I), invariant(I, S, _), S \== checked,
    atom_concat('observed status ', S, W).

severity(S) :- invariant(I, _, S), current(I).
slug_file(S, F) :- anchor(S, _, _, _, F, _).

% ----------------------------------------------------------------- findings
% R01 absence
finding('R01', blocking, I, 'status checked, no tests or evidences anchor') :-
    invariant(I, checked, _), current(I), \+ evidenced(I).
% R02 absence
finding('R02', blocking, C, F) :-
    check_expect(C, violation, _, _, finding), kept_counterexample(C, F), \+ cex_regression(C, _).
% R03 absence
finding('R03', warning, N, S) :- anchored_by(N, S), \+ anchor_slug(S).
% R04 absence
finding('R04', warning, N, S) :- anchor(S, _, N, _, _, _), note(N, _, _, _), \+ anchored_by(N, S).
% R05 absence
finding('R05', blocking, S, T) :- anchor(S, _, T, _, _, _), \+ note(T, _, _, _).
% R06 transitive
finding('R06', blocking, S, D) :-
    anchor(S, _, N, _, _, _), superseded_tc(N, M), current(M), atomic_list_concat([N, ' -> ', M], D).
% R07 transitive
finding('R07', info, R, 'reached by no current decision') :- requirement(R, _), current(R), \+ decided(R).
% R08 transitive
finding('R08', blocking, N, 'supersedes itself through a chain') :- superseded_tc(N, N).
% R09 counting
finding('R09', info, S, D) :-
    distinct(S, severity(S)),
    aggregate_all(count, (invariant(I, _, S), current(I)), T),
    aggregate_all(count, (invariant(I, checked, S), current(I)), K),
    P is K * 100 // T, atomic_list_concat([K, /, T, /, P], D).
% R10 counting
finding('R10', blocking, N, K) :-
    distinct(N, note_file(N, _)), aggregate_all(count, note_file(N, _), K), K > 1.
% R11 counting
finding('R11', blocking, S, K) :-
    distinct(S, slug_file(S, _)), aggregate_all(count, distinct(F, slug_file(S, F)), K), K > 1.
% R12 counting
finding('R12', warning, I, K) :-
    invariant(I, checked, critical), current(I),
    aggregate_all(count, anchor(_, tests, I, _, _, _), K), K < 2.
% R13 claim against observation
finding('R13', blocking, HC, D) :-
    claim(H, C, K, X), \+ backed(H, C), atomic_list_concat([H, /, C], HC), atomic_list_concat([K, ' ', X], D).
% R14 claim against observation
finding('R14', blocking, HC, W) :- contradicted(H, C, W), atomic_list_concat([H, /, C], HC).
% R15 tool policy
finding('R15', blocking, C, P) :- check(C, _, apalache, _, _, _), check_property(C, P, temporal).
% R16 tool policy
finding('R16', warning, C, P) :-
    check(C, U, _, _, M, _), spec_fairness(U, M, _), check_property(C, P, temporal),
    \+ assumption(C, fairness, _).
% R17 contradiction
finding('R17', blocking, C, F) :- check_expect(C, holding, _, _, _), kept_counterexample(C, F).
% R18 contradiction
finding('R18', warning, O, D) :-
    superseded(O, N), note(O, _, S, H), S \== superseded, H \== graveyard,
    atomic_list_concat(['status ', S, ', superseded by ', N], D).
% R19 three levels
finding('R19', warning, R, I) :- req_weak(R, I), requirement(R, _), current(R).
% R20 two levels
finding('R20', warning, W, I) :-
    note(W, workstream, done, _), fm_link(W, verifies, I), invariant(I, _, _), \+ established(I).

% ------------------------------------------------------------------ queries
blocking(R, S, D) :- finding(R, blocking, S, D).

% G1 acceptance gate
gate(accept, 0) :- \+ blocking(_, _, _).
gate(reject, N) :- aggregate_all(count, blocking(_, _, _), N), N > 0.

% M1 what is missing for one handoff
missing(H, 'claim not backed', C) :- claim(H, C, _, _), \+ backed(H, C).
missing(H, 'claim contradicted', C) :- contradicted(H, C, _).
missing(H, 'invariant not established', I) :- handoff_scope(H, invariant, I), \+ established(I).
missing(H, 'check without a passing run', K) :- handoff_scope(H, check, K), \+ passed(K).
