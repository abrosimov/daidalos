#!/bin/bash
# Q6: one test harness for every engine. tests/<RULE>/fires and
# tests/<RULE>/quiet are fact directories with the rows the rule must and
# must not produce (bin/ruletest.sh); then the same harness against a
# Soufflé rule set with R16's negated premise deleted, to show it fails.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q6.sh > spikes/ws-00040/q6.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
run bash "$SPIKE/bin/ruletest.sh"
echo "# R16 without its '!assumption(C, \"fairness\", _)' premise, Soufflé only"
sed 's/^  !assumption(C, "fairness", _)\./  true./' "$SPIKE/rules/souffle/rules.dl" > "$WORK/broken.dl"
diff "$SPIKE/rules/souffle/rules.dl" "$WORK/broken.dl"
F=$(merge "$SPIKE/tests/R16/quiet")
echo "R16/quiet on the broken rule set:"
SOUFFLE_RULES="$WORK/broken.dl" souffle_run "$F" | grep -P '^finding\tR16\t' || echo "(no R16 row)"
echo "# the cases and the rows they expect"
for c in "$SPIKE"/tests/*/*/; do printf '%s: ' "${c#$SPIKE/}"; cat "$c/expect.tsv" | tr '\t' ' '; [ -s "$c/expect.tsv" ] || echo "(none)"; done
