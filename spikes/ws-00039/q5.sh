#!/bin/bash
# Q5: the trace files of every route, read by daidalos's own converters.
# Run q2.sh, q3.sh and q4.sh first: they write the TLC dumps and the lasso ITF.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q5.sh > spikes/ws-00039/q5.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
I="$SPIKE/itf"
REPO=$(cd "$SPIKE/../.." && pwd)

$OFFLINE quint run --main counterLock --invariant CounterBelowTotal --max-steps 30 --seed 20261117 \
  --out-itf "$I/quint-run-violation.itf.json" counter.qnt > /dev/null
$OFFLINE quint run --mbt --main counterNoLock --invariant MutualExclusion --max-steps 30 --seed 20261117 \
  --out-itf "$I/quint-run-mbt.itf.json" counter.qnt > /dev/null
$OFFLINE quint verify --main counterNoLock --invariant MutualExclusion --max-steps 10 \
  --out-itf "$I/quint-verify-apalache-violation.itf.json" counter.qnt > /dev/null
cp _apalache-out/server/*/violation1.itf.json "$I/apalache-own-violation1.itf.json"

echo "# the vars list of the --mbt trace"
python3 -I -c 'import json, sys; print(json.load(open(sys.argv[1]))["vars"])' "$I/quint-run-mbt.itf.json"
echo "# #meta of the simulator's ITF and of verify's ITF"
python3 -I -c 'import json, sys
for f in sys.argv[1:]: print(json.load(open(f))["#meta"])' "$I/quint-run-violation.itf.json" "$I/quint-verify-apalache-violation.itf.json"

cd "$REPO"
go tool buf generate
run go run spikes/ws-00039/probe/main.go spikes/ws-00039/itf/*.json
