:- module(lifecycle, [current/1]).
current(N) :- user:note(N, _, S, _), S \== superseded.
