# The twenty rules

The same rules in `souffle/rules.dl`, `prolog/rules.pl`, `clingo/rules.lp`
and `mangle/rules.mg`. Each derives `finding(rule, severity, subject,
detail)`; `blocking` findings stop acceptance, `warning` and `info` do not.
The vocabulary is `../vocabulary.md`.

| Rule | Shape | Severity | Fires when |
| --- | --- | --- | --- |
| R01 | absence | blocking | a current invariant has status `checked` and no `tests` or `evidences` anchor names it |
| R02 | absence | blocking | a check expecting a violation of kind `finding` (a design flaw) keeps a counterexample that no regression test replays |
| R03 | absence | warning | a note's `anchored_by` lists a slug no code anchor carries |
| R04 | absence | warning | a code anchor names a note whose `anchored_by` does not list the slug |
| R05 | absence | blocking | a code anchor names a path that is no note |
| R06 | transitive | blocking | a code anchor names a note superseded, through a chain, by a current note |
| R07 | transitive | info | a current requirement is reached by no current decision, directly or through current decisions |
| R08 | transitive | blocking | a note supersedes itself through a chain |
| R09 | counting | info | always: per severity, checked current invariants / current invariants / percent |
| R10 | counting | blocking | one identifier on more than one note file |
| R11 | counting | blocking | one anchor slug in more than one file |
| R12 | counting | warning | a critical checked invariant has fewer than two test anchors |
| R13 | claim against observation | blocking | a handoff claim no observed fact backs |
| R14 | claim against observation | blocking | a handoff claim an observed fact contradicts |
| R15 | tool policy | blocking | a temporal property is checked with Apalache |
| R16 | tool policy | warning | a temporal property is checked on a module with fairness and no fairness assumption is recorded for the check |
| R17 | contradiction | blocking | a check expected to hold keeps a counterexample |
| R18 | contradiction | warning | a note another note supersedes still has a status other than `superseded` |
| R19 | three levels | warning | a current requirement rests, through a scenario, on an invariant that is not established (`evidenced` → `established` → `req_weak` → R19) |
| R20 | two levels | warning | a done workstream verifies an invariant that is not established |
| G1 | acceptance gate | — | `gate(accept, 0)` with no blocking finding, else `gate(reject, n)` and the blocking findings |
| M1 | what is missing | — | `missing(handoff, what, subject)`: claims not backed, claims contradicted, scope invariants not established, scope checks without a passing run |
