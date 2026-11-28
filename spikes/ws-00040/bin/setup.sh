#!/bin/bash
# Installs every candidate into $TOOLS, outside the repository. The only
# step of the spike with network access; every qN.sh runs offline after it.
# TOOLS=/some/dir bash spikes/ws-00040/bin/setup.sh
set -euo pipefail
: "${TOOLS:?set TOOLS to a directory outside the repository}"
SPIKE=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$TOOLS/dl" "$TOOLS/src"
cd "$TOOLS"

# Soufflé 2.5: the release .deb for Ubuntu 22.04, unpacked, not installed.
# The release publishes no linux/arm64 asset. mcpp, its preprocessor, comes
# from Ubuntu's archive the same way.
if [ ! -x souffle/usr/bin/souffle ]; then
  mkdir -p dl/souffle && cd dl/souffle
  curl -sSL -o souffle-2.5-amd64.deb \
    https://github.com/souffle-lang/souffle/releases/download/2.5/x86_64-ubuntu-2204-souffle-2.5-Linux.deb
  echo "7543cd52d6f3a90e4854a3a43123121ff8863e0810752a3586d22c8fb583a6fb  souffle-2.5-amd64.deb" | sha256sum -c
  dpkg-deb -x souffle-2.5-amd64.deb "$TOOLS/souffle"
  cd "$TOOLS"
fi
if [ ! -x mcpp/usr/bin/mcpp ]; then
  mkdir -p dl/mcpp && cd dl/mcpp
  apt-get download mcpp libmcpp0
  for d in *.deb; do dpkg-deb -x "$d" "$TOOLS/mcpp"; done
  cd "$TOOLS"
fi

# clingo 5.8.0 and xclingo 2.0b24 from PyPI (xclingo pins clingo 5.8.0).
# xclingo needs Python <= 3.12: on 3.13 importlib.resources.read_text no
# longer takes resource=, and every explanation with --auto-tracing or a
# constraint fails with a TypeError.
[ -x venv/bin/python ] || python3 -m venv venv
venv/bin/pip -q install clingo==5.8.0 xclingo==2.0b24
[ -x venv312/bin/python ] || /usr/bin/python3.12 -m venv venv312
venv312/bin/pip -q install clingo==5.8.0 xclingo==2.0b24

# SWI-Prolog 11.0.0 built from the tag (swi-prolog.org is not reachable from
# here, so neither the source tarball nor pack_install works).
if [ ! -x swipl/bin/swipl ]; then
  [ -d src/swipl ] || git clone -q --depth 1 --branch V11.0.0 --recurse-submodules --shallow-submodules \
    https://github.com/SWI-Prolog/swipl-devel src/swipl
  test "$(git -C src/swipl rev-parse HEAD)" = aa18cf196d2e618514558fcb650b8d2dd8c35d7e
  mkdir -p src/swipl/build && cd src/swipl/build
  cmake -G Ninja -DCMAKE_INSTALL_PREFIX="$TOOLS/swipl" -DCMAKE_BUILD_TYPE=Release \
    -DSWIPL_PACKAGES_X=OFF -DSWIPL_PACKAGES_JAVA=OFF -DSWIPL_PACKAGES_ODBC=OFF \
    -DSWIPL_PACKAGES_PYTHON=OFF -DSWIPL_PACKAGES_QT=OFF -DINSTALL_DOCUMENTATION=OFF -DBUILD_TESTING=OFF .. > "$TOOLS/swipl-cmake.log"
  ninja > "$TOOLS/swipl-build.log" && ninja install > "$TOOLS/swipl-install.log"
  cd "$TOOLS"
fi
# s(CASP) 2.0.1 from its repository, used from the checkout.
if [ ! -d src/scasp ]; then
  git clone -q https://github.com/SWI-Prolog/sCASP src/scasp
  git -C src/scasp checkout -q V2.0.1
fi
test "$(git -C src/scasp rev-parse HEAD)" = 1d221fcab1b864f3ac2e866978aa3b77ddbea578

# Mangle v0.7.0 is a Go module (codeberg.org/TauCeti/mangle-go); go.sum in
# spikes/ws-00040/mangle pins it. Build the driver once, for both platforms.
(cd "$SPIKE/mangle" && go build -trimpath -o "$TOOLS/mangle-run" . \
  && GOARCH=arm64 go build -trimpath -o "$TOOLS/mangle-run-arm64" .)
echo "setup done"
