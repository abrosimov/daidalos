#!/bin/bash
# ruletest.sh: every case under tests/<RULE>/<case>/ is a fact directory with
# expect.tsv, the rows of finding/4 for <RULE> the case must produce (none for
# a quiet case). Each engine runs the full rule set on the case alone; only
# the rows of the rule under test are compared, sorted.
. "$(dirname "$0")/env.sh"
fail=0
for c in "$SPIKE"/tests/*/*/; do
  rule=$(basename "$(dirname "$c")"); name=$rule/$(basename "$c")
  F=$(merge "$c")
  for e in souffle prolog clingo mangle; do
    got=$(${e}_run "$F" 2>/dev/null | grep -P "^finding\t$rule\t" | LC_ALL=C sort)
    want=$(LC_ALL=C sort "$c/expect.tsv")
    if [ "$got" == "$want" ]; then printf '%-12s %-8s pass\n' "$name" "$e"
    else printf '%-12s %-8s FAIL\n  want: %s\n  got:  %s\n' "$name" "$e" "$want" "$got"; fail=1; fi
  done
done
exit $fail
