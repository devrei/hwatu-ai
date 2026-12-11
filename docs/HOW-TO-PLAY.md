# How to play Go-Stop (Matgo), the way this arena plays it

Go-Stop (고스톱) is the most popular Korean card game. Matgo (맞고) is its
two-player version, and it is what the arena plays. House rules vary a lot from
family to family; this page describes the rules the code uses.

## The cards

A hwatu (화투) deck has **48 cards: 12 months × 4 cards**. Each month has a
plant (January pine, February plum, … December rain). Every card is also one of
four types:

| Type | Korean | Count | Looks like |
|---|---|---|---|
| Bright | 광 gwang | 5 | Has a red circle with 光 |
| Animal | 열끗 yeolkkeut | 9 | An animal or object (birds, deer, boar…) |
| Ribbon | 띠 tti | 10 | A red or blue ribbon |
| Junk | 피 pi | 24 | Only the plant (2 of them, "double junk" 쌍피, count as 2) |

Special groups that score extra:
- **Godori (고도리), "five birds":** the bird cards of February, April and August.
- **Ribbon sets:** red poem ribbons (홍단: Jan, Feb, Mar), blue ribbons
  (청단: Jun, Sep, Oct), grass ribbons (초단: Apr, May, Jul). December's ribbon
  belongs to no set.
- **Rain bright (비광):** December's bright is weaker; see scoring.
- **September's animal** (the sake cup) may count either as an animal or as
  double junk. The winner's pile is scored both ways and the higher payment
  is kept. When the loser's junk is counted for 피박 (below), it
  counts as double junk.

The full list is in `hwatu/deck.go`.

## Setup

Each player gets **10 cards**, **8 cards** go face up on the table, and the
other **20** form a face-down draw pile. If all four cards of one month land
face up on the table, the cards are dealt again.

## A turn

The whole game is about **matching months**.

1. **Play a card** from your hand.
   - If a table card has the **same month**, your card sits on it (you will capture the pair).
   - If **two** table cards match, you choose which one.
   - If **three** match, you capture all four cards of that month.
   - If nothing matches, your card stays on the table.
2. **Flip** the top card of the draw pile. It matches in exactly the same way.
3. Everything you matched goes to **your captured pile**. Points come only
   from your captured pile.

Example: the table has a January junk. You play the January bright: it sits on
the junk. You flip a May ribbon: nothing matches, so it stays on the table. You
capture the January bright and junk.

## Special moments (and what the arena calls them)

| Event | Korean | What happens | Reward |
|---|---|---|---|
| `jjok` | 쪽 | You play a card that matches nothing, then flip the **same month** | Capture both, steal 1 junk |
| `ppeok` | 뻑 | Your card matched one table card, then you flip the **same month** again | All three stay on the table, stuck together |
| `ppeok_taken` | 뻑 먹기 | Someone later captures that stuck pile with the fourth card | Capture all 4, steal 1 junk |
| `ttadak` | 따닥 | Two same-month cards on the table; you play and flip the other two | Capture all 4, steal 1 junk |
| `sseul` | 쓸 | Your turn leaves the table empty (not on the last turn, when the draw pile is used up) | Steal 1 junk |

"Steal 1 junk" means taking one junk card from the opponent's captured pile
(a single junk if they have one, otherwise a double).

## Scoring your captured pile

| You have | Points |
|---|---|
| 3 brights | 3 (only 2 if one is the rain bright) |
| 4 brights | 4 |
| 5 brights | 15 |
| 5 animals | 1, plus 1 per extra animal |
| Godori (all 3 birds) | +5 |
| 5 ribbons | 1, plus 1 per extra ribbon |
| A complete ribbon set | +3 each |
| 10 junk (double junk counts 2) | 1, plus 1 per extra |

## Go or stop

When your pile reaches **7 points**, you choose:
- **Stop (스톱):** the game ends and you win.
- **Go (고):** keep playing to win more. You can call again only after your
  score rises. But if you call go and the opponent wins, you pay double (고박).

Go bonus for the winner: 1 go = +1 point, 2 go = +2. From the third go, 2 is
added and the total doubles once for each go after the second:
3 go = (score + 2) × 2, 4 go = (score + 2) × 4.

## Doubling penalties for the loser

| Name | Korean | When | Effect |
|---|---|---|---|
| `piBak` | 피박 | The winner scored junk points and the loser has 7 or fewer junk | ×2 |
| `gwangBak` | 광박 | The winner scored bright points and the loser has no brights | ×2 |
| `goBak` | 고박 | The loser had called go | ×2 |

## No winner

If all cards are played and nobody stopped, the game is void: **나가리
(nagari)**.

## Not included yet

Shaking (흔들기), bombs (폭탄), four of a month in hand (총통), bonus cards,
멍박 (mung-bak, the animal penalty), extra rules for your own 뻑, doubling the
next game after a 나가리, and the many regional variations.
