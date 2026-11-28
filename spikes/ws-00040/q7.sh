#!/bin/bash
# Q7: rule-base hygiene. Which rules fire on which facts; what each engine
# says about the shipped rules; namespaces; a contradiction between rules.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q7.sh > spikes/ws-00040/q7.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
H="$SPIKE/hygiene"
echo "######## rules that fire, by fact set (Soufflé; Q2 shows the engines agree)"
FR=$(merge "$SPIKE/facts/real"); souffle_run "$FR" | grep -P '^finding' | cut -f2 | sort -u > "$WORK/real"
FS=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic"); souffle_run "$FS" | grep -P '^finding' | cut -f2 | sort -u > "$WORK/syn"
for c in "$SPIKE"/tests/*/fires/; do F=$(merge "$c"); souffle_run "$F" | grep -P '^finding' | cut -f2; done | sort -u > "$WORK/tests"
for r in $(seq -f 'R%02g' 1 20); do
  printf '%s  real:%-3s real+synthetic:%-3s test case:%s\n' $r \
    "$(grep -qx $r "$WORK/real" && echo yes || echo no)" "$(grep -qx $r "$WORK/syn" && echo yes || echo no)" \
    "$(grep -qx $r "$WORK/tests" && echo yes || echo no)"
done
echo "######## what each engine says about the shipped rules"
echo "## Soufflé (warnings are on by default)"
$OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$FS" -D "$WORK" "$SPIKE/rules/souffle/rules.dl" 2>&1 | head; echo "(end)"
echo "## Soufflé with a derived relation nothing reads and a variable used once"
{ echo '#include "rules.dl"'; cat "$H/unused.dl"; } > "$WORK/unused.dl"
$OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$FS" -D "$WORK" "$WORK/unused.dl" 2>&1 | head -20; echo "(end)"
echo "## clingo --warn=all"
(cd "$SPIKE/rules/clingo" && $OFFLINE $PY "$SPIKE/bin/run_clingo.py" rules.lp "$RELS" "$FS" 2>&1 >/dev/null); echo "(end)"
echo "## SWI-Prolog check/0 (undefined, redefined, trivial failures, ...)"
(cd "$SPIKE/rules/prolog" && $OFFLINE swipl -g "use_module(load), load_facts('$RELS', '$FS'), consult(user:'rules.pl'), check, halt" 2>&1); echo "(end)"
echo "## SWI-Prolog check/0 with a misspelt relation added"
cat "$SPIKE/rules/prolog/rules.pl" "$SPIKE/mutants/d_misspelt.pl" > "$WORK/d.pl"
(cd "$SPIKE/rules/prolog" && $OFFLINE swipl -g "use_module(load), load_facts('$RELS', '$FS'), consult(user:'$WORK/d.pl'), check, halt" 2>&1 | grep -v -i -E 'discontiguous|clauses of finding|earlier definition|current predicate|^Warning: *$' | grep -v '^%'); echo "(end)"
echo "######## two rule packs that both define current/1"
echo "## Soufflé components"
mkdir -p "$WORK/mod"; $OFFLINE souffle -F "$FS" -D "$WORK/mod" "$H/modules.dl" && echo "differ: $(wc -l < "$WORK/mod/differ.csv") rows"
echo "## SWI-Prolog modules"
(cd "$H" && $OFFLINE swipl modules.pl "$RELS" "$FS")
echo "## clingo files (no namespaces)"
$PY "$SPIKE/bin/tsv2lp.py" "$RELS" "$FS" > "$WORK/facts.lp"
(cd "$H" && $OFFLINE $CLINGO modules.lp "$WORK/facts.lp" --outf=0 -V0 | tr ' ' '\n' | grep -c differ | sed 's/^/differ: /;s/$/ rows (current\/1 is the union of both packs)/')
echo "######## a contradiction between rules"
echo "## clingo with a constraint: the whole program has no model"
cat "$SPIKE/rules/clingo/rules.lp" "$H/contradiction.lp" > "$SPIKE/rules/clingo/.contra.lp"
(cd "$SPIKE/rules/clingo" && run $OFFLINE $PY "$SPIKE/bin/run_clingo.py" .contra.lp "$RELS" "$FS")
rm -f "$SPIKE/rules/clingo/.contra.lp"
echo "## Soufflé with a relation that must stay empty"
{ echo '#include "rules.dl"'; cat "$H/contradiction.dl"; } > "$WORK/contra.dl"
$OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$FS" -D - "$WORK/contra.dl" 2>&1 | grep -A4 '^inconsistent'
$OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$FS" -D - "$WORK/contra.dl" 2>&1 | grep -A4 '^gate'
echo "######## Mangle: an anonymous variable inside a negated atom"
cat "$SPIKE/rules/mangle/rules.mg" "$H/negated_anonymous.mg" > "$WORK/na.mg"
run $OFFLINE "$TOOLS/mangle-run" -relations "$RELS" -facts "$FS" -rules "$WORK/na.mg"
