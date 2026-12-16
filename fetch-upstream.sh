#!/bin/sh
# Fetches the upstream sources of upstream.env into ./src (git-ignored), checks the pinned commit and that upstream's
# Dockerfile and entrypoint are still the ones this build replaces (upstream/).
# Usage: ./fetch-upstream.sh
set -eu
cd "$(dirname "$0")"
# shellcheck source=upstream.env
. ./upstream.env
case "$TELEPUSH_VERSION" in *[!0-9.]* | '') echo "bad TELEPUSH_VERSION '$TELEPUSH_VERSION'" >&2; exit 1 ;; esac
case "$TELEPUSH_COMMIT" in *[!0-9a-f]* | '') echo "bad TELEPUSH_COMMIT '$TELEPUSH_COMMIT'" >&2; exit 1 ;; esac
rm -rf src
git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$TELEPUSH_VERSION" https://github.com/muety/telepush.git src
got=$(git -C src rev-parse HEAD)
if [ "$got" != "$TELEPUSH_COMMIT" ]; then
  echo "tag $TELEPUSH_VERSION is commit $got, expected $TELEPUSH_COMMIT (upstream.env)" >&2
  exit 1
fi
rc=0
for f in Dockerfile docker/entrypoint.sh; do
  if ! cmp -s "src/$f" "upstream/$(basename "$f")"; then
    echo "upstream $f of $TELEPUSH_VERSION differs from upstream/$(basename "$f"): compare, port the change into" >&2
    echo "Dockerfile / rebuild/env.go, then copy it: cp src/$f upstream/" >&2
    diff -u "upstream/$(basename "$f")" "src/$f" >&2 || true
    rc=1
  fi
done
[ "$rc" = 0 ] || exit 1
if [ -e src/aaa_rebuild ] || [ -e src/zz_rebuild_import.go ]; then
  echo "upstream now has src/aaa_rebuild or src/zz_rebuild_import.go: rename ours" >&2
  exit 1
fi
echo "upstream telepush $TELEPUSH_VERSION ($TELEPUSH_COMMIT) in ./src"
