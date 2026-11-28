#!/bin/bash
# Q1: typecheck, test and the simulator, all with the network blocked.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q1.sh > spikes/ws-00039/q1.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
quint --version
run $OFFLINE quint typecheck counter.qnt
run $OFFLINE quint test --main counterLock counter.qnt
# Holds: 10 000 random runs of up to 30 steps.
run $OFFLINE quint run --main counterLock --invariant MutualExclusion \
  --max-steps 30 --max-samples 10000 --seed 20261117 --verbosity 1 counter.qnt
# The deliberately broken invariant.
mkdir -p itf
run $OFFLINE quint run --main counterLock --invariant CounterBelowTotal \
  --max-steps 30 --seed 20261117 --out-itf itf/run_broken_{seq}.itf.json counter.qnt
run $OFFLINE quint run --main counterLock --invariant CounterBelowTotal \
  --max-steps 30 --seed 20261117 counter.qnt
# The contrast of template/Counter_nolock.cfg.
run $OFFLINE quint run --main counterNoLock --invariant MutualExclusion \
  --max-steps 30 --seed 20261117 --verbosity 1 counter.qnt
# The same holding run on the TypeScript evaluator, for the timing.
run $OFFLINE quint run --backend typescript --main counterLock --invariant MutualExclusion \
  --max-steps 30 --max-samples 10000 --seed 20261117 --verbosity 1 counter.qnt
# --out-itf into a directory that does not exist.
run $OFFLINE quint run --main counterLock --invariant CounterBelowTotal \
  --max-steps 30 --seed 20261117 --out-itf missing/run_{seq}.itf.json counter.qnt
