% (c) recursion that creates a new value at every step.
:- table depth/2.
depth(N, 0) :- note(N, _, _, _).
depth(N, D1) :- depth(N, D), D1 is D + 1.
finding('R99', blocking, N, deep) :- depth(N, 3).
