#!/bin/sh
# Converts the card PNG originals (kept locally, not in git) into the WebP
# files that are committed: full size in assets/cards/, and small copies for
# the web table in assets/cards/small/ (240x360, sharp at the size the table
# shows them, about 40 times lighter). Run from the repo root:
#   sh scripts/cards-to-webp.sh
set -eu
cd assets/cards
mkdir -p small
for png in *.png; do
  webp="${png%.png}.webp"
  small="small/${png%.png}.webp"
  # Only redo cards whose PNG is newer than their WebP.
  if [ ! -f "$webp" ] || [ "$png" -nt "$webp" ]; then
    cwebp -quiet -q 90 "$png" -o "$webp"
    echo "converted $png"
  fi
  if [ ! -f "$small" ] || [ "$png" -nt "$small" ]; then
    cwebp -quiet -q 82 -resize 240 360 "$png" -o "$small"
    echo "made small $small"
  fi
done
