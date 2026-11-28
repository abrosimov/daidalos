#!/bin/bash
# Q9: footprint, platforms, licences and maintenance. Needs the network for
# the PyPI queries and the blobless clones; everything else reads $TOOLS.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q9.sh > spikes/ws-00040/q9.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
sz() { for p in "$@"; do du -sh --apparent-size "$p" 2>/dev/null; done | awk '{printf "  %-8s %s\n", $1, $2}' | sed "s|$TOOLS|\$TOOLS|"; }
echo "######## sizes on linux/amd64"
echo "## Soufflé 2.5 (.deb unpacked)"; sz "$TOOLS/souffle/usr/bin/souffle" "$TOOLS/souffle" "$TOOLS/dl/souffle/souffle-2.5-amd64.deb" "$TOOLS/mcpp"
ldd "$TOOLS/souffle/usr/bin/souffle" | awk '{print "    " $1}'
echo "## SWI-Prolog 11.0.0 (built without X11, Java, ODBC, Python, Qt, documentation)"; sz "$TOOLS/swipl" $(find "$TOOLS/swipl" -name 'libswipl.so.*.*' | head -1) "$TOOLS/swipl/lib/swipl/boot.prc" "$TOOLS/src/scasp/prolog"
ldd "$TOOLS/swipl/bin/swipl" | awk '{print "    " $1}'
echo "## clingo 5.8.0 (the PyPI wheel is the Python module; it installs no clingo executable)"
sz "$TOOLS/venv/lib/python3.13/site-packages/clingo" "$TOOLS/venv/lib/python3.13/site-packages/xclingo" "$TOOLS/venv/lib/python3.13/site-packages/clingraph" "$TOOLS/venv"
ls "$TOOLS/venv/bin" | grep -i -E 'clingo|gringo|clasp' | sed 's/^/  bin: /'
$TOOLS/venv/bin/pip list 2>/dev/null | grep -v -E '^(pip|Package|---)' | sed 's/^/  /'
echo "## Mangle v0.7.0 driver (mangle/main.go, -trimpath)"; sz "$TOOLS/mangle-run" "$TOOLS/mangle-run-arm64"
file "$TOOLS/mangle-run" "$TOOLS/mangle-run-arm64" | sed "s|$TOOLS|\$TOOLS|;s/BuildID[^,]*, //"
(cd "$SPIKE/mangle" && go list -m all | sed 's/^/  module: /')
echo "######## linux/arm64 artefacts"
echo "## clingo wheels on PyPI for 5.8.0"
$PY -c 'import json,urllib.request;d=json.load(urllib.request.urlopen("https://pypi.org/pypi/clingo/5.8.0/json"));[print("  ",u["filename"],u["size"]) for u in d["urls"] if "linux" in u["filename"] and "cp313" in u["filename"]]'
echo "## Soufflé 2.5 release assets: the GitHub API and release pages answer 403 here; probing the asset names"
for a in x86_64-ubuntu-2204-souffle-2.5-Linux.deb x86_64-ubuntu-2404-souffle-2.5-Linux.deb aarch64-ubuntu-2204-souffle-2.5-Linux.deb arm64-ubuntu-2204-souffle-2.5-Linux.deb x86_64-fedora-39-souffle-2.5-Linux.rpm; do
  printf '  %-45s %s\n' $a "$(curl -s -o /dev/null -w '%{http_code}' -I -L https://github.com/souffle-lang/souffle/releases/download/2.5/$a)"
done
echo "## SWI-Prolog: Ubuntu's archive (9.0.4) and the source build; no upstream Linux binary"
apt-cache policy swi-prolog-nox | head -3 | sed 's/^/  /'
echo "######## maintenance (blobless clones, read on $(date -u +%F))"
mkdir -p "$TOOLS/meta"
for r in souffle-lang/souffle potassco/clingo SWI-Prolog/swipl-devel SWI-Prolog/sCASP bramucas/xclingo2 google/mangle; do
  d="$TOOLS/meta/${r#*/}"
  [ -d "$d" ] || git clone -q --filter=blob:none --no-checkout "https://github.com/$r" "$d" 2>&1 | tail -1
  echo "## $r: HEAD $(git -C "$d" log -1 --format='%h %cs' HEAD)"
  echo "  commits since 2026-05-28: $(git -C "$d" rev-list --count --since=2026-05-28 HEAD), since 2025-11-28: $(git -C "$d" rev-list --count --since=2025-11-28 HEAD)"
  echo "  newest tags: $(git -C "$d" for-each-ref --sort=-creatordate --count=5 --format='%(refname:short) %(creatordate:short)' refs/tags | tr '\n' ';')"
  echo "  authors since 2026-05-28: $(git -C "$d" shortlog -sn --since=2026-05-28 HEAD | head -4 | awk '{$1=$1};1' | tr '\n' ';')"
done
echo "######## licences (the LICENSE file at each HEAD above, first lines; and the installed metadata)"
for r in souffle sCASP clingo xclingo2 mangle; do
  printf '  %-10s %s\n' $r "$({ git -C "$TOOLS/meta/$r" show HEAD:LICENSE 2>/dev/null || git -C "$TOOLS/meta/$r" show HEAD:LICENSE.md 2>/dev/null; } | grep -v '^ *$' | head -2 | tr '\n' ' ' | cut -c1-110)"
done
printf '  %-10s %s\n' swipl "$(grep -v '^ *$' "$TOOLS/src/swipl/LICENSE" | head -2 | tr '\n' ' ' | cut -c1-110)"
printf '  %-10s %s\n' clingo "$($TOOLS/venv/bin/pip show clingo 2>/dev/null | grep -i '^license')"
printf '  %-10s %s\n' xclingo "$($TOOLS/venv/bin/pip show xclingo 2>/dev/null | grep -i '^license')"
M=$(cd "$SPIKE/mangle" && go env GOMODCACHE)/codeberg.org/!tau!ceti/mangle-go@v0.7.0
printf '  %-10s %s\n' mangle-go "$(grep -v '^ *$' "$M/LICENSE" | head -2 | tr '\n' ' ' | cut -c1-110)"
echo "## PyPI upload dates"
for p in clingo/5.8.0 clingo/5.8.3 xclingo/2.0b24; do
  $PY -c 'import json,sys,urllib.request;d=json.load(urllib.request.urlopen("https://pypi.org/pypi/"+sys.argv[1]+"/json"));print("  ",sys.argv[1],min(u["upload_time"] for u in d["urls"]), d["info"].get("home_page") or d["info"].get("project_urls"))' $p
done
echo "## codeberg.org/TauCeti/mangle-go (Mangle's home since it left Google; GitHub is a mirror)"
git ls-remote https://codeberg.org/TauCeti/mangle-go HEAD 2>&1 | head -2 | sed 's/^/  /'
curl -s https://proxy.golang.org/codeberg.org/!tau!ceti/mangle-go/@v/list | sort -V | tr '\n' ' '; echo
curl -s https://proxy.golang.org/codeberg.org/!tau!ceti/mangle-go/@latest; echo
grep -m3 -n 'Released' "$M/CHANGELOG.md" | sed 's/^/  CHANGELOG /'
