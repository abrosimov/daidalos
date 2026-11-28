% Vocabulary v0: every input relation, declared so that an empty one is not
% reported as undefined. clingo has no types; the arity is the only check.
#defined note/4.  % observed: id subtype status home
#defined note_file/2.  % observed: id path
#defined invariant/3.  % observed: id status severity
#defined has_predicate/1.  % observed: id
#defined requirement/2.  % observed: id kind
#defined fm_link/3.  % observed: src key dst
#defined body_link/2.  % observed: src dst
#defined unresolved_link/3.  % observed: src key target
#defined anchored_by/2.  % observed: note slug
#defined anchor/6.  % observed: slug relation target heading file line
#defined code_file/2.  % observed: file kind
#defined unit/2.  % observed: unit status
#defined construct/2.  % observed: unit name
#defined check/6.  % observed: check unit tool mode module config
#defined check_expect/5.  % observed: check outcome class violates kind
#defined check_construct/2.  % observed: check construct
#defined check_property/3.  % observed: check property kind
#defined model_property/3.  % observed: config property kind
#defined spec_fairness/3.  % observed: unit module kind
#defined kept_counterexample/2.  % observed: check file
#defined fixture_run/5.  % observed: run tool mode class exit
#defined fixture_run_violates/2.  % observed: run property
#defined run/3.  % observed: run check outcome
#defined assumption/3.  % observed: check kind text
#defined cex_regression/2.  % observed: check slug
#defined handoff/4.  % claimed: handoff from to workstream
#defined handoff_scope/3.  % claimed: handoff kind subject
#defined claim/4.  % claimed: handoff claim kind subject
