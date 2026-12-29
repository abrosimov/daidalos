#!/usr/bin/env bash
set -euo pipefail
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
die() {
  printf 'bootstrap: %s\n' "$*" >&2
  exit 1
}

# Installs the Go toolchain and Task into .hermetic, so that `task tidy` can
# generate internal/pb and tidy go.mod and go.sum on a host that has neither,
# the Renovate runner among them. Buf and protoc-gen-go need no install: they
# are go.mod tools, run through `go tool`.
#
# Versions and publisher SHA256 digests stay together so bootstrap needs no Go
# or Task. Go comes from the module proxy as golang.org/toolchain; its digests
# are of the proxy's module zips. Task's come from its release checksum manifest.
go_version=1.27.5
task_version=v3.51.1

case "${1:-}" in '' | --tools-only) ;; *) die 'usage: bootstrap.sh [--tools-only]' ;; esac
[ "$#" -le 1 ] || die 'usage: bootstrap.sh [--tools-only]'
base="$repo_root/.hermetic"
go_root="$base/stacks/go/toolchain"
case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; *) die 'supported operating systems: Darwin, Linux' ;; esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) die 'supported architectures: arm64, amd64' ;;
esac
case "$os/$arch" in
  darwin/amd64)
    go_digest=a81f9857a8c0b7894dea9881dadd966e6e30289f90d607138d4e6fe35d92eb8b
    task_digest=08b0a2107c56940e1fc7be15ebd5999f28a867925cfcd619393f8075fef67409
    ;;
  darwin/arm64)
    go_digest=1d2284c0d7ad8581c9013f112bbcf7d5d920bb1eaaf81c504acc11f0b9d536a0
    task_digest=a0330f0df20dd1187e323f284a7f365c0ea1f2f271c1e154811e9fc4724bed13
    ;;
  linux/amd64)
    go_digest=4759eb3a2fe575e774414e1d470f4ba6306dabcd41721064d788ef09836a1476
    task_digest=da7e92f0ff961ef2aae7cfecbad8d1fd2a08d7b09ba968673adf7ff389b243b5
    ;;
  linux/arm64)
    go_digest=925e6c32e83fc4081e5728484cfb43feefb530e39d38ee355a9753dba7d0993e
    task_digest=49c58bb00eff2449a5553f3b3e694fc424e0dc04d5c669d8831126daee1000f8
    ;;
esac

mkdir -p "$base/bin" "$base/cache" "$(dirname "$go_root")"
lock="$base/bootstrap.lock"
mkdir "$lock" 2>/dev/null || die "bootstrap lock exists: $lock; check for another bootstrap before removing it"
staging=
trap '[ -z "$staging" ] || rm -rf "$staging"; rmdir "$lock"' EXIT
staging=$(mktemp -d "$base/cache/bootstrap.XXXXXX")

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

download() {
  local url=$1 digest=$2 destination=$3
  if [ -f "$destination" ]; then
    [ "$(sha256_of "$destination")" = "$digest" ] || die "SHA256 mismatch in cache: $destination"
    return
  fi
  printf 'bootstrap: downloading %s\n' "${url##*/}"
  curl -fsSL --retry 3 --retry-max-time 30 "$url" -o "$staging/download"
  [ "$(sha256_of "$staging/download")" = "$digest" ] || die "SHA256 mismatch: $url"
  mv "$staging/download" "$destination"
}

installed() {
  local target=$1 digest=$2 receipt=$3 archive_hash binary_hash
  [ -x "$target" ] && [ -f "$receipt" ] || return 1
  read -r archive_hash binary_hash < "$receipt" || return 1
  [ "$archive_hash" = "$digest" ] && [ "$(sha256_of "$target")" = "$binary_hash" ]
}

receipt_write() {
  printf '%s %s\n' "$2" "$(sha256_of "$1")" > "$3"
}

install_go() {
  local module archive receipt
  module="golang.org/toolchain@v0.0.1-go${go_version}.${os}-${arch}"
  archive="$base/cache/go${go_version}.${os}-${arch}.zip"
  receipt="$base/cache/go.receipt"
  [ ! -f "$archive" ] || [ "$(sha256_of "$archive")" = "$go_digest" ] || die "SHA256 mismatch in cache: $archive"
  if installed "$go_root/bin/go" "$go_digest" "$receipt"; then
    printf 'bootstrap: Go %s already installed\n' "$go_version"
    return
  fi
  download "https://proxy.golang.org/golang.org/toolchain/@v/v0.0.1-go${go_version}.${os}-${arch}.zip" "$go_digest" "$archive"
  unzip -q "$archive" -d "$staging"
  # A module zip carries no file modes; mark executable what Go's own toolchain
  # switch marks: the commands and the tool directory.
  chmod 0755 "$staging/$module"/bin/* "$staging/$module"/pkg/tool/*/*
  if [ -e "$go_root" ]; then
    mv "$go_root" "$(mktemp -d "$base/cache/previous-go.XXXXXX")/toolchain"
  fi
  mv "$staging/$module" "$go_root"
  receipt_write "$go_root/bin/go" "$go_digest" "$receipt"
}

install_task() {
  local archive target receipt
  archive="$base/cache/task-${task_version}-${os}-${arch}.tar.gz"
  target="$base/bin/task"
  receipt="$base/cache/task.receipt"
  [ ! -f "$archive" ] || [ "$(sha256_of "$archive")" = "$task_digest" ] || die "SHA256 mismatch in cache: $archive"
  if installed "$target" "$task_digest" "$receipt"; then
    printf 'bootstrap: task %s already installed\n' "$task_version"
    return
  fi
  download "https://github.com/go-task/task/releases/download/${task_version}/task_${os}_${arch}.tar.gz" "$task_digest" "$archive"
  mkdir -p "$staging/unpack-task"
  tar -xzf "$archive" -C "$staging/unpack-task" task
  cp "$staging/unpack-task/task" "$staging/task"
  chmod 0755 "$staging/task"
  mv "$staging/task" "$target"
  receipt_write "$target" "$task_digest" "$receipt"
}

install_go
install_task
printf 'bootstrap: tools ready in %s\n' "$base"
