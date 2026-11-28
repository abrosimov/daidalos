% (a) type: a slug used where a note id is expected.
bad_type(N) :- anchored_by(N, S), note(S, _, _, _).
finding("R99", "blocking", N, "type") :- bad_type(N).
