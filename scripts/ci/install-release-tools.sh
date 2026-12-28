#!/usr/bin/env bash
# Installs the exact tools a release is built with, each from its official
# archive and only when the archive has the SHA-256 written here.
# Usage: install-release-tools.sh <dir> <tool>...
#
# The tools are go and goreleaser, for Linux on amd64 and arm64. Each one
# goes into its own directory under <dir>, which must not hold it yet, and
# its bin directory is added to $GITHUB_PATH when that is set, ahead of
# anything the runner has installed.
#
# To change a version, change it here together with both checksums. go.dev
# lists Go's checksums, and each GoReleaser release carries a checksums.txt.
# Go's version must match go.mod, which scripts/ci/release_test.go checks.
# GoReleaser 2.18.0 added a config validation that failed a release with
# nothing in the repository having changed, so change its version only with
# a release to try it on.
set -euo pipefail

go_version=1.27.5
goreleaser_version=2.18.0

case "$(uname -s)-$(uname -m)" in
  Linux-x86_64)
    arch=amd64
    go_sha256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
    goreleaser_arch=x86_64
    goreleaser_sha256=41cdf49b653784b03a08013dd99e382cd5d463049e915c2d818eaed182ae6197
    ;;
  Linux-aarch64 | Linux-arm64)
    arch=arm64
    go_sha256=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
    goreleaser_arch=arm64
    goreleaser_sha256=1975566c9668e6f4247e6bb57656f21da13635c24d948ef47b1232e5c864a35b
    ;;
  *)
    echo "$0: no pinned tools for $(uname -s) on $(uname -m)" >&2
    exit 2
    ;;
esac

if [ $# -lt 2 ]; then
  echo "usage: $0 <dir> <tool>..." >&2
  exit 2
fi
dir="$1"
shift

scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT

# install_archive NAME URL SHA256 BIN downloads an archive, checks it, and
# unpacks it into $dir/NAME. BIN is the directory in it that holds the
# tool. Nothing is unpacked from an archive that fails the check.
install_archive() {
  local name="$1" url="$2" sha256="$3" bin="$4"
  if [ -e "$dir/$name" ]; then
    echo "$0: $dir/$name is already there, and a release installs its own copy" >&2
    exit 1
  fi
  curl -sSfL --proto '=https' --retry 3 -o "$scratch/$name.tar.gz" "$url"
  if ! echo "$sha256  $scratch/$name.tar.gz" | sha256sum --check --status; then
    echo "$0: $url does not have the pinned SHA-256 $sha256" >&2
    exit 1
  fi
  mkdir -p "$dir/$name"
  tar -xzf "$scratch/$name.tar.gz" -C "$dir/$name"
  if [ -n "${GITHUB_PATH:-}" ]; then
    echo "$dir/$name/$bin" >>"$GITHUB_PATH"
  fi
  echo "installed $name from $url"
}

for tool in "$@"; do
  case "$tool" in
    go)
      install_archive go "https://go.dev/dl/go${go_version}.linux-${arch}.tar.gz" "$go_sha256" go/bin
      ;;
    goreleaser)
      install_archive goreleaser "https://github.com/goreleaser/goreleaser/releases/download/v${goreleaser_version}/goreleaser_Linux_${goreleaser_arch}.tar.gz" "$goreleaser_sha256" .
      ;;
    *)
      echo "$0: no pinned tool named $tool" >&2
      exit 2
      ;;
  esac
done
