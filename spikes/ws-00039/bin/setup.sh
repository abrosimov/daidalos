#!/bin/bash
# Installs everything the probes run into $TOOLS (a directory outside the
# repository), with network access, and checks every download against a
# sha256: the pins.env digests for the TLA+ tools and the JDK, and the digests
# this spike recorded on 2026-11-28 for the Quint artefacts, which no pin
# names yet. Usage: TOOLS=/some/dir bash spikes/ws-00039/bin/setup.sh
set -eu
: "${TOOLS:?set TOOLS to a directory outside the repository}"
mkdir -p "$TOOLS/dl" "$TOOLS/quint-home"
cd "$TOOLS/dl"

fetch() { # url sha256 [file]
  f=${3:-$(basename "$1")}
  [ -f "$f" ] || curl -sSfL -o "$f" "$1"
  echo "$2  $f" | sha256sum -c -
}

# pins.env, linux/amd64. tla2tools.jar is a rolling build: upstream no longer
# serves the pinned bytes and the mirror release does not exist, so the check
# of the pinned digest fails, and the jar upstream serves today is checked
# against the digest this spike recorded instead (see README.md).
fetch https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar \
  67f9575c3b9ef7a0787b1bded34812862ffe79d711298e5a75b1a77720b19928 || {
  echo "pinned tla2tools.jar not served; checking the build served on 2026-11-28"
  echo "df7cef5d37bcca879817424c001696e07fd094d68a72690449af3045fd972469  tla2tools.jar" | sha256sum -c -
}
fetch https://github.com/apalache-mc/apalache/releases/download/v0.62.4/apalache-0.62.4.tgz \
  b781b53bba32fac14ac2e02b0332e1dc2edc64cb7b850c0608d8142cc7aa2ef4
fetch https://github.com/tlaplus/CommunityModules/releases/download/202610262215/CommunityModules-deps.jar \
  1c77d512e73ae9fde27103bee9115898fc9d62bea3a99313aeb5eb14c6284af6
fetch https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5%2B8/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz \
  68982529869257d0ee6b824ec5aa270ff8b118bb438670da0b97ebdab178d7fb

# What Quint 0.35.0 downloads on its own: the Apalache asset it names (same
# files as the pinned archive, other top directory), the Rust evaluator v0.8.0,
# and, for question 6, the standalone binaries of the release.
fetch https://github.com/apalache-mc/apalache/releases/download/v0.62.4/apalache.tgz \
  8ac8488422c30d552735bae11b92a2d014d8e02e8608702acc08f9a2d8a9abb2
fetch https://github.com/quint-co/quint/releases/download/evaluator/v0.8.0/quint_evaluator-x86_64-unknown-linux-gnu.tar.gz \
  774020b648a887f511d040fd564a8223c62a996b80f8dc50ea24d8630235be51
fetch https://github.com/quint-co/quint/releases/download/evaluator/v0.8.0/quint_evaluator-aarch64-unknown-linux-gnu.tar.gz \
  bba4edec6fc51a0491cc54add445b7204819cbcb013bd32222f5e97c00f126ef
fetch https://github.com/quint-co/quint/releases/download/v0.35.0/quint-linux-amd64 \
  97168714b661bda7383383f1104e1482d2fc5bda245ac8f49d292c17464c0b39
fetch https://github.com/quint-co/quint/releases/download/v0.35.0/quint-linux-arm64 \
  2f0cb3f6715303114b2a36f8c1fbe99bf7163929fd4caea754f5518249bd8ee4
chmod +x quint-linux-amd64 quint-linux-arm64

cd "$TOOLS"
[ -d jdk-25.0.5+8 ] || tar xzf dl/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5_8.tar.gz
[ -d apalache ] || { tar xzf dl/apalache-0.62.4.tgz && mv apalache-0.62.4 apalache; }
cp dl/tla2tools.jar dl/CommunityModules-deps.jar .
# The two modules the generated TLA+ extends besides the standard ones; only
# apalache.jar carries them.
mkdir -p apalib && (cd apalib && unzip -o -j -q ../apalache/lib/apalache.jar \
  tla2sany/StandardModules/Apalache.tla tla2sany/StandardModules/Variants.tla)

# Quint from npm, exactly 0.35.0.
mkdir -p quint && (cd quint && [ -f package.json ] || npm init -y >/dev/null; \
  npm install --no-fund --no-audit @informalsystems/quint@0.35.0)

# Quint's own layout under QUINT_HOME: what it would otherwise download.
mkdir -p quint-home/rust-evaluator-v0.8.0 quint-home/apalache-dist-0.62.4
tar xzf dl/quint_evaluator-x86_64-unknown-linux-gnu.tar.gz -C quint-home/rust-evaluator-v0.8.0
ln -sfn "$TOOLS/apalache" quint-home/apalache-dist-0.62.4/apalache
echo "setup done in $TOOLS"
