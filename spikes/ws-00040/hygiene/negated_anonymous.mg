# R05 with an anonymous variable in the negated atom, as Soufflé, Prolog and clingo accept it.
finding("R95", "blocking", S, T) :- anchor(S, _, T, _, _, _), !note(T, _, _, _).
