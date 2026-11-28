#!/bin/bash
# Q5: determinism. Each engine runs five times on the same facts; the raw
# output (unsorted, in the order the engine wrote it) is hashed. Then the
# same facts with every file's rows in reverse order, and Soufflé on four
# threads.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q5.sh > spikes/ws-00040/q5.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
F=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic")
R="$WORK/reversed"; mkdir -p "$R"
for f in "$F"/*.facts; do tac "$f" > "$R/$(basename "$f")"; done
for e in souffle prolog clingo mangle; do
  hs=$(for i in 1 2 3 4 5; do ${e}_run "$F" 2>/dev/null | md5sum | cut -c1-12; done | sort | uniq -c | tr '\n' ' ')
  rev=$(${e}_run "$R" 2>/dev/null | md5sum | cut -c1-12)
  revs=$(${e}_run "$R" 2>/dev/null | LC_ALL=C sort | md5sum | cut -c1-12)
  sorted=$(${e}_run "$F" 2>/dev/null | LC_ALL=C sort | md5sum | cut -c1-12)
  printf '%-8s five runs: %s| reversed input: raw %s, sorted %s (sorted original %s)\n' $e "$hs" "$rev" "$revs" "$sorted"
done
echo "# Soufflé -j 4, five runs"
for i in 1 2 3 4 5; do out=$(mktemp -d "$WORK/j.XXXX"); $OFFLINE souffle -j 4 -I "$SPIKE/rules/souffle" -F "$F" -D "$out" "$SPIKE/rules/souffle/rules.dl"; cat "$out"/*.csv | md5sum | cut -c1-12; done | sort | uniq -c
echo "# the first five finding rows of each engine, as written"
for e in souffle prolog clingo mangle; do echo "## $e"; ${e}_run "$F" 2>/dev/null | head -5; done
echo "# the first five finding rows on the reversed input"
for e in souffle prolog clingo mangle; do echo "## $e"; ${e}_run "$R" 2>/dev/null | head -5; done
