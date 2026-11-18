------------------------------ MODULE Counter ------------------------------
\* The module the conformance sample of daidalos.model.v0 names: a PlusCal
\* algorithm, for the flag and translation rules, and the named assumption
\* its ASSUMPTION_VIOLATED check names.
EXTENDS Naturals

CONSTANTS Procs, Increments, UseLock

ASSUME BoundPositive == Increments > 0

(* --algorithm Counter
variables
    counter = 0,
    lock = FALSE;

process worker \in Procs
begin
  Acquire:
    await UseLock => ~lock;
    lock := TRUE;
  Increment:
    counter := counter + 1;
    lock := FALSE;
end process;
end algorithm; *)

\* BEGIN TRANSLATION
\* END TRANSLATION
=============================================================================
