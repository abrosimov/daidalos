---- MODULE Libraries ----
EXTENDS Naturals, SequencesExt, Apalache

VARIABLE
    \* @type: Seq(Int);
    s

Init == s = <<1, 2, 3>>

Next == s' = Reverse(s)
====
