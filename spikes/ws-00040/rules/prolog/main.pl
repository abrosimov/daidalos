% swipl main.pl <relations.tsv> <facts dir> [rules file]
% Prints finding/4, gate/2 and missing/3 as tab-separated rows, in the
% order the engine produces them.
:- initialization(main, main).
:- use_module(load).

main :-
    current_prolog_flag(argv, [Rel, Dir|Rest]),
    load_facts(Rel, Dir),
    ( Rest = [Rules|_] -> true ; Rules = 'rules.pl' ),
    consult(user:Rules),
    forall(user:finding(R, S, Sub, D), format("finding\t~w\t~w\t~w\t~w~n", [R, S, Sub, D])),
    forall(user:gate(V, N), format("gate\t~w\t~w~n", [V, N])),
    forall(user:missing(H, W, X), format("missing\t~w\t~w\t~w~n", [H, W, X])).
