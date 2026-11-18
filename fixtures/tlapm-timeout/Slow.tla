---- MODULE Slow ----
\* A theorem no back end can prove (the case n = 3 of Fermat's last theorem),
\* given to the SMT back end so that it searches until its time limit.
EXTENDS Naturals, TLAPS

THEOREM NoCubeIsASumOfTwoCubes ==
  \A x, y, z \in Nat \ {0} : x * x * x + y * y * y /= z * z * z
  BY SMT

====
