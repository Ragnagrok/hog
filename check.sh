#!/usr/bin/env bash
# Builds every example, as a program and as a web page, runs the tests of those
# that have some (in files that end in Test.hgo), and checks that every .hgo
# file is as hago fmt lays it out. With something that has a screen of its own
# (xvfb-run or cage), each game is played for a second with no window, too.
#
# hago comes from $HAGO, or is built from a clone of Ragnagrok/hago next to
# this repo, or is the one on the PATH.
set -euo pipefail
cd "$(dirname "$0")"
if [ -n "${HAGO:-}" ]; then
  hago=$HAGO
elif [ -d ../hago ]; then
  (cd ../hago && cabal build -v0 exe:hago)
  hago=$(cd ../hago && cabal list-bin -v0 exe:hago)
else
  hago=hago
fi
export HAGO=$hago
"$hago" fmt --check lib/*.hgo lib/Hog/*.hgo examples/*/*.hgo
for test in examples/*/*Test.hgo; do
  "$hago" test -i lib "$test"
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for game in examples/*/; do
  name=$(basename "$game")
  ./hog build "$game" -o "$tmp/$name" >/dev/null
  ./hog web "$game" -o "$tmp/web-$name" >/dev/null
  test -s "$tmp/$name" && test -s "$tmp/web-$name/game.wasm"
  if command -v xvfb-run >/dev/null || command -v cage >/dev/null; then
    ./hog shot "$game" -o "$tmp/$name.png" -at 1,60 -hold 1-60:right -press 30:space >/dev/null
  fi
  echo "ok   $name"
done
