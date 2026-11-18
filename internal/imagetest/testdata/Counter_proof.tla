---- MODULE Counter_proof ----
EXTENDS Naturals, TLAPS

THEOREM BySMT == \A n \in Nat : n + 1 > n
  BY SMT

THEOREM ByZenon == \A S, T : S \cap T \subseteq S
  BY Zenon

THEOREM ByIsabelle == \A S : S \subseteq S
  BY Isa
====
