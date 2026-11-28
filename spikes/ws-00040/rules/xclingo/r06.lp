% R06 and the rules it rests on, annotated for xclingo. xclingo 2.0b24
% rejects anonymous variables in a traced program ("unsafe variables"), so
% every position is named.
%!trace_rule {"% supersedes % (frontmatter of %)",N,O,N}.
superseded(O, N) :- fm_link(N, "supersedes", O).
%!trace_rule {"% is superseded by % (frontmatter of %)",O,N,O}.
superseded(O, N) :- fm_link(O, "superseded_by", N).
%!trace_rule {"% is superseded, through a chain, by %",O,N}.
superseded_tc(O, N) :- superseded(O, N).
%!trace_rule {"% is superseded, through a chain, by %",O,M}.
superseded_tc(O, M) :- superseded(O, N), superseded_tc(N, M).
is_superseded(O) :- superseded(O, N).
%!trace_rule {"% is current: status %, home %, nothing supersedes it",N,S,H}.
current(N) :- note(N, T, S, H), S != "superseded", H != "graveyard", not is_superseded(N).
%!trace_rule {"anchor % still points at %, whose current successor is %",S,N,M}.
finding("R06", "blocking", S, (N, " -> ", M)) :- anchor(S, R, N, Hd, F, L), superseded_tc(N, M), current(M).
%!trace {anchor(S,R,N,H,F,L),"code anchor % in % line % names %",S,F,L,N}.
%!show_trace {finding("R06","blocking","validation-matches-the-directory-and-the-manifest",D)}.
