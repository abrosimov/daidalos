# Sourced by every qN.sh. TOOLS is the directory bin/setup.sh filled.
: "${TOOLS:?set TOOLS to the directory bin/setup.sh filled}"
SPIKE=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
REPO=$(cd "$SPIKE/../.." && pwd)
export PATH="$TOOLS/souffle/usr/bin:$TOOLS/mcpp/usr/bin:$TOOLS/swipl/bin:$TOOLS/venv/bin:$PATH"
export LD_LIBRARY_PATH="$TOOLS/mcpp/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export LANG=C.UTF-8 LC_ALL=C.UTF-8
SCASP="swipl -p library=$TOOLS/src/scasp/prolog $TOOLS/src/scasp/app/scasp.pl"
CLINGO="$TOOLS/venv/bin/python -I -m clingo"
PY="$TOOLS/venv/bin/python -I"
WORK=$(mktemp -d "$TOOLS/work.XXXXXX")
# Prints the command, runs it, prints its exit code and wall time.
run() {
  local c="$*"; echo "\$ ${c//$TOOLS/\$TOOLS}"
  t0=$(date +%s.%N)
  "$@"
  rc=$?
  t1=$(date +%s.%N)
  printf 'exit %s, %.2f s\n\n' "$rc" "$(echo "$t1 - $t0" | bc)"
}
# merge DIR... : the union of the fact directories into a new directory, one file
# per relation of facts/RELATIONS.tsv, empty where no directory has rows.
merge() {
  local out; out=$(mktemp -d "$WORK/facts.XXXX")
  grep -v '^#' "$SPIKE/facts/RELATIONS.tsv" | cut -f1 | while read -r rel; do
    for d in "$@"; do [ -f "$d/$rel.facts" ] && cat "$d/$rel.facts"; done | LC_ALL=C sort -u > "$out/$rel.facts"
  done
  echo "$out"
}
OFFLINE="$SPIKE/bin/offline"
RELS="$SPIKE/facts/RELATIONS.tsv"
# Each engine on a facts directory, the full rule set unless a rules file is
# given, printing finding/gate/missing rows tab-separated in the order the
# engine produces them.
souffle_run() { # DIR [RULES.dl]
  local out; out=$(mktemp -d "$WORK/sf.XXXX")
  $OFFLINE souffle -I "$SPIKE/rules/souffle" -F "$1" -D "$out" "${2:-${SOUFFLE_RULES:-$SPIKE/rules/souffle/rules.dl}}" || return $?
  for r in finding gate missing; do
    [ -f "$out/$r.csv" ] && sed "s/^/$r\t/" "$out/$r.csv"
  done
  return 0
}
prolog_run() { # DIR [RULES.pl]
  (cd "$SPIKE/rules/prolog" && $OFFLINE swipl main.pl "$RELS" "$1" "${2:-rules.pl}")
}
clingo_run() { # DIR [RULES.lp] [clingo options]
  local d=$1 r=${2:-$SPIKE/rules/clingo/rules.lp}; shift; shift || true
  (cd "$SPIKE/rules/clingo" && $OFFLINE $PY "$SPIKE/bin/run_clingo.py" "$r" "$RELS" "$d" "$@")
}
mangle_run() { # DIR [RULES.mg]
  $OFFLINE "$TOOLS/mangle-run" -store "${MANGLE_STORE:-multi}" -relations "$RELS" -facts "$1" -rules "${2:-$SPIKE/rules/mangle/rules.mg}"
}
# timed FILE CMD...: like run, with the command's standard output in FILE.
timed() {
  local f=$1; shift
  local c="$*"; echo "\$ ${c//$TOOLS/\$TOOLS} > $(basename "$f")"
  t0=$(date +%s.%N)
  "$@" > "$f"
  rc=$?
  t1=$(date +%s.%N)
  printf 'exit %s, %.2f s\n' "$rc" "$(echo "$t1 - $t0" | bc)"
}
