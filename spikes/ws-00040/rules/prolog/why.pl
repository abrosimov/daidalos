% why(Goal): prints one derivation of Goal from the rules and the facts, as
% an indented tree: the clause that fired, its facts, and for a negated
% premise the absence that was checked. A plain meta-interpreter over
% clause/2; it stops a branch that would revisit a goal on its own path.
:- module(why, [why/1]).

why(G) :-
    (   prove(G, [], T)
    ->  print_tree(T, 0)
    ;   format("no derivation of ~q~n", [G])
    ).

prove(true, _, true) :- !.
prove((A, B), P, and(TA, TB)) :- !, prove(A, P, TA), prove(B, P, TB).
prove(\+ G, _, absent(G)) :- !, \+ user:G.
prove(distinct(_, G), P, T) :- !, prove(G, P, T).
prove(aggregate_all(S, G, R), _, aggregate(S, G, R)) :- !, aggregate_all(S, user:G, R).
prove(G, _, builtin(G)) :- predicate_property(G, built_in), !, call(G).
prove(G, _, builtin(G)) :- predicate_property(user:G, imported_from(_)), !, call(user:G).
prove(G, _, fact(G)) :- predicate_property(user:G, dynamic), !, user:G.
prove(G, P, rule(G, T)) :-
    \+ ( member(A, P), A =@= G ),
    clause(user:G, B),
    prove(B, [G|P], T).

print_tree(true, _) :- !.
print_tree(and(A, B), D) :- !, print_tree(A, D), print_tree(B, D).
print_tree(rule(G, T), D) :- !, tab(D), format("~q~n", [G]), tab(D), format("  because~n"), D2 is D + 4, print_tree(T, D2).
print_tree(fact(G), D) :- !, tab(D), format("~q  [fact]~n", [G]).
print_tree(absent(G), D) :- !, tab(D), format("not ~q  [no such fact or derivation]~n", [G]).
print_tree(aggregate(S, G, R), D) :- !, tab(D), format("~q = ~q over ~q~n", [R, S, G]).
print_tree(builtin(G), D) :- tab(D), format("~q  [builtin]~n", [G]).
