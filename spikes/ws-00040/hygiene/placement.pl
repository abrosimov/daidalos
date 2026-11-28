:- module(placement, [current/1]).
current(N) :- user:note(N, _, _, H), H \== graveyard.
