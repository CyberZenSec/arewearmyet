#!/bin/sh
set -eu

# Installs the latest hw-test binary for Linux into ~/.local/bin (or HW_TEST_DIR).

if [ "$(uname -s)" != "Linux" ]; then
  echo "hw-test only runs on Linux." >&2
  exit 1
fi

case "$(uname -m)" in
  aarch64|arm64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *)
    echo "hw-test has no build for $(uname -m). Releases are at https://github.com/birkskyum/arewearmyet/releases" >&2
    exit 1
    ;;
esac

for cmd in curl tar sha256sum; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "hw-test: $cmd is required to install." >&2
    exit 1
  fi
done

releases="${HW_TEST_RELEASES_URL:-https://github.com/birkskyum/arewearmyet/releases/latest}"
download="${HW_TEST_DOWNLOAD_URL:-https://github.com/birkskyum/arewearmyet/releases/download}"

if [ -n "${HW_TEST_VERSION:-}" ]; then
  version="${HW_TEST_VERSION#v}"
else
  latest=$(curl -fsSI -o /dev/null -w '%{redirect_url}' "$releases")
  if [ -z "$latest" ]; then
    latest=$(curl -fsSL -o /dev/null -w '%{url_effective}' "$releases")
  fi
  case "$latest" in
    */releases/tag/v*) version="${latest##*/releases/tag/v}" ;;
    *)
      echo "hw-test: could not look up the newest release at $releases" >&2
      exit 1
      ;;
  esac
fi

case "$version" in
  ''|*[!0-9.]*)
    echo "hw-test: unexpected release version '$version'" >&2
    exit 1
    ;;
esac

archive="hw-test-${version}-linux-${arch}.tar.gz"
tmp=$(mktemp -d)
staged=""
trap 'rm -rf "$tmp" ${staged:+"$staged"}' EXIT INT TERM

curl -fsSL -o "$tmp/checksums.txt" "${download}/v${version}/checksums.txt"
curl -fsSL -o "$tmp/$archive" "${download}/v${version}/${archive}"

want=$(awk -v f="$archive" '$2 == f || $2 == ("*" f) { print $1; exit }' "$tmp/checksums.txt")
if [ -z "$want" ]; then
  echo "hw-test: $archive is missing from checksums.txt" >&2
  exit 1
fi

got=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
if [ "$got" != "$want" ]; then
  echo "hw-test: checksum mismatch for $archive" >&2
  exit 1
fi

tar -xzf "$tmp/$archive" -C "$tmp" hw-test

dir="${HW_TEST_DIR:-$HOME/.local/bin}"
mkdir -p "$dir"
staged="$dir/.hw-test.new.$$"
cp "$tmp/hw-test" "$staged"
chmod 755 "$staged"
mv -f "$staged" "$dir/hw-test"
staged=""

echo "Installed hw-test $version to $dir/hw-test"
case ":${PATH:-}:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to PATH to run hw-test directly." ;;
esac
found=$(command -v hw-test 2>/dev/null || true)
if [ -n "$found" ] && [ "$found" != "$dir/hw-test" ]; then
  echo "Note: hw-test in PATH currently resolves to $found. Remove it or put $dir earlier in PATH." >&2
fi
