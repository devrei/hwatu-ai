# Card art prompts

Save each image in this folder as `<card ID>.png`, for example `01-bright.png`.
The IDs match `hwatu/deck.go`. All 48 files are needed.

The PNGs are the local originals and are not committed. Run
`sh scripts/cards-to-webp.sh` from the repo root to make the WebP versions,
which are committed and used by the app. It only redoes cards whose PNG changed.

## Style prompt (paste first, every time)

> Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
> Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
> Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
> No numbers, no letters, no labels, no watermark, no border text, unless named below.
> The motif must be easy to recognise and must not copy any specific commercial deck.
> Card: [CARD DESCRIPTION]

Tips:
- Make `01-bright` first. Once you like it, attach it to every later request with "Match the style of the attached card exactly".
- Portrait 1024×1536 PNG.
- The two plain junk cards of a month can be nearly the same; small differences in the branches are fine.
- Reject an image if it has the wrong number of birds or animals, extra text, or a missing bright mark.

## Card descriptions

"Bright mark" means a small red circle in one corner with the character 光 in white.

| File | Card description |
|---|---|
| 01-bright | Pine branches, a white red-crowned crane standing, large red sun, bright mark |
| 01-ribbon | Pine branches with a red ribbon carrying short black calligraphy strokes |
| 01-junk-1, 01-junk-2 | Pine branches and a hill on a red sky, nothing else |
| 02-animal | Pink-red plum blossom branch with one small green bush warbler bird |
| 02-ribbon | Plum blossom branch with a red ribbon carrying short black calligraphy strokes |
| 02-junk-1, 02-junk-2 | Plum blossom branch only |
| 03-bright | Cherry blossoms above a patterned festival curtain, bright mark |
| 03-ribbon | Cherry blossoms with a red ribbon carrying short black calligraphy strokes |
| 03-junk-1, 03-junk-2 | Cherry blossoms only |
| 04-animal | Black hanging bush clover leaves with one cuckoo bird flying past a thin crescent moon |
| 04-ribbon | Black hanging bush clover leaves with a plain red ribbon, no writing |
| 04-junk-1, 04-junk-2 | Black hanging bush clover leaves only |
| 05-animal | Orchid leaves and purple flowers with a small wooden plank bridge |
| 05-ribbon | Orchid leaves and purple flowers with a plain red ribbon, no writing |
| 05-junk-1, 05-junk-2 | Orchid leaves and purple flowers only |
| 06-animal | Red peony flowers with two butterflies |
| 06-ribbon | Red peony flowers with a blue ribbon |
| 06-junk-1, 06-junk-2 | Red peony flowers only |
| 07-animal | Red bush clover with one wild boar |
| 07-ribbon | Red bush clover with a plain red ribbon, no writing |
| 07-junk-1, 07-junk-2 | Red bush clover only |
| 08-bright | Black hill with pampas grass and a large full moon on a red sky, bright mark |
| 08-animal | Black hill with pampas grass and three wild geese flying in a line |
| 08-junk-1, 08-junk-2 | Black hill with pampas grass on a red sky only |
| 09-animal | Yellow chrysanthemums with a red sake cup marked with the character 壽 |
| 09-ribbon | Yellow chrysanthemums with a blue ribbon |
| 09-junk-1, 09-junk-2 | Yellow chrysanthemums only |
| 10-animal | Red maple leaves with one deer looking back |
| 10-ribbon | Red maple leaves with a blue ribbon |
| 10-junk-1, 10-junk-2 | Red maple leaves only |
| 11-bright | Large paulownia leaves and flowers with a colourful phoenix, bright mark |
| 11-double-junk | Large paulownia leaves with a broad yellow band across the bottom |
| 11-junk-1, 11-junk-2 | Large paulownia leaves only |
| 12-bright | Willow in the rain, a man in a long robe holding an umbrella, a small frog, bright mark |
| 12-animal | Willow in the rain with one swallow flying |
| 12-ribbon | Willow in the rain with a plain red ribbon, no writing |
| 12-double-junk | Dark storm scene with a red drum-like shape and a zigzag lightning bolt |

## Before publishing

Check the image generator's terms for using and publishing its images.
Keep the prompts and the generator's name in the README so others know how the art was made.
