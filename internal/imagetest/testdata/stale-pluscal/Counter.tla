---- MODULE Counter ----
EXTENDS Naturals

(* --algorithm Counter
variable x = 0;
begin
  Inc:
    x := x + 1;
  Again:
    x := x + 1;
end algorithm; *)

\* BEGIN TRANSLATION
VARIABLES x, pc

vars == << x, pc >>

Init == /\ x = 0
        /\ pc = "Inc"

Inc == /\ pc = "Inc"
       /\ x' = x + 1
       /\ pc' = "Done"

Terminating == pc = "Done" /\ UNCHANGED vars

Next == Inc
           \/ Terminating

Spec == Init /\ [][Next]_vars

Termination == <>(pc = "Done")

\* END TRANSLATION
====
