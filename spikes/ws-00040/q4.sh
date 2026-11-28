#!/bin/bash
# Q4: what each engine does with a wrong rule. Each mutant in mutants/ is
# appended to the engine's full rule set and run on the real and synthetic
# facts with a 20 s budget:
#  (a) an arity mistake and a type mistake, (b) a negation cycle,
#  (c) recursion that never stops, (d) a misspelt relation, (e) a misspelt constant.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q4.sh > spikes/ws-00040/q4.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
F=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic")
M="$SPIKE/mutants"
show() { # prints the head of the output, the R9x rows and the exit code
  local f=$1 rc=$2
  echo "  exit $rc; $(wc -l < "$f") lines; R98/R99 rows: $(grep -cP '^finding\tR9[89]\t' "$f")"
  grep -v -P '^(finding|gate|missing)\t' "$f" | head -12 | sed 's/^/  | /'
}
for m in a_arity a_type b_negcycle b_negcycle_tnot c_nonterm d_misspelt e_constant; do
  echo "######## $m"
  if [ -f "$M/$m.dl" ]; then
    { echo '#include "rules.dl"'; cat "$M/$m.dl"; } > "$WORK/$m.dl"
    out=$(mktemp -d "$WORK/o.XXXX")
    t0=$(date +%s.%N); timeout 20 $OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$F" -D "$out" "$WORK/$m.dl" > "$WORK/out" 2>&1; rc=$?
    for r in "$out"/*.csv; do [ -f "$r" ] && grep -q . "$r" && echo "$(basename "$r" .csv): $(wc -l < "$r") rows" >> "$WORK/out"; done
    sed -n '/^finding/!p' "$out/finding.csv" 2>/dev/null | grep -P '^R9[89]' | sed 's/^/finding\t/' >> "$WORK/out"
    printf 'souffle  %.1f s\n' "$(echo "$(date +%s.%N) - $t0" | bc)"; show "$WORK/out" $rc
  fi
  if [ -f "$M/$m.pl" ]; then
    cat "$SPIKE/rules/prolog/rules.pl" "$M/$m.pl" > "$WORK/$m.pl"
    t0=$(date +%s.%N); (cd "$SPIKE/rules/prolog" && timeout 20 $OFFLINE swipl main.pl "$RELS" "$F" "$WORK/$m.pl") > "$WORK/out" 2>&1; rc=$?
    printf 'prolog   %.1f s\n' "$(echo "$(date +%s.%N) - $t0" | bc)"; show "$WORK/out" $rc
  fi
  if [ -f "$M/$m.lp" ]; then
    cat "$SPIKE/rules/clingo/rules.lp" "$M/$m.lp" > "$SPIKE/rules/clingo/.mutant.lp"
    t0=$(date +%s.%N); (cd "$SPIKE/rules/clingo" && timeout 20 $OFFLINE $PY "$SPIKE/bin/run_clingo.py" .mutant.lp "$RELS" "$F" 0) > "$WORK/out" 2>&1; rc=$?
    rm -f "$SPIKE/rules/clingo/.mutant.lp"
    printf 'clingo   %.1f s\n' "$(echo "$(date +%s.%N) - $t0" | bc)"; show "$WORK/out" $rc
  fi
  if [ -f "$M/$m.mg" ]; then
    cat "$SPIKE/rules/mangle/rules.mg" "$M/$m.mg" > "$WORK/$m.mg"
    t0=$(date +%s.%N); timeout 20 $OFFLINE "$TOOLS/mangle-run" -relations "$RELS" -facts "$F" -rules "$WORK/$m.mg" > "$WORK/out" 2>&1; rc=$?
    printf 'mangle   %.1f s\n' "$(echo "$(date +%s.%N) - $t0" | bc)"; show "$WORK/out" $rc
  fi
done
echo "######## clingo (b) with the cycle over every note and the default of one model"
{ cat "$SPIKE/rules/clingo/rules.lp"; sed 's/, N = "INV-00001"//' "$M/b_negcycle.lp"; } > "$SPIKE/rules/clingo/.mutant.lp"
(cd "$SPIKE/rules/clingo" && timeout 20 $OFFLINE $PY "$SPIKE/bin/run_clingo.py" .mutant.lp "$RELS" "$F") > "$WORK/out" 2>&1; rc=$?
rm -f "$SPIKE/rules/clingo/.mutant.lp"
show "$WORK/out" $rc
grep -P '^finding\tR99' "$WORK/out" | head -3
echo "######## Mangle (c) with the created-fact limit lowered from 5 000 000 to 100 000"
cat "$SPIKE/rules/mangle/rules.mg" "$M/c_nonterm.mg" > "$WORK/c.mg"
run timeout 20 $OFFLINE "$TOOLS/mangle-run" -limit 100000 -relations "$RELS" -facts "$F" -rules "$WORK/c.mg"
echo "######## SWI-Prolog (b) with tnot: the answers are undefined, which forall/2 does not show"
cat "$SPIKE/rules/prolog/rules.pl" "$M/b_negcycle_tnot.pl" > "$WORK/t.pl"
(cd "$SPIKE/rules/prolog" && $OFFLINE swipl -g "use_module(load), load_facts('$RELS', '$F'), consult(user:'$WORK/t.pl'), forall(limit(2, call_delays(user:p(N), D)), (print(p(N)-delays(D)), nl)), halt" 2>/dev/null)
