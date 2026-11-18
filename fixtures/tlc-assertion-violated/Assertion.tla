------------------------------ MODULE Assertion ------------------------------
(***************************************************************************)
(* A PlusCal loop that asserts its counter stays below two: the third pass *)
(* fails the assertion. The translation is the pinned translator's.        *)
(***************************************************************************)
EXTENDS Naturals, TLC

(* --algorithm Assertion
variables x = 0;
begin
  Loop:
    while TRUE do
      Step:
        assert x < 2;
        x := x + 1;
    end while;
end algorithm; *)

\* BEGIN TRANSLATION
VARIABLES pc, x

vars == << pc, x >>

Init == (* Global variables *)
        /\ x = 0
        /\ pc = "Loop"

Loop == /\ pc = "Loop"
        /\ pc' = "Step"
        /\ x' = x

Step == /\ pc = "Step"
        /\ Assert(x < 2, "Failure of assertion at line 14, column 9.")
        /\ x' = x + 1
        /\ pc' = "Loop"

Next == Loop \/ Step

Spec == Init /\ [][Next]_vars

\* END TRANSLATION

=============================================================================
