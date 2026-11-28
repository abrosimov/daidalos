#!/bin/bash
# Q4: liveness with and without weak fairness, through every route.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q4.sh > spikes/ws-00039/q4.txt 2>&1
# Takes about ten minutes: the Apalache run of the unfair property to 20 steps
# takes most of it.
. "$(dirname "$0")/bin/env.sh"
G="$SPIKE/generated"
I="$SPIKE/itf"

echo "# Quint's TLC backend"
run $OFFLINE quint verify --backend tlc --main counterLock --no-invariant --temporal FairTermination counter.qnt
run $OFFLINE quint verify --backend tlc --main counterLock --no-invariant --temporal Termination counter.qnt

echo "# the pinned TLC on the generated module (q3.sh wrote it)"
cp "$G"/*.tla "$G"/*.cfg .
run $OFFLINE $TLC -workers 1 -config counterLock_fair_termination.cfg counterLock.tla
run $OFFLINE $TLC -workers 1 -config counterLock_termination.cfg counterLock.tla
run $OFFLINE $TLC -tool -dumpTrace json "$I/counterLock_termination.dump.json" -workers 1 -fp 1 -seed 0 \
  -config counterLock_termination.cfg counterLock.tla > /dev/null

echo "# Apalache: quint asks on stdin before a temporal property"
run sh -c "$OFFLINE quint verify --main counterLock --no-invariant --temporal Termination counter.qnt < /dev/null"
run sh -c "echo n | $OFFLINE quint verify --main counterLock --no-invariant --temporal Termination counter.qnt"
echo "# with fairness"
run sh -c "echo y | $OFFLINE quint verify --main counterLock --no-invariant --temporal FairTermination --max-steps 20 counter.qnt"
echo "# without fairness, on the step TLC checks: no stuttering transition"
run sh -c "echo y | $OFFLINE quint verify --verbosity 1 --main counterLock --no-invariant --temporal Termination --max-steps 20 counter.qnt"
echo "# without fairness, with an explicit stuttering transition"
run sh -c "echo y | $OFFLINE quint verify --main counterLock --no-invariant --step stepOrStutter --temporal Termination --max-steps 5 --out-itf $I/quint-verify-apalache-lasso.itf.json counter.qnt"
