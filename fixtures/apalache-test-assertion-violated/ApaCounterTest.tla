--------------------------- MODULE ApaCounterTest ---------------------------
\* The template's Apalache entry module with a wrong assertion for its test:
\* the holder's write raises the counter by one, not two.
EXTENDS ApaCounterMin

TestAssertionByTwo == counter' = counter + 2 /\ ~lock'

=============================================================================
