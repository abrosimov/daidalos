#!/bin/bash
# Q3: the explanation each engine gives for three findings:
#  F1 R06, an anchor on a superseded invariant (transitive);
#  F2 R19, a requirement on an invariant that is not established (three levels, negation);
#  F3 R14, a handoff claim an observed run contradicts (claim against observation);
# and, for the limits, R09 (an aggregate).
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q3.sh > spikes/ws-00040/q3.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
F=$(merge "$SPIKE/facts/real" "$SPIKE/facts/synthetic")
F1='finding("R06", "blocking", "validation-matches-the-directory-and-the-manifest", "INV-00017 -> INV-00035")'
F2='finding("R19", "warning", "REQ-00023", "INV-00017")'
F3='finding("R14", "blocking", "H-1/C-4", "observed run failed: template:counter.proof")'
F4='finding("R09", "info", "high", "13/16/81")'

echo "######## Soufflé: -t explain (provenance), scripted on stdin"
printf '%s\n' 'setdepth 10' "explain $F1" "explain $F2" "explain $F3" "explain $F4" 'exit' > "$WORK/explain.txt"
run $OFFLINE souffle -t explain -I "$SPIKE/rules/souffle" -F "$F" -D "$WORK" "$SPIKE/rules/souffle/rules.dl" < "$WORK/explain.txt"
echo "# the same with explainnegation for the negated premise of F2"
printf '%s\n' 'setdepth 10' 'explainnegation established("INV-00017")' 'exit' > "$WORK/explneg.txt"
run $OFFLINE souffle -t explain -I "$SPIKE/rules/souffle" -F "$F" -D "$WORK" "$SPIKE/rules/souffle/rules.dl" < "$WORK/explneg.txt"

echo "######## SWI-Prolog: rules/prolog/why.pl, a meta-interpreter over clause/2"
cd "$SPIKE/rules/prolog"
run $OFFLINE swipl explain.pl "$RELS" "$F" \
  "finding('R06', blocking, 'validation-matches-the-directory-and-the-manifest', D)" \
  "finding('R19', warning, 'REQ-00023', 'INV-00017')" \
  "finding('R14', blocking, 'H-1/C-4', W)" \
  "finding('R09', info, high, D)"

echo "######## s(CASP) 2.0.1: rules/scasp/r19.pl, F2 only"
cp "$SPIKE/rules/scasp/r19.pl" "$WORK/"
echo "# on every fact of the five relations it reads, 60 s budget"
$PY "$SPIKE/bin/tsv2pl.py" "$RELS" "$F" anchor fm_link note invariant requirement > "$WORK/facts.pl"
wc -l < "$WORK/facts.pl"
(cd "$WORK" && run timeout 60 $OFFLINE $SCASP --tree --human -s1 r19.pl < /dev/null)
echo "# on the 38 facts that name REQ-00023, SC-00027, INV-00017 or INV-00035"
$PY "$SPIKE/bin/tsv2pl.py" "$RELS" "$F" anchor fm_link note invariant requirement \
  | grep -E "'(REQ-00023|SC-00027|INV-00017|INV-00035)'" > "$WORK/facts.pl"
wc -l < "$WORK/facts.pl"
(cd "$WORK" && run timeout 60 $OFFLINE $SCASP --tree --human --short -s1 r19.pl < /dev/null)

echo "######## clingo: xclingo 2.0b24 on rules/xclingo/r06.lp, F1 only"
$PY "$SPIKE/bin/tsv2lp.py" "$RELS" "$F" > "$WORK/facts.lp"
run $OFFLINE "$TOOLS/venv312/bin/xclingo" "$SPIKE/rules/xclingo/r06.lp" "$WORK/facts.lp"
echo "# xclingo on Python 3.13 with --auto-tracing all (no annotations), the full rules"
printf '%s\n' '%!show_trace {finding("R06","blocking","validation-matches-the-directory-and-the-manifest",D)}.' > "$WORK/show.lp"
(cd "$SPIKE/rules/clingo" && run $OFFLINE "$TOOLS/venv/bin/xclingo" --auto-tracing all rules.lp "$WORK/facts.lp" "$WORK/show.lp" 2>&1 | tail -3)
echo "# the same on Python 3.12"
(cd "$SPIKE/rules/clingo" && run $OFFLINE "$TOOLS/venv312/bin/xclingo" --auto-tracing all rules.lp "$WORK/facts.lp" "$WORK/show.lp" 2>&1 | head -20)

echo "######## Mangle: provenance.BuildFromRecording, through mangle/main.go -why"
for g in "$F1" "$F2" "$F3" "$F4"; do
  run $OFFLINE "$TOOLS/mangle-run" -relations "$RELS" -facts "$F" -rules "$SPIKE/rules/mangle/rules.mg" -why "$g"
done

echo "# Mangle again on F1 and F3, with the anonymous variables of the rules they use named"
sed -e 's/anchor(S, _, N, _, _, _), superseded_tc/anchor(S, Rel, N, Hd, Fl, Ln), superseded_tc/' \
    -e 's/failed(C) :- run(_, C, "fail")/failed(C) :- run(Rn, C, "fail")/' \
    -e 's/current(N) :- note(N, _, S, H)/current(N) :- note(N, Ty, S, H)/' \
    "$SPIKE/rules/mangle/rules.mg" > "$WORK/named.mg"
diff "$SPIKE/rules/mangle/rules.mg" "$WORK/named.mg"
for g in "$F1" "$F3"; do
  run $OFFLINE "$TOOLS/mangle-run" -relations "$RELS" -facts "$F" -rules "$WORK/named.mg" -why "$g"
done
