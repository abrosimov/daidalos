% Two rule packs that both define current/1, as modules; each is called by
% its qualified name.
:- initialization(main, main).
:- use_module('../rules/prolog/load').
main :-
    current_prolog_flag(argv, [Rel, Dir]), load_facts(Rel, Dir),
    use_module(lifecycle, []), use_module(placement, []),
    aggregate_all(count, (placement:current(N), \+ lifecycle:current(N)), K),
    format("differ: ~w rows~n", [K]).
