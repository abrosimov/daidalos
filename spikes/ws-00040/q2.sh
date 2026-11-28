#!/bin/bash
# Q2: the twenty rules on every engine, on the real facts alone and on the
# real and the synthetic facts together; the outputs compared.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q2.sh > spikes/ws-00040/q2.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
souffle --version | sed -n 2p; swipl --version; $CLINGO --version | head -1; echo "Mangle v0.7.0 (codeberg.org/TauCeti/mangle-go), embedded in mangle/main.go"
for set in real real+synthetic; do
  if [ $set = real ]; then F=$(merge "$SPIKE/facts/real"); else F=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic"); fi
  echo; echo "######## $set: $(cat "$F"/*.facts | wc -l) facts"
  for e in souffle prolog clingo mangle; do
    timed "$WORK/$set.$e.txt" ${e}_run "$F"
  done
  for e in souffle prolog clingo mangle; do
    printf '%-8s %3d rows, sorted md5 %s\n' $e "$(wc -l < "$WORK/$set.$e.txt")" "$(LC_ALL=C sort "$WORK/$set.$e.txt" | md5sum | cut -c1-12)"
  done
  echo "# rows per rule (identical on every engine when the md5 above agree)"
  grep -P '^finding\t' "$WORK/$set.souffle.txt" | cut -f2,3 | LC_ALL=C sort | uniq -c
  echo "# every row, sorted"
  LC_ALL=C sort "$WORK/$set.souffle.txt"
done
