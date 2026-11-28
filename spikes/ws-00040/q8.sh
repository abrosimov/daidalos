#!/bin/bash
# Q8: wall time and peak memory on the real and synthetic facts and on
# disjoint copies of them (bin/scale.py): 32 copies (about 112 000 facts) and
# 320 copies (about 1.1 million), 300 s budget per run. The sorted output of
# every engine is hashed, so that agreement is visible at every size. The
# peak of a run the budget stops is not measured (the killed process is not
# the one measure.py waits for).
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q8.sh > spikes/ws-00040/q8.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
F=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic")
nproc; grep -m1 'model name' /proc/cpuinfo
for k in 1 32 320; do
  S="$WORK/scale$k"; $PY "$SPIKE/bin/scale.py" "$RELS" "$F" "$S" $k
  for e in souffle prolog clingo mangle; do
    $PY "$SPIKE/bin/measure.py" "$e x$k" "$WORK/out.$e" timeout 300 bash -c ". '$SPIKE/bin/env.sh'; ${e}_run '$S' 2>/dev/null"
    echo ", $(wc -l < "$WORK/out.$e") rows, sorted md5 $(LC_ALL=C sort "$WORK/out.$e" | md5sum | cut -c1-12)"
  done
done
echo "# two traps, each at x32 and x320: SWI-Prolog with decided/1 under variant"
echo "# tabling (the shipped rules table it subsumptively), and Mangle on its"
echo "# SimpleInMemoryStore (the driver defaults to MultiIndexedInMemoryStore)"
sed 's/^:- table decided\/1 as subsumptive\./:- table decided\/1./' "$SPIKE/rules/prolog/rules.pl" > "$WORK/variant.pl"
diff "$SPIKE/rules/prolog/rules.pl" "$WORK/variant.pl"
for k in 32 320; do
  $PY "$SPIKE/bin/measure.py" "prolog variant-tabled x$k" "$WORK/out.v" timeout 300 bash -c ". '$SPIKE/bin/env.sh'; prolog_run '$WORK/scale$k' '$WORK/variant.pl' 2>/dev/null"
  echo ", $(wc -l < "$WORK/out.v") rows"
  $PY "$SPIKE/bin/measure.py" "mangle simple store x$k" "$WORK/out.s" timeout 300 bash -c ". '$SPIKE/bin/env.sh'; MANGLE_STORE=simple mangle_run '$WORK/scale$k' 2>/dev/null"
  echo ", $(wc -l < "$WORK/out.s") rows"
done
echo "# Soufflé on four threads, and Soufflé compiled to a native program (souffle -o), at x320"
S="$WORK/scale320"
$PY "$SPIKE/bin/measure.py" "souffle -j4 x320" /dev/null $OFFLINE souffle -j 4 -I "$SPIKE/rules/souffle" -F "$S" -D "$WORK" "$SPIKE/rules/souffle/rules.dl"
export CPLUS_INCLUDE_PATH="$TOOLS/souffle/usr/include"  # the unpacked .deb's headers
echo; $PY "$SPIKE/bin/measure.py" "souffle -o (compile)" /dev/null $OFFLINE souffle -I "$SPIKE/rules/souffle" -o "$WORK/rules-bin" "$SPIKE/rules/souffle/rules.dl"
echo; ls -l "$WORK/rules-bin" | awk '{print "compiled program: " $5 " bytes"}'
$PY "$SPIKE/bin/measure.py" "compiled x320" /dev/null $OFFLINE "$WORK/rules-bin" -F "$S" -D "$WORK"
echo; $PY "$SPIKE/bin/measure.py" "compiled -j4 x320" /dev/null $OFFLINE "$WORK/rules-bin" -j 4 -F "$S" -D "$WORK"
echo; echo "libraries of the compiled program:"; ldd "$WORK/rules-bin" | awk '{print "  " $1}'
