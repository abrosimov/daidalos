#!/usr/bin/env bash
# P7 of WS-00028: with the mount read-only and the working directory the
# repository root, a pass-through parse and a model check still run, with
# the scratch directory outside the mount. Run with -v "$PWD":/work:ro -w /work.
set -u
echo "### sany tla/Counter/Counter.tla"
daidalos sany tla/Counter/Counter.tla > /tmp/s.log 2>&1; echo "exit $?"; tail -2 /tmp/s.log
echo "### tlc -config tla/Counter/Counter.cfg tla/Counter/Counter.tla"
daidalos tlc -workers 1 -config tla/Counter/Counter.cfg tla/Counter/Counter.tla > /tmp/t.log 2>&1; echo "exit $?"; grep -E 'No error|states generated|Error' /tmp/t.log
echo "### same with the unit as the working directory"
cd tla/Counter && daidalos tlc -workers 1 -config Counter.cfg Counter.tla > /tmp/u.log 2>&1; echo "exit $?"; grep -E 'No error|states generated|Error' /tmp/u.log
echo "### scratch directories left in /tmp"; ls /tmp | grep -c daidalos-scratch
echo "### a write into the mount fails"; touch /work/x 2>&1
