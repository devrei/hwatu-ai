# Hwatu card image generation log

## Run information

- Date: 2026-12-09
- Tool: OpenAI built-in `image_gen` image-generation/editing tool
- Model: provider-managed built-in image model; the tool did not expose a model identifier
- Output: 48 portrait PNG files, each 1024×1536
- Style workflow: `01-bright.png` was generated first, checked, saved, and supplied as the image reference for every other initial generation.
- QA workflow: four month-group contact sheets were inspected for described motifs, exact bird/animal counts, ribbon colour and markings, required `光` marks, allowed `壽`, and unwanted text or objects.
- Terms check: OpenAI Terms of Use checked on 2026-12-09: as between the user and OpenAI and to the extent permitted by law, the user owns Output; the user remains responsible for Content and rights compliance. Source: https://openai.com/policies/terms-of-use/

## Batch progress

| Batch | Result | Cards |
|---|---|---|
| Reference | Complete (1/48) | `01-bright` |
| Initial 1 | Complete (9/48) | `01-ribbon`, `01-junk-1`, `01-junk-2`, all `02`, `03-bright` |
| Initial 2 | Complete (19/48) | remaining `03`, all `04`, `05-animal`, `05-ribbon`, `05-junk-1` |
| Initial 3 | Complete (29/48) | `05-junk-2`, all `06`, all `07`, `08-bright` |
| Initial 4 | Complete (39/48) | remaining `08`, all `09`, `10-animal`, `10-ribbon`, `10-junk-1` |
| Initial 5 | Complete (48/48) | `10-junk-2`, all `11`, all `12` |
| QA redraw 1 | Complete (16/32 redraws) | First 16 cards with an unrequested inherited red sun/disc |
| QA redraw 2 | Complete (31/32 redraws) | Next 15 cards with an unrequested inherited red sun/disc |
| QA redraw 3 | Complete (32/32 redraws) | `08-animal` final targeted correction |
| Final QA | Pass (48/48) | All cards |

## Exact initial prompts

Each block below is the exact prompt sent for that card. For every card after `01-bright`, `01-bright.png` was attached as the style-reference image.

### 01-bright

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Pine branches, a white red-crowned crane standing, large red sun, bright mark

Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. The bright mark must be a small red circle in one corner containing exactly the white character 光. Include exactly one bird: the single standing white red-crowned crane. No other birds, animals, people, ribbons, writing, symbols, or text. Crisp clean edges, polished production asset.
```

### 01-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Pine branches with a red ribbon carrying short black calligraphy strokes

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one red ribbon with only short abstract black calligraphy strokes; no readable words. No birds, animals, people, bright mark, or other text. Crisp clean edges, polished production asset.
```

### 01-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Pine branches and a hill on a red sky, nothing else

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only pine branches, a hill, and red sky. No birds, animals, people, ribbon, sun, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 01-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Pine branches and a hill on a red sky, nothing else

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only pine branches, a hill, and red sky, with a small branch-layout variation from the matching junk card. No birds, animals, people, ribbon, sun, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 02-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Pink-red plum blossom branch with one small green bush warbler bird

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one bird: one small green bush warbler. No other animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 02-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Plum blossom branch with a red ribbon carrying short black calligraphy strokes

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one red ribbon with only short abstract black calligraphy strokes; no readable words. No birds, animals, people, bright mark, or other text. Crisp clean edges, polished production asset.
```

### 02-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Plum blossom branch only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only a pink-red plum blossom branch. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 02-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Plum blossom branch only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only a pink-red plum blossom branch, with a small branch-layout variation from the matching junk card. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 03-bright

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Cherry blossoms above a patterned festival curtain, bright mark

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include a patterned festival curtain below the cherry blossoms. The bright mark must be a small red circle in one corner containing exactly the white character 光. No birds, animals, people, ribbons, or other text or symbols. Crisp clean edges, polished production asset.
```

### 03-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Cherry blossoms with a red ribbon carrying short black calligraphy strokes

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one red ribbon with only short abstract black calligraphy strokes; no readable words. No birds, animals, people, bright mark, or other text. Crisp clean edges, polished production asset.
```

### 03-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Cherry blossoms only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only cherry blossoms and their branches. No birds, animals, people, curtain, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 03-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Cherry blossoms only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only cherry blossoms and their branches, with a small branch-layout variation from the matching junk card. No birds, animals, people, curtain, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 04-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hanging bush clover leaves with one cuckoo bird flying past a thin crescent moon

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one bird: one cuckoo flying past exactly one thin crescent moon. No other animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 04-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hanging bush clover leaves with a plain red ribbon, no writing

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one plain red ribbon. The ribbon must contain no writing or marks. No birds, animals, people, moon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 04-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hanging bush clover leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only black hanging bush clover leaves. No birds, animals, people, moon, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 04-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hanging bush clover leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only black hanging bush clover leaves, with a small leaf-layout variation from the matching junk card. No birds, animals, people, moon, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 05-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Orchid leaves and purple flowers with a small wooden plank bridge

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one small wooden plank bridge among orchid leaves and purple flowers. No birds, animals, people, ribbons, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 05-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Orchid leaves and purple flowers with a plain red ribbon, no writing

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one plain red ribbon. The ribbon must contain no writing or marks. No birds, animals, people, bridge, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 05-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Orchid leaves and purple flowers only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only orchid leaves and purple flowers. No birds, animals, people, bridge, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 05-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Orchid leaves and purple flowers only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only orchid leaves and purple flowers, with a small leaf-layout variation from the matching junk card. No birds, animals, people, bridge, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 06-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red peony flowers with two butterflies

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly two butterflies. No other birds, animals, people, ribbons, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 06-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red peony flowers with a blue ribbon

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one blue ribbon, plain and without writing. No birds, animals, people, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 06-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red peony flowers only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red peony flowers and foliage. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 06-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red peony flowers only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red peony flowers and foliage, with a small flower-layout variation from the matching junk card. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 07-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red bush clover with one wild boar

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one animal: one wild boar. No other animals, birds, people, ribbons, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 07-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red bush clover with a plain red ribbon, no writing

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one plain red ribbon. The ribbon must contain no writing or marks. No birds, animals, people, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 07-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red bush clover only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red bush clover. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 07-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red bush clover only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red bush clover, with a small branch-layout variation from the matching junk card. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 08-bright

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hill with pampas grass and a large full moon on a red sky, bright mark

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one large full moon, black hill, pampas grass, and red sky. The bright mark must be a small red circle in one corner containing exactly the white character 光. No birds, animals, people, ribbons, or other text or symbols. Crisp clean edges, polished production asset.
```

### 08-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hill with pampas grass and three wild geese flying in a line

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly three birds: three wild geese flying in one line. No other birds or animals, people, ribbons, moon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 08-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hill with pampas grass on a red sky only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only black hill, pampas grass, and red sky. No birds, animals, people, ribbons, moon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 08-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Black hill with pampas grass on a red sky only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only black hill, pampas grass, and red sky, with a small grass-layout variation from the matching junk card. No birds, animals, people, ribbons, moon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 09-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Yellow chrysanthemums with a red sake cup marked with the character 壽

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one red sake cup marked with exactly the character 壽. No birds, animals, people, ribbons, bright mark, or other text or symbols. Crisp clean edges, polished production asset.
```

### 09-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Yellow chrysanthemums with a blue ribbon

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one blue ribbon, plain and without writing. No birds, animals, people, sake cup, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 09-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Yellow chrysanthemums only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only yellow chrysanthemums and foliage. No birds, animals, people, sake cup, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 09-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Yellow chrysanthemums only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only yellow chrysanthemums and foliage, with a small flower-layout variation from the matching junk card. No birds, animals, people, sake cup, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 10-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red maple leaves with one deer looking back

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one animal: one deer looking back. No other animals, birds, people, ribbons, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 10-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red maple leaves with a blue ribbon

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one blue ribbon, plain and without writing. No birds, animals, people, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 10-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red maple leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red maple leaves and branches. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 10-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Red maple leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only red maple leaves and branches, with a small leaf-layout variation from the matching junk card. No birds, animals, people, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 11-bright

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Large paulownia leaves and flowers with a colourful phoenix, bright mark

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one bird: one colourful phoenix. The bright mark must be a small red circle in one corner containing exactly the white character 光. No other birds or animals, people, ribbons, or other text or symbols. Crisp clean edges, polished production asset.
```

### 11-double-junk

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Large paulownia leaves with a broad yellow band across the bottom

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one broad plain yellow band spanning the bottom. No flowers, birds, animals, people, ribbons, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 11-junk-1

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Large paulownia leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only large paulownia leaves. No flowers, birds, animals, people, ribbon, yellow band, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 11-junk-2

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Large paulownia leaves only

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Show only large paulownia leaves, with a small leaf-layout variation from the matching junk card. No flowers, birds, animals, people, ribbon, yellow band, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 12-bright

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Willow in the rain, a man in a long robe holding an umbrella, a small frog, bright mark

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one person: a man in a long robe holding exactly one umbrella, and exactly one animal: a small frog. The bright mark must be a small red circle in one corner containing exactly the white character 光. No birds, ribbons, or other text or symbols. Crisp clean edges, polished production asset.
```

### 12-animal

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Willow in the rain with one swallow flying

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one bird: one flying swallow. No other birds or animals, people, umbrella, frog, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 12-ribbon

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Willow in the rain with a plain red ribbon, no writing

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include one plain red ribbon. The ribbon must contain no writing or marks. No birds, animals, people, umbrella, frog, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

### 12-double-junk

```text
Original illustration of a single Korean hwatu playing card, front view, filling the whole image.
Portrait card with rounded corners, aspect ratio 2:3, plain white background around the card, no shadow, no hand, no table.
Card face: bold flat traditional style, thick black outlines, saturated red, green, black and gold, simple shapes, deep red or black sky where the motif calls for it.
No numbers, no letters, no labels, no watermark, no border text, unless named below.
The motif must be easy to recognise and must not copy any specific commercial deck.
Card: Dark storm scene with a red drum-like shape and a zigzag lightning bolt

Match the style of the attached card exactly. Use case: stylized-concept. Asset type: Korean hwatu game card art. Produce one complete centered card only, portrait 2:3. Include exactly one red drum-like shape and one zigzag lightning bolt in a dark storm scene. No birds, animals, people, umbrella, frog, ribbon, bright mark, symbols, or text. Crisp clean edges, polished production asset.
```

## Redos

Thirty-two cards were redone after contact-sheet inspection because they had inherited a large circular red sun/disc from the style reference even though their descriptions did not include a sun. Each redo used the current card itself as the edit target. The other required elements already passed; the targeted edit removed only the unintended disc.

The following cards used this exact edit prompt, with the card-specific requirement shown in each subsection:

### 01-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Pine branches with a red ribbon carrying short black calligraphy strokes.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 02-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Pink-red plum blossom branch with one small green bush warbler bird.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 02-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Plum blossom branch with a red ribbon carrying short black calligraphy strokes.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 02-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Plum blossom branch only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 02-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Plum blossom branch only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 03-bright — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Cherry blossoms above a patterned festival curtain, bright mark.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 03-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Cherry blossoms with a red ribbon carrying short black calligraphy strokes.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 03-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Cherry blossoms only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 03-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Cherry blossoms only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 05-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Orchid leaves and purple flowers with a small wooden plank bridge.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 05-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Orchid leaves and purple flowers with a plain red ribbon, no writing.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 05-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Orchid leaves and purple flowers only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 05-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Orchid leaves and purple flowers only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 06-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red peony flowers with two butterflies.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 06-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red peony flowers with a blue ribbon.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 06-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red peony flowers only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 06-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red peony flowers only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 07-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red bush clover with one wild boar.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 07-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red bush clover with a plain red ribbon, no writing.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 07-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red bush clover only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 07-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red bush clover only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 09-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Yellow chrysanthemums with a red sake cup marked with the character 壽.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 09-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Yellow chrysanthemums with a blue ribbon.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 09-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Yellow chrysanthemums only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 09-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Yellow chrysanthemums only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 10-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red maple leaves with one deer looking back.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 10-ribbon — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red maple leaves with a blue ribbon.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 10-junk-1 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red maple leaves only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 10-junk-2 — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Red maple leaves only.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 11-bright — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Large paulownia leaves and flowers with a colourful phoenix, bright mark.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 12-animal — redone

Reason: unrequested large circular red sun/disc.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Willow in the rain with one swallow flying.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: the exact motif, object counts, ribbon colour and markings, bright mark if present, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

### 08-animal — redone

Reason: unrequested large circular red sun/disc remained after the first deck QA pass; a targeted final edit removed it while preserving exactly three geese.

```text
Use case: precise-object-edit.
Asset type: Korean hwatu game card art.
Input image: edit target.
Card requirement: Black hill with pampas grass and three wild geese flying in a line.
Primary request: Remove only the large circular red sun or red disc from the background, because this card description does not include a sun. Replace that disc area seamlessly with the same solid black background already surrounding it.
Constraints: Preserve every other pixel-level design choice as closely as possible: exactly three wild geese flying in one line, the black hill, pampas grass, thick black outlines, saturated palette, rounded red card edge, composition, and portrait 2:3 framing. Do not add, remove, duplicate, recolour, or move any other object. No new text, numbers, labels, watermark, symbols, birds, animals, people, ribbons, or marks.
```

## Final QA result

- 48/48 PNG files present.
- 48/48 are 1024×1536 portrait images.
- Required animal and bird counts pass, including two butterflies on `06-animal` and three geese on `08-animal`.
- Ribbon colours and writing rules pass.
- All five bright cards (`01`, `03`, `08`, `11`, `12`) contain the red-circle `光` mark.
- `09-animal` contains `壽` on the red sake cup.
- No unrequested readable text, numbers, labels, or watermarks were observed.

