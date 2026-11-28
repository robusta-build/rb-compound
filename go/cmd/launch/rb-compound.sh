#!/bin/sh
# Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md (R-GOFOUNDATION-22 to 25)
dir=$(cd "$(dirname "$0")" && pwd)
os=$(uname -s)
arch=$(uname -m)
case "$os/$arch" in
  Darwin/x86_64|darwin/x86_64) target=rb-compound-darwin-amd64 ;;
  Darwin/arm64|darwin/arm64) target=rb-compound-darwin-arm64 ;;
  Linux/x86_64|linux/x86_64) target=rb-compound-linux-amd64 ;;
  *)
    echo "rb-compound: no executable for $os/$arch" >&2
    exit 127
    ;;
esac
file="$dir/$target"
if [ ! -f "$file" ]; then
  echo "rb-compound: no executable for $os/$arch: $target absent" >&2
  exit 127
fi
if [ ! -x "$file" ]; then
  echo "rb-compound: $target: execute permission missing" >&2
  exit 126
fi
exec "$file" "$@"
