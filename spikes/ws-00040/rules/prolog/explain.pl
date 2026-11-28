% swipl explain.pl <relations.tsv> <facts dir> <goal>...
:- initialization(main, main).
:- use_module(load).
:- use_module(why).
main :-
    current_prolog_flag(argv, [Rel, Dir|Goals]),
    load_facts(Rel, Dir),
    consult(user:'rules.pl'),
    forall(member(GA, Goals),
           ( term_to_atom(G, GA), format("% why ~w~n", [GA]), why(G), nl )).
