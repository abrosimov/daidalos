% A rule that makes the gate accept and reject at once, and a consistency
% constraint that forbids it.
gate("accept", 0) :- note("INV-00035", _, _, _).
:- gate("accept", _), gate("reject", _).
