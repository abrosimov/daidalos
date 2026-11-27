#!/usr/bin/env bash
# P5 of WS-00028: does Apalache read <Module>.cfg beside the module by itself?
# ApaCounterMin.cfg names an invariant that is false in the initial state; if
# Apalache reads it, check reports a violation at step 0.
set -u
O=/opt/daidalos
W=$(mktemp -d); cp /work/tla/Counter/*.tla "$W/"; cd "$W"
A=(--config-file=$O/apalache-empty-config.json --out-dir="$W/out")
printf 'INIT Init\nNEXT Next\nINVARIANT\n    NeverStarts\n' > ApaCounterMin.cfg
cat >> ApaCounterMin.tla.extra <<'X'
X
sed -i 's/^INSTANCE Counter$/INSTANCE Counter\nNeverStarts == FALSE/' ApaCounterMin.tla
echo "### with ApaCounterMin.cfg beside the module, no --config"
apalache-mc check "${A[@]}" --cinit=CInit --length=2 ApaCounterMin.tla > a.log 2>&1; echo "exit $?"; grep -iE 'cfg|config|NeverStarts|EXITCODE|violat' a.log | head -8
echo "### same, after removing ApaCounterMin.cfg"
rm ApaCounterMin.cfg
apalache-mc check "${A[@]}" --cinit=CInit --length=2 ApaCounterMin.tla > b.log 2>&1; echo "exit $?"; grep -iE 'cfg|config|NeverStarts|EXITCODE|violat' b.log | head -8
echo "### Counter.tla with Counter.cfg beside it (the naming rule's layout), typecheck"
cp /work/tla/Counter/Counter.cfg .
apalache-mc typecheck "${A[@]}" Counter.tla > c.log 2>&1; echo "exit $?"; grep -iE 'cfg|config|EXITCODE|error' c.log | head -8
echo "### Counter.tla with Counter.cfg, check"
apalache-mc check "${A[@]}" --length=2 Counter.tla > d.log 2>&1; echo "exit $?"; grep -iE 'cfg|config|EXITCODE|error|Procs' d.log | head -8
echo "### control: ApaCounterMin.cfg passed with --config"
grep -c NeverStarts ApaCounterMin.tla
printf 'INIT Init\nNEXT Next\nINVARIANT\n    NeverStarts\n' > ApaCounterMin.cfg
apalache-mc check "${A[@]}" --config=ApaCounterMin.cfg --cinit=CInit --length=2 ApaCounterMin.tla > e.log 2>&1; echo "exit $?"; grep -E "E@|NeverStarts|EXITCODE|violat" e.log | head -8
echo "### again with the cfg beside it and no --config, showing the ConfigurationPass lines"
apalache-mc check "${A[@]}" --cinit=CInit --length=2 ApaCounterMin.tla > f.log 2>&1; echo "exit $?"; grep -iE -A2 'ConfigurationPass' f.log | head -6
