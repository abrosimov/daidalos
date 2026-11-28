# (b) a negation cycle: p depends on not q, q on not p.
p(N) :- note(N, _, _, _), !q(N).
q(N) :- note(N, _, _, _), !p(N).
finding("R99", "blocking", N, "cycle") :- p(N).
