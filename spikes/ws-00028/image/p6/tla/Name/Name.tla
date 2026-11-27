---- MODULE Name ----
VARIABLE state
vars == <<state>>
Init == state = "start"
Next == UNCHANGED vars
Spec == Init /\ [][Next]_vars
====
