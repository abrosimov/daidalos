% (b) a negation cycle: p depends on not q, q on not p.
p(N) :- note(N, _, _, _), not q(N), N = "INV-00001".
q(N) :- note(N, _, _, _), not p(N), N = "INV-00001".
finding("R99", "blocking", N, "cycle") :- p(N).
