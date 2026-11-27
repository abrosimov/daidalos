#!/usr/bin/env bash
# P4 of WS-00028: the tools run in the snapshot's copy of the unit, with every
# home, temporary, state, output and cache directory under the unit's
# .daidalos/. Run inside the image with the repository root mounted at /work:
#   docker run --rm --network none -u "$(id -u):$(id -g)" -v "$PWD":/work -w /work \
#     --entrypoint bash daidalos:master /probe/p4.sh
set -u
O=/opt/daidalos
JAVA=$O/jdk/home/bin/java
TT=$O/tla2tools/tla2tools.jar
CM=$O/community-modules/CommunityModules-deps.jar
U=/work/tla/Counter
D=$U/.daidalos
SNAP=$D/snapshot
rm -rf "$D"; mkdir -p "$SNAP/tla/Counter" "$D/tmp" "$D/home/.isabelle" "$D/states"
cp "$U"/*.tla "$U"/*.cfg "$SNAP/tla/Counter/"
touch "$D/marker"; sleep 1
cd "$SNAP/tla/Counter" || exit 1
export HOME=$D/home ISABELLE_HOME_USER=$D/home/.isabelle
run() { local name=$1; shift; local t; t=$(mktemp -d "$D/tmp/$name-XXXX"); echo "### $name"; ( export TMPDIR=$t; T=$t; "$@" ) > "$D/$name.log" 2>&1; echo "exit $?"; tail -3 "$D/$name.log"; }
J() { "$JAVA" -Djava.io.tmpdir="$TMPDIR" "$@"; }
run sany      J -DTLA-Library=$O/library-path/sany -cp "$TT" tla2sany.SANY -error-codes Counter.tla
mkdir -p "$D/pcal-copy"; cp Counter.tla Counter.cfg "$D/pcal-copy/"
run pcal      bash -c "cd $D/pcal-copy && $JAVA -Djava.io.tmpdir=\$TMPDIR -cp $TT pcal.trans -nocfg -noold Counter.tla && cmp Counter.tla $U/Counter.tla && echo translation-current"
run tlc-mutex J -DTLA-Library=$O/library-path/tlc -cp "$TT:$CM" tlc2.TLC -metadir "$D/states/mutex" -noGenerateSpecTE -workers 1 -config Counter.cfg Counter.tla
run tlc-nolock J -DTLA-Library=$O/library-path/tlc -cp "$TT:$CM" tlc2.TLC -metadir "$D/states/nolock" -noGenerateSpecTE -workers 1 -dumpTrace json "$D/nolock.trace.json" -config Counter_nolock.cfg Counter.tla
run apa-typecheck apalache-mc typecheck --config-file=$O/apalache-empty-config.json --out-dir="$D/apalache-out" ApaCounterMin.tla
run apa-check apalache-mc check --config-file=$O/apalache-empty-config.json --out-dir="$D/apalache-out" --cinit=CInit --inv=MutualExclusion --length=18 ApaCounterMin.tla
run apa-test  apalache-mc test --config-file=$O/apalache-empty-config.json --out-dir="$D/apalache-out" --cinit=CInit ApaCounterMin.tla TestBefore TestAction TestAssertion
run tlapm     tlapm --strict --cache-dir "$D/tlacache" Counter_proof.tla
run tlapm-default-cache tlapm --strict Counter_proof.tla
echo "### files written outside .daidalos/ since the marker"
find /work -newer "$D/marker" -not -path "$D/*" -not -path "$D" | sort
echo "### files written in the snapshot's unit"
find "$SNAP" -newer "$D/marker" | sort
echo "### top of .daidalos/"
ls -A "$D"
