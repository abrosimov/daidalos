---- MODULE Fails ----
\* One theorem that is proved and one that is false.
EXTENDS Naturals, TLAPS

THEOREM OnePlusOneIsTwo == 1 + 1 = 2
  OBVIOUS

THEOREM OnePlusOneIsThree == 1 + 1 = 3
  OBVIOUS

====
