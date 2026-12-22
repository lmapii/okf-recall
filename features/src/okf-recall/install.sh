#!/bin/sh
# Installs okf-recall from its GitHub releases. Runs as root, as a dev container
# Feature or from a Dockerfile. VERSION is a release such as 0.1.0, or "latest".
set -eu

repo=https://github.com/lmapii/okf-recall
version=${VERSION:-latest}

fail() {
  echo "okf-recall: $1" >&2
  exit 1
}

case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "no download for $(uname -m)" ;;
esac

if ! command -v curl >/dev/null; then
  if command -v apt-get >/dev/null; then
    apt-get update
    apt-get install -y --no-install-recommends ca-certificates curl
    rm -rf /var/lib/apt/lists/*
  elif command -v apk >/dev/null; then
    apk add --no-cache ca-certificates curl
  else
    fail "curl is needed"
  fi
fi

if [ "$version" = latest ]; then
  # Redirects to .../releases/tag/v1.2.3, or to .../releases if there is none.
  page=$(curl -fsSL -o /dev/null -w '%{url_effective}' "$repo/releases/latest")
  case "$page" in
    */tag/v*) version=${page##*/tag/} ;;
    *) fail "there is no full release yet, set a version from $repo/releases" ;;
  esac
fi
version=${version#v}

file="okf-recall_${version}_linux_${arch}.tar.gz"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
cd "$dir"
curl -fsSLO "$repo/releases/download/v$version/$file"
curl -fsSLO "$repo/releases/download/v$version/checksums.txt"
grep " $file\$" checksums.txt | sha256sum -c -
tar -xzf "$file" okf-recall
mkdir -p /usr/local/bin
install -m 755 okf-recall /usr/local/bin/okf-recall
