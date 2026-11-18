------------------------------ MODULE MCCounter ------------------------------
\* The template's Counter with a second invariant, violated as soon as a
\* process takes the lock: before MutualExclusion can be.
EXTENDS Counter

LockNeverTaken == ~lock

=============================================================================
