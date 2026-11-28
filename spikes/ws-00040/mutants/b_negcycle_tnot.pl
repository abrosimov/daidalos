% (b) the same cycle under the well-founded semantics (tnot/1).
:- table p/1, q/1.
p(N) :- note(N, _, _, _), tnot(q(N)).
q(N) :- note(N, _, _, _), tnot(p(N)).
finding('R99', blocking, N, cycle) :- p(N).
