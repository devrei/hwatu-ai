// Package commentary turns a finished game into short commentary lines in
// English and Korean. The code picks the moments ("beats") and their facts;
// a language model only writes about them, and a checker rejects any line
// whose numbers or game terms are not in the facts.
package commentary

import (
	"fmt"
	"strings"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// Beat is one moment worth a line of commentary.
type Beat struct {
	ID       string   `json:"id"`       // "b1", "b2", ... in game order
	EventSeq int      `json:"eventSeq"` // first event of the moment, for syncing with the replay
	Turn     int      `json:"turn"`
	Facts    []string `json:"facts"`             // plain-English facts, the only things a line may claim
	Reasons  []string `json:"reasons,omitempty"` // what the player said about its own choice
	Numbers  []int    `json:"numbers"`           // every number a line about this beat may use
	Terms    []string `json:"terms"`             // game terms that have happened by this beat
	Kinds    []string `json:"kinds"`             // the notable events in this beat, e.g. "go", "sseul"; "result" for the last
	Scores   [2]int   `json:"scores"`            // both pile scores after this beat
}

var monthNames = [...]string{"", "January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December"}

// kindKorean is what Korean players call each kind of card.
var kindKorean = map[hwatu.Kind]string{
	hwatu.Bright: "광", hwatu.Animal: "열끗", hwatu.Ribbon: "띠", hwatu.Junk: "피", hwatu.DoubleJunk: "쌍피",
}

// cardName gives a card in words with its Korean name, e.g.
// "the March bright (3월 광)"; unknown IDs stay as they are.
func cardName(id string) string {
	for _, c := range hwatu.Deck() {
		if c.ID == id {
			return fmt.Sprintf("the %s %s (%d월 %s)", monthNames[c.Month],
				strings.ReplaceAll(c.Kind.String(), "_", " "), c.Month, kindKorean[c.Kind])
		}
	}
	return id
}

func cardMonth(id string) int {
	for _, c := range hwatu.Deck() {
		if c.ID == id {
			return c.Month
		}
	}
	return 0
}

// ShortName turns "gogo (v2, gpt-oss:20b)" into "gogo".
func ShortName(seat string) string {
	if i := strings.Index(seat, " ("); i > 0 {
		return seat[:i]
	}
	return seat
}

// scoresAfter replays the game and returns both players' pile scores after
// each event, so every beat can state the score exactly.
func scoresAfter(rules game.Rules, rec arena.Record) ([][2]int, error) {
	if err := arena.Verify(rules, rec); err != nil {
		return nil, err
	}
	g := game.New(rec.Seed, rules)
	out := make([][2]int, len(rec.Events))
	for _, d := range rec.Decisions {
		m := d.Chosen
		if !d.Legal {
			m = d.Options[0]
		}
		from := g.EventCount()
		if err := g.Apply(m); err != nil {
			if err := g.Apply(d.Options[0]); err != nil {
				return nil, err
			}
		}
		s := [2]int{g.Score(0), g.Score(1)}
		for i := from; i < g.EventCount(); i++ {
			out[i] = s
		}
	}
	return out, nil
}

// notable reports whether an event is worth commentary on its own.
func notable(e game.Event) bool {
	switch e.Kind {
	case game.EvPlay, game.EvFlip:
		return false
	case game.EvCapture:
		for _, c := range e.Cards {
			if strings.Contains(c, "bright") {
				return true
			}
		}
		return false
	}
	return true
}

// Beats picks the moments of a verified game: every turn with a bright
// captured or a special event (ppeok, sweep, steal, go, stop...), and the result.
func Beats(rules game.Rules, rec arena.Record) ([]Beat, error) {
	scores, err := scoresAfter(rules, rec)
	if err != nil {
		return nil, err
	}
	names := [2]string{ShortName(rec.Seats[0]), ShortName(rec.Seats[1])}

	// Each player's own reason, keyed by the event its decision led to.
	reasonAt := map[int]string{}
	for _, d := range rec.Decisions {
		if d.Why != nil && d.Why.Reason != "" && len(d.Options) > 1 {
			reasonAt[d.EventSeq] = fmt.Sprintf("%s said: %q", names[d.Seat], d.Why.Reason)
		}
	}

	var beats []Beat
	seen := map[string]bool{} // terms that have happened so far
	gos := [2]int{}
	for i := 0; i < len(rec.Events); {
		// One beat per turn: gather the turn's events.
		turn := rec.Events[i].Turn
		j := i
		for j < len(rec.Events) && rec.Events[j].Turn == turn {
			j++
		}
		var facts, reasons, terms, kinds []string
		nums := map[int]bool{}
		for k := i; k < j; k++ {
			e := rec.Events[k]
			if r, ok := reasonAt[k]; ok {
				reasons = append(reasons, r)
			}
			if !notable(e) {
				continue
			}
			kinds = append(kinds, string(e.Kind))
			who := names[e.Player]
			for _, c := range e.Cards {
				if m := cardMonth(c); m > 0 {
					nums[m] = true
				}
			}
			switch e.Kind {
			case game.EvCapture:
				facts = append(facts, fmt.Sprintf("%s captured %s.", who, joinCards(e.Cards)))
			case game.EvPpeok:
				facts = append(facts, fmt.Sprintf("Ppeok (뻑) for %s: three cards of the same month are stuck on the table.", who))
				terms = append(terms, "ppeok")
			case game.EvPpeokTaken:
				facts = append(facts, fmt.Sprintf("%s took a ppeok (뻑) stack from the table.", who))
				terms = append(terms, "ppeok")
			case game.EvJjok:
				facts = append(facts, fmt.Sprintf("Jjok (쪽) for %s: the flipped card matched the card just played.", who))
				terms = append(terms, "jjok")
			case game.EvTtadak:
				facts = append(facts, fmt.Sprintf("Ttadak (따닥) for %s: both cards matched a pair on the table.", who))
				terms = append(terms, "ttadak")
			case game.EvSseul:
				facts = append(facts, fmt.Sprintf("%s swept the table clean (sseul, 싹쓸이).", who))
				terms = append(terms, "sweep")
			case game.EvSteal:
				facts = append(facts, fmt.Sprintf("%s took a junk card from %s's pile as a bonus.", who, names[1-e.Player]))
				terms = append(terms, "steal")
			case game.EvGo:
				gos[e.Player]++
				nums[gos[e.Player]] = true
				nums[e.Score] = true
				facts = append(facts, fmt.Sprintf("%s called go (고) at %d points: go number %d. Calling go raises the stakes, and the caller pays double if they then lose.", who, e.Score, gos[e.Player]))
				terms = append(terms, "go")
			case game.EvStop:
				nums[e.Score] = true
				facts = append(facts, fmt.Sprintf("%s called stop (스톱) at %d points and ended the game.", who, e.Score))
				terms = append(terms, "stop")
			case game.EvNagari:
				facts = append(facts, "The cards ran out with no winner: nagari (나가리).")
				terms = append(terms, "nagari")
			}
		}
		if len(facts) > 0 {
			s := scores[j-1]
			nums[s[0]], nums[s[1]] = true, true
			facts = append(facts, fmt.Sprintf("Score after this turn: %s %d, %s %d. %s", names[0], s[0], names[1], s[1], leader(names, s)))
			for _, t := range terms {
				seen[t] = true
			}
			nums[turn] = true
			beats = append(beats, Beat{
				ID: fmt.Sprintf("b%d", len(beats)+1), EventSeq: i, Turn: turn,
				Facts: facts, Reasons: reasons, Numbers: sortedKeys(nums), Terms: sortedTerms(seen),
				Kinds: kinds, Scores: s,
			})
		}
		i = j
	}
	final := resultBeat(rec, names, len(beats)+1, seen)
	if len(scores) > 0 {
		final.Scores = scores[len(scores)-1]
	}
	beats = append(beats, final)
	return beats, nil
}

func resultBeat(rec arena.Record, names [2]string, n int, seen map[string]bool) Beat {
	r := rec.Result
	b := Beat{ID: fmt.Sprintf("b%d", n), EventSeq: len(rec.Events), Turn: -1, Kinds: []string{"result"}}
	nums := map[int]bool{}
	if r.Winner < 0 {
		b.Facts = []string{"The game ended in nagari (나가리): nobody won, and nobody pays."}
		seen["nagari"] = true
	} else {
		w, l := names[r.Winner], names[1-r.Winner]
		nums[r.Points], nums[r.Base] = true, true
		b.Facts = append(b.Facts, fmt.Sprintf("%s won. %s pays %d points (%d points in the pile before bonuses and doubling).", w, l, r.Points, r.Base))
		if r.GoBak {
			b.Facts = append(b.Facts, fmt.Sprintf("Go-bak (고박): %s had called go and then lost, so %s pays double.", l, l))
			seen["go-bak"] = true
		}
		if r.PiBak {
			b.Facts = append(b.Facts, fmt.Sprintf("Pi-bak (피박): %s had too few junk cards, so the payment doubles.", l))
			seen["pi-bak"] = true
		}
		if r.GwangBak {
			b.Facts = append(b.Facts, fmt.Sprintf("Gwang-bak (광박): %s had no brights, so the payment doubles.", l))
			seen["gwang-bak"] = true
		}
		if r.Gos > 0 {
			nums[r.Gos] = true
			b.Facts = append(b.Facts, fmt.Sprintf("The winner called go %d times.", r.Gos))
		}
		nums[2] = true // "double", "two times" and "x2" are always allowed in a result line
	}
	b.Numbers, b.Terms = sortedKeys(nums), sortedTerms(seen)
	return b
}

// leader says who is ahead, so the commentator never has to work it out.
func leader(names [2]string, s [2]int) string {
	switch {
	case s[0] == s[1]:
		return "The score is level."
	case s[0] > s[1]:
		return names[0] + " is ahead."
	default:
		return names[1] + " is ahead."
	}
}

func joinCards(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(id)
	}
	if len(names) <= 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
