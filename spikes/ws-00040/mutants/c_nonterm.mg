# (c) recursion that creates a new value at every step.
depth(N, 0) :- note(N, _, _, _).
depth(N, E) :- depth(N, D), E = fn:plus(D, 1).
finding("R99", "blocking", N, "deep") :- depth(N, 3).
