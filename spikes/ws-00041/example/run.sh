#!/usr/bin/env bash
# Runs the worked example of vocabulary-v1.md on Mangle, with the driver of
# spikes/ws-00040/mangle built outside the repository and changed in one line
# only: it also prints undecided/3. Then runs the vocabulary check (check.py)
# on rules.mg and on a mutant with a misspelt constant and a wrong join.
#
#   bash spikes/ws-00041/example/run.sh > spikes/ws-00041/example/run.txt
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -r "$here/../../ws-00040/mangle" "$work/drv"
sed -i 's/{Symbol: "missing", Arity: 3}}/{Symbol: "missing", Arity: 3}, {Symbol: "undecided", Arity: 3}}/' "$work/drv/main.go"
(cd "$work/drv" && go build -o "$work/mg" .)
awk -F'\t' '!/^#/ && $3 != "derived"' "$here/../RELATIONS.tsv" > "$work/base.tsv"
python3 -I "$here/facts.py" "$work/facts"
for d in final r1_stale_run r1_unevidenced r1_proposed_asm r1_wrong_kind r1_undecided r2_old_replay r3_failed_run; do
  echo "== $d"
  "$work/mg" -relations "$work/base.tsv" -facts "$work/facts/$d" -rules "$here/rules.mg" | sort
done
echo "== vocabulary check: rules.mg"
python3 -I "$here/check.py" "$here/../RELATIONS.tsv" "$here/../TYPES.tsv" "$here/rules.mg"
sed 's/inv_kind(I, K), ref_kind_testable(K)/inv_kind(I, "savety"), ref_kind_testable(K)/; s/anchor_on_test(S, T), test_passed_now(T)/anchor_on_test(S, I), test_passed_now(T)/' \
  "$here/rules.mg" > "$work/mutant.mg"
echo "== mutant on Mangle (misspelt constant, test key joined with a note)"
"$work/mg" -relations "$work/base.tsv" -facts "$work/facts/final" -rules "$work/mutant.mg" | sort
echo "== vocabulary check: mutant"
python3 -I "$here/check.py" "$here/../RELATIONS.tsv" "$here/../TYPES.tsv" "$work/mutant.mg" || true
