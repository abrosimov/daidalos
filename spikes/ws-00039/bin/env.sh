# Sourced by every qN.sh. TOOLS is the directory bin/setup.sh filled.
: "${TOOLS:?set TOOLS to the directory bin/setup.sh filled}"
SPIKE=$(cd "$(dirname "$0")" && pwd)
export JAVA_HOME="$TOOLS/jdk-25.0.5+8"
export PATH="$JAVA_HOME/bin:$TOOLS/quint/node_modules/.bin:$PATH"
export QUINT_HOME="$TOOLS/quint-home"
# The container this spike ran in sets these for its own proxy; they are not
# part of what is measured.
unset JAVA_TOOL_OPTIONS _JAVA_OPTIONS
OFFLINE="$SPIKE/bin/offline"
export APALACHE_MC="$TOOLS/apalache/bin/apalache-mc"
TLC="java -DTLA-Library=$TOOLS/apalib -cp $TOOLS/tla2tools.jar tlc2.TLC"
# Every run happens in a scratch copy, because Quint's Apalache backend writes
# _apalache-out/ into the working directory.
WORK=$(mktemp -d "$TOOLS/work.XXXXXX")
cp "$SPIKE/quint/counter.qnt" "$WORK/"
cd "$WORK"
# Prints the command, runs it, prints its exit code and wall time.
run() {
  echo "\$ $*"
  t0=$(date +%s.%N)
  "$@"
  rc=$?
  t1=$(date +%s.%N)
  printf 'exit %s, %.1f s\n\n' "$rc" "$(echo "$t1 - $t0" | bc)"
}
