% The same two packs as files: clingo has no namespaces, so both definitions
% of current/1 are one predicate, the union of the two: a superseded note
% outside the graveyard is current by the placement pack and so current here.
#include "lifecycle.lp".
#include "placement.lp".
differ(N) :- current(N), note(N, _, "superseded", _).
#show differ/1.
