# (a) arity: anchor has six columns, the rule gives five.
bad_arity(S) :- anchor(S, _, _, _, _).
finding("R99", "blocking", S, "arity") :- bad_arity(S).
