---
note_id: "20261127100000075"
created: 2026-11-27
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-075"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-075: The module `daidalos init` writes has one variable that never changes

## Decision

- The "empty `Init` and `Next`" of
  [[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]
  is read as the smallest module whose TLC check holds over a state: one
  variable, an `Init` that gives it one value and a `Next` that leaves it
  unchanged, with `Spec == Init /\ [][Next]_vars`. For `daidalos init
  Name`:

  ```tla
  ---- MODULE Name ----
  VARIABLE state
  vars == <<state>>
  Init == state = "start"
  Next == UNCHANGED vars
  Spec == Init /\ [][Next]_vars
  ====
  ```

  and `Name.cfg` holds `SPECIFICATION Spec` and nothing else.
- The variable is named `state` and its one value is the string `"start"`;
  a comment above each definition tells the author to replace it.
- The TLC check `daidalos init` declares expects `HOLDS`; it holds over one
  distinct state with deadlock checking left on, since `UNCHANGED vars` is
  a step from every state.

## Rationale

The spike [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
ran the two literal readings of "empty" on the pinned TLC. A module with no
variables and `Init == TRUE` holds, but over zero states generated: a
holding result about nothing, which the first check of a new model must not
teach. With `INIT Init` and `NEXT Next` both `TRUE`, TLC refuses the run
(exit 151, "The initial predicate Init cannot be a constant"), so the model
would not pass `check '*'` as WS-00035 requires. One variable held
unchanged is the smallest module that holds over a state and is shaped as
every later model is (`vars`, `Init`, `Next`, `Spec`). Rivals considered: a
counter that stops at a bound (a behaviour the author must first delete);
no variables with a `SPECIFICATION` (the vacuous result above). What would
overturn it: the owner preferring a module that does not pass `check` until
the author writes one, which D-070 rules out.

## Consequences

- [[WS-00035-the-init-command-and-the-templates-default-directory]] writes
  the module and configuration above; its "Done when" reads "a module with
  empty `Init` and `Next`" as this module.
- D-070 stands; this decision fixes the reading of one phrase of it.
- The README `init` writes says that the module is a placeholder whose one
  variable is to be replaced.

## Evidence

- `spikes/ws-00028/image/p6.sh` and its output
  `spikes/ws-00028/image/p6.txt`, run on 2026-11-27 in the probe image
  described in `spikes/ws-00028/README.md`: `NoVars` (`Init == TRUE`,
  `Next == TRUE`, `Spec == Init /\ [][Next]_<<>>`) exit 0 with "0 states
  generated, 0 distinct states found"; `InitNext` (`INIT Init`, `NEXT
  Next`, both `TRUE`) exit 151 with "The initial predicate Init cannot be a
  constant."; `Empty` (`VARIABLE x`, `Init == x = 0`, `Next == UNCHANGED
  x`) exit 0 with "2 states generated, 1 distinct states found" and no
  deadlock reported; `Name`, the module above, the same.
