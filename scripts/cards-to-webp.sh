#!/bin/sh
# Converts the card PNG originals (kept locally, not in git) into the WebP
# files that are committed and used by the app. Run from the repo root:
#   sh scripts/cards-to-webp.sh
set -eu
cd assets/cards
for png in *.png; do
  webp="${png%.png}.webp"
  # Only redo cards whose PNG is newer than their WebP.
  if [ ! -f "$webp" ] || [ "$png" -nt "$webp" ]; then
    cwebp -quiet -q 90 "$png" -o "$webp"
    echo "converted $png"
  fi
done
