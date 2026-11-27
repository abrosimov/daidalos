#!/usr/bin/env bash
# P6 of WS-00028: what TLC reports for the module `daidalos init` might write.
set -u
for m in NoVars InitNext Empty Name; do
  echo "### $m"; cat /work/tla/$m/$m.tla /work/tla/$m/$m.cfg
  ( cd /work/tla/$m && daidalos tlc -workers 1 -config $m.cfg $m.tla ) > /tmp/$m.log 2>&1; echo "exit $?"
  grep -vE '^(Running|Starting|Computing|Finished|Implied|Parsing|Semantic|Linting|Checking temporal|Progress|The average|TLC2|Copyright|Running breadth)' /tmp/$m.log | grep -v '^$' | head -14
  echo "### $m, SANY"; ( cd /work/tla/$m && daidalos sany $m.tla ) > /tmp/$m.s 2>&1; echo "exit $?"
done
