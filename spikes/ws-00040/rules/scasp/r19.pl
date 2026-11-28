% R19 and the rules it rests on, in s(CASP), for a justification tree that
% also explains the negated premises. Facts come from bin/tsv2pl.py.
#include 'facts.pl'.

evidenced(I) :- anchor(_, tests, I, _, _, _).
evidenced(I) :- anchor(_, evidences, I, _, _, _).
superseded(O, N) :- fm_link(N, supersedes, O).
superseded(O, N) :- fm_link(O, superseded_by, N).
is_superseded(O) :- superseded(O, _).
current(N) :- note(N, _, S, H), S \= superseded, H \= graveyard, not is_superseded(N).
established(I) :- invariant(I, checked, _), evidenced(I), current(I).
req_weak(R, I) :- fm_link(S, covers, R), fm_link(S, exercises, I), invariant(I, _, _), current(S), not established(I).
r19(R, I) :- req_weak(R, I), requirement(R, _), current(R).

?- r19('REQ-00023', I).
