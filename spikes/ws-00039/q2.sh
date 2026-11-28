#!/bin/bash
# Q2: quint verify against the pinned Apalache 0.62.4 with the network blocked,
# and what Quint tries to download when the pre-installed tools are absent.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00039/q2.sh > spikes/ws-00039/q2.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
echo "# the network namespace: no route, no DNS, loopback up"
run $OFFLINE sh -c 'cat /proc/net/route; curl -sS -m5 https://github.com >/dev/null'

echo "# an empty QUINT_HOME, offline: what quint reaches for"
EMPTY=$(mktemp -d "$TOOLS/empty-home.XXXXXX")
run $OFFLINE env QUINT_HOME="$EMPTY" quint test --main counterLock counter.qnt
run $OFFLINE env QUINT_HOME="$EMPTY" quint verify --main counterLock --invariant MutualExclusion counter.qnt
find "$EMPTY"

echo "# the layout under QUINT_HOME that setup.sh made"
ls -l "$QUINT_HOME" "$QUINT_HOME"/apalache-dist-0.62.4

echo "# holds: the instance of template/Counter.cfg, 18 steps as counter.apalache.mutex"
run $OFFLINE quint verify --main counterLock --invariant MutualExclusion --max-steps 18 counter.qnt
echo "# the contrast, with the ITF Quint writes"
mkdir -p itf
run $OFFLINE quint verify --main counterNoLock --invariant MutualExclusion --max-steps 10 \
  --out-itf itf/verify_nolock.itf.json counter.qnt
ls _apalache-out/server/*/

echo "# server mode: an Apalache server started beforehand on another port"
run $OFFLINE sh -c '"$0" server --port=9911 > server.log 2>&1 & s=$!
  until python3 -I -c "import socket; socket.create_connection((\"127.0.0.1\", 9911), 1)" 2>/dev/null; do sleep 0.5; done
  quint verify --server-endpoint localhost:9911 --main counterNoLock --invariant MutualExclusion --max-steps 10 counter.qnt
  rc=$?; kill $s; exit $rc' "$APALACHE_MC"

echo "# another --apalache-version than the one installed"
run $OFFLINE quint verify --apalache-version 0.63.0 --main counterLock --invariant MutualExclusion --max-steps 2 counter.qnt
