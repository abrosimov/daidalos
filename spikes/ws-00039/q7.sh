#!/bin/bash
# Q7: refinement of a hand-written TLA+ abstraction by the TLA+ generated from
# Quint, and what regeneration does to it. Run q3.sh first.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q7.sh > spikes/ws-00039/q7.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
cp "$SPIKE"/generated/*.tla "$SPIKE"/refinement/* .
echo "# with the lock the generated module implements AbsLock; without it, it does not"
run $OFFLINE $TLC -workers 1 -config CounterLockRefinesAbsLock.cfg CounterLockRefinesAbsLock.tla
run $OFFLINE $TLC -workers 1 -config CounterNoLockRefinesAbsLock.cfg CounterNoLockRefinesAbsLock.tla

echo "# regeneration 1: no --invariant / --temporal; which top-level names disappear"
$OFFLINE "$SPIKE/bin/compile-tla" bare.tla --main counterLock counter.qnt
diff <(grep -oE '^[A-Za-z_][A-Za-z0-9_]*' counterLock.tla | sort -u) \
     <(grep -oE '^[A-Za-z_][A-Za-z0-9_]*' bare.tla | sort -u)
cp bare.tla counterLock.tla
run $OFFLINE $TLC -workers 1 -config CounterLockRefinesAbsLock.cfg CounterLockRefinesAbsLock.tla

echo "# regeneration 2: the instance module renamed in Quint (counterLock -> lockedCounter)"
sed 's/^module counterLock {/module lockedCounter {/' counter.qnt > renamed.qnt
$OFFLINE "$SPIKE/bin/compile-tla" lockedCounter.tla --main lockedCounter renamed.qnt
grep -oE '^ *lockedCounter_counter_[a-z]+$' lockedCounter.tla | sort -u
sed 's/EXTENDS counterLock/EXTENDS lockedCounter/' CounterLockRefinesAbsLock.tla > R.tla
sed -i 's/MODULE CounterLockRefinesAbsLock/MODULE R/' R.tla
run $OFFLINE $TLC -workers 1 -config CounterLockRefinesAbsLock.cfg R.tla

echo "# regeneration 3: a variable renamed in Quint (lock -> held)"
sed -e 's/\block\b/held/g' counter.qnt > held.qnt
$OFFLINE "$SPIKE/bin/compile-tla" counterLock.tla --main counterLock held.qnt
run $OFFLINE $TLC -workers 1 -config CounterLockRefinesAbsLock.cfg CounterLockRefinesAbsLock.tla
