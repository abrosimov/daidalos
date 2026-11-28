#!/bin/bash
# Q3: the TLC route. Quint's own --backend tlc, then quint compile to TLA+ and
# the pinned tla2tools.jar run by hand, as daidalos would run it.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q3.sh > spikes/ws-00039/q3.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
G="$SPIKE/generated"
I="$SPIKE/itf"
mkdir -p "$G" "$I"

echo "# the TLC Quint runs is the copy inside apalache.jar; its banner is the time of the run"
java -cp "$TOOLS/apalache/lib/apalache.jar" tlc2.TLC -version 2>&1 | head -1
sleep 2
java -cp "$TOOLS/apalache/lib/apalache.jar" tlc2.TLC -version 2>&1 | head -1
echo "# the pinned jar"
java -cp "$TOOLS/tla2tools.jar" tlc2.TLC -version 2>&1 | head -1

echo "# Quint's TLC backend: holds, then the contrast (with --out-itf, which it does not write)"
run $OFFLINE quint verify --backend tlc --main counterLock --invariant MutualExclusion counter.qnt
run $OFFLINE quint verify --backend tlc --main counterNoLock --invariant MutualExclusion \
  --out-itf tlc_nolock.itf.json counter.qnt
ls tlc_nolock.itf.json

echo "# quint compile --target tlaplus, against a server started beforehand (bin/compile-tla)"
run $OFFLINE "$SPIKE/bin/compile-tla" "$G/counterLock.tla" --main counterLock \
  --invariant MutualExclusion --temporal Termination,FairTermination counter.qnt
run $OFFLINE "$SPIKE/bin/compile-tla" "$G/counterNoLock.tla" --main counterNoLock \
  --invariant MutualExclusion counter.qnt
rm -f "$G"/*.server.log
wc -l -c "$G/counterLock.tla" "$G/counterNoLock.tla"
echo "# twice with the same arguments gives the same bytes"
"$OFFLINE" "$SPIKE/bin/compile-tla" again.tla --main counterLock \
  --invariant MutualExclusion --temporal Termination,FairTermination counter.qnt
cmp again.tla "$G/counterLock.tla" && echo identical
echo "# when quint starts the server itself, the server's log lands in the TLA+"
$OFFLINE quint compile --target tlaplus --main counterLock counter.qnt > polluted.tla 2>/dev/null
head -4 polluted.tla

cp "$G"/*.tla "$G"/*.cfg .
echo "# the pinned TLC alone cannot parse the generated module"
run $OFFLINE java -cp "$TOOLS/tla2tools.jar" tlc2.TLC -workers 1 -config counterLock_mutex.cfg counterLock.tla
echo "# with Apalache.tla and Variants.tla from the pinned Apalache on TLA-Library"
run $OFFLINE $TLC -workers 1 -config counterLock_mutex.cfg counterLock.tla
run $OFFLINE $TLC -workers 1 -config counterNoLock_mutex.cfg counterNoLock.tla
echo "# as daidalos runs TLC (judging/command.go): -tool -dumpTrace json, pinned workers, fp, seed"
run $OFFLINE $TLC -tool -dumpTrace json "$I/counterNoLock_mutex.dump.json" -workers 1 -fp 1 -seed 0 \
  -config counterNoLock_mutex.cfg counterNoLock.tla
