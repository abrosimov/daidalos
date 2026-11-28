% (c) recursion that creates a new value at every step.
depth(N, 0) :- note(N, _, _, _).
depth(N, D + 1) :- depth(N, D).
finding("R99", "blocking", N, "deep") :- depth(N, 3).
