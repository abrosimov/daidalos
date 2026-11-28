% Loads the tab-separated facts of facts/RELATIONS.tsv from a directory as
% dynamic facts whose arguments are atoms, the same values Soufflé reads.
:- module(load, [load_facts/2]).

load_facts(Relations, Dir) :-
    read_file_to_string(Relations, Text, []),
    split_string(Text, "\n", "", Lines),
    forall(( member(L, Lines), L \== "", \+ sub_string(L, 0, 1, _, "#"),
             split_string(L, "\t", "", [N, A|_]) ),
           ( atom_string(Name, N), number_string(Arity, A),
             dynamic(user:Name/Arity),
             atomic_list_concat([Dir, '/', Name, '.facts'], File),
             load_relation(File, Name, Arity) )).

load_relation(File, Name, Arity) :-
    (   exists_file(File)
    ->  read_file_to_string(File, Text, []),
        split_string(Text, "\n", "", Rows),
        forall(( member(R, Rows), R \== "" ),
               ( split_string(R, "\t", "", Cols),
                 (   length(Cols, Arity)
                 ->  true
                 ;   throw(error(arity_mismatch(File, Arity, R), _))
                 ),
                 maplist([S, X]>>atom_string(X, S), Cols, Args),
                 Fact =.. [Name|Args],
                 assertz(user:Fact) ))
    ;   true
    ).
