#!/bin/bash
# Q6: what Quint needs at run time, and the standalone binaries.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q6.sh > spikes/ws-00039/q6.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
N="$TOOLS/quint/node_modules"
echo "# the npm package"
node --version
python3 -I -c 'import json, sys; p = json.load(open(sys.argv[1])); print(p["version"], p["license"], p["engines"], p["bin"])' \
  "$N/@informalsystems/quint/package.json"
echo "packages in node_modules: $(find "$N" -name package.json -not -path '*/test/*' -exec dirname {} \; | grep -c .)"
du -sh "$N" "$N/@informalsystems/quint"
echo "# licences of node_modules"
node -e '
const fs = require("fs"), p = require("path"); const seen = {};
function walk(d) { for (const n of fs.readdirSync(d)) {
  if (n.startsWith(".")) continue; const f = p.join(d, n);
  if (n.startsWith("@")) { walk(f); continue }
  const j = p.join(f, "package.json");
  if (fs.existsSync(j)) { const k = JSON.parse(fs.readFileSync(j)); const l = typeof k.license == "string" ? k.license : JSON.stringify(k.license || k.licenses); (seen[l] = seen[l] || []).push(n) }
  const nm = p.join(f, "node_modules"); if (fs.existsSync(nm)) walk(nm) } }
walk(process.argv[1]); for (const [l, ns] of Object.entries(seen)) console.log(l, ns.length, ns.join(" "))' "$N"
echo "# the Rust evaluator quint downloads for run and test (both platforms)"
ls -l "$TOOLS"/dl/quint_evaluator-*
for a in x86_64 aarch64; do d=$(mktemp -d "$TOOLS/eval.XXXXXX"); tar xzf "$TOOLS/dl/quint_evaluator-$a-unknown-linux-gnu.tar.gz" -C "$d"
  file "$d/quint_evaluator" | cut -d, -f1-2; du -h "$d/quint_evaluator"
  echo "highest glibc symbol: $(strings "$d/quint_evaluator" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)"; done
echo "# the standalone binaries of the v0.35.0 release (deno compile)"
ls -l "$TOOLS"/dl/quint-linux-*
file "$TOOLS/dl/quint-linux-arm64" | cut -d, -f1-2
echo "highest glibc symbol (amd64): $(strings "$TOOLS/dl/quint-linux-amd64" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)"
echo "# the amd64 binary with no node on PATH, offline"
Q="$TOOLS/dl/quint-linux-amd64"
run env PATH="$JAVA_HOME/bin:/usr/bin:/bin" sh -c "command -v node; $OFFLINE $Q --version"
run env PATH="$JAVA_HOME/bin:/usr/bin:/bin" $OFFLINE "$Q" typecheck counter.qnt
run env PATH="$JAVA_HOME/bin:/usr/bin:/bin" $OFFLINE "$Q" test --main counterLock counter.qnt
run env PATH="$JAVA_HOME/bin:/usr/bin:/bin" $OFFLINE "$Q" verify --backend tlc --main counterLock --invariant MutualExclusion counter.qnt
