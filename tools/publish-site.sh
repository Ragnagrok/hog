#!/usr/bin/env bash
# Copies Hög's page and its playable examples to the website, hago.ragnagrok.com,
# which lives in the Ragnagrok/ragnagrok-web monorepo (apps/hago-book): docs/site.md
# becomes content/hog.md, docs/icon.svg public/hog.svg, and each example below is
# built for the web with `hog web` into public/hog/EXAMPLE/ (index.html, game.wasm,
# wasm_exec.js). The examples not below any more are removed from there.
#
#   HAGO=path/to/hago tools/publish-site.sh ../ragnagrok-web
#
# Then build and commit there. Each example is some 21 MB (5 MB with gzip), and the
# site is a git repository, so only a few are published. A build of the same
# sources is the same bytes, so publishing again changes nothing that git sees.
set -euo pipefail

examples=(asteroids lights)

web=${1:?usage: tools/publish-site.sh PATH-TO-RAGNAGROK-WEB}
here=$(cd "$(dirname "$0")/.." && pwd)
app="$web/apps/hago-book"
pub="$app/public/hog"

[ -d "$app" ] || { echo "no apps/hago-book in $web" >&2; exit 1; }

# The page links each example it shows, and shows each example it links.
linked=$(grep -o '(/hog/[a-z0-9-]*/index\.html)' "$here/docs/site.md" | sed 's|(/hog/||; s|/index\.html)||' | sort -u)
chosen=$(printf '%s\n' "${examples[@]}" | sort -u)
[ "$linked" = "$chosen" ] || {
  echo "docs/site.md links $(echo $linked) but the examples published are $(echo $chosen)" >&2
  exit 1
}

# Build them all first, so a failure leaves the site as it was.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for e in "${examples[@]}"; do
  "$here/hog" web "$here/examples/$e" -o "$tmp/$e" >/dev/null
done

mkdir -p "$pub"
for d in "$pub"/*/; do
  [ -d "$d" ] || continue
  e=$(basename "$d")
  printf '%s\n' "${examples[@]}" | grep -qx "$e" || { rm -rf "$d"; echo "removed $pub/$e"; }
done
for e in "${examples[@]}"; do
  rm -rf "${pub:?}/$e"
  cp -r "$tmp/$e" "$pub/$e"
  echo "copied $e ($(du -sh "$pub/$e" | cut -f1)) to $pub/$e"
done

mkdir -p "$app/content"
cp "$here/docs/site.md" "$app/content/hog.md"
cp "$here/docs/icon.svg" "$app/public/hog.svg"
echo "copied docs/site.md to $app/content/hog.md"
