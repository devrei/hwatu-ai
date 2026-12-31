// Package hwatu describes the 48-card Korean hwatu (화투) deck, checks whether
// a set of recognised cards could really come from one deck, and scores a
// captured pile with Go-Stop (고스톱) rules.
//
// New to the game? Read https://github.com/devrei/hwatu-ai/blob/main/docs/HOW-TO-PLAY.md
// New to Go? Read https://github.com/devrei/hwatu-ai/blob/main/docs/GO-PRIMER.md
// Every folder in Go is a "package"; this file belongs to package hwatu.
package hwatu

// Kind is a card's type. Go has no enum keyword: a named integer type plus a
// block of constants using iota (0, 1, 2, ...) is the usual pattern.
type Kind int

const (
	Bright     Kind = iota + 1 // 광 gwang
	Animal                     // 열끗 yeolkkeut
	Ribbon                     // 띠 tti
	Junk                       // 피 pi, worth 1
	DoubleJunk                 // 쌍피 ssangpi, worth 2
)

// String lets fmt print a Kind as text. Any type with a String() method
// satisfies the fmt.Stringer interface; no "implements" keyword is needed.
func (k Kind) String() string {
	switch k {
	case Bright:
		return "bright"
	case Animal:
		return "animal"
	case Ribbon:
		return "ribbon"
	case Junk:
		return "junk"
	case DoubleJunk:
		return "double_junk"
	}
	return "unknown"
}

// ParseKind turns text from a model's answer into a Kind. It returns two
// values: the Kind, and true if the text was recognised (false otherwise).
func ParseKind(s string) (Kind, bool) {
	for k := Bright; k <= DoubleJunk; k++ {
		if k.String() == s {
			return k, true
		}
	}
	return 0, false
}

// RibbonSet groups ribbons that score together.
type RibbonSet int

const (
	NoSet   RibbonSet = iota
	RedPoem           // 홍단 hongdan: months 1, 2, 3
	Blue              // 청단 cheongdan: months 6, 9, 10
	Grass             // 초단 chodan: months 4, 5, 7
)

// Card is one physical card. Exported (capitalised) fields are visible
// outside the package; lowercase ones would be private.
type Card struct {
	ID    string
	Month int
	Kind  Kind
	Set   RibbonSet // ribbons only
	Bird  bool      // one of the three godori (고도리) birds
	Rain  bool      // the rain bright (비광), which weakens three brights
	Swing bool      // September's animal may be counted as double junk
}

// Points returns how much a junk card counts toward the junk total.
// "(c Card)" before the name makes this a method: call it as card.Points().
func (c Card) Points() int {
	switch c.Kind {
	case Junk:
		return 1
	case DoubleJunk:
		return 2
	}
	return 0
}

// deck lists every card. Months follow the Korean order, where November is
// paulownia (오동, 똥) and December is rain (비).
//
// Each month has 4 cards. Most months have one special card (bright or
// animal), one ribbon and two junk; a few months differ, which is what makes
// some months more valuable to capture than others.
// The name is lowercase, so other packages use Deck() below instead.
var deck = []Card{
	// 1 Pine (송학)
	{ID: "01-bright", Month: 1, Kind: Bright},
	{ID: "01-ribbon", Month: 1, Kind: Ribbon, Set: RedPoem},
	{ID: "01-junk-1", Month: 1, Kind: Junk},
	{ID: "01-junk-2", Month: 1, Kind: Junk},
	// 2 Plum blossom (매조)
	{ID: "02-animal", Month: 2, Kind: Animal, Bird: true},
	{ID: "02-ribbon", Month: 2, Kind: Ribbon, Set: RedPoem},
	{ID: "02-junk-1", Month: 2, Kind: Junk},
	{ID: "02-junk-2", Month: 2, Kind: Junk},
	// 3 Cherry blossom (벚꽃)
	{ID: "03-bright", Month: 3, Kind: Bright},
	{ID: "03-ribbon", Month: 3, Kind: Ribbon, Set: RedPoem},
	{ID: "03-junk-1", Month: 3, Kind: Junk},
	{ID: "03-junk-2", Month: 3, Kind: Junk},
	// 4 Black bush clover (흑싸리)
	{ID: "04-animal", Month: 4, Kind: Animal, Bird: true},
	{ID: "04-ribbon", Month: 4, Kind: Ribbon, Set: Grass},
	{ID: "04-junk-1", Month: 4, Kind: Junk},
	{ID: "04-junk-2", Month: 4, Kind: Junk},
	// 5 Orchid (난초)
	{ID: "05-animal", Month: 5, Kind: Animal},
	{ID: "05-ribbon", Month: 5, Kind: Ribbon, Set: Grass},
	{ID: "05-junk-1", Month: 5, Kind: Junk},
	{ID: "05-junk-2", Month: 5, Kind: Junk},
	// 6 Peony (모란)
	{ID: "06-animal", Month: 6, Kind: Animal},
	{ID: "06-ribbon", Month: 6, Kind: Ribbon, Set: Blue},
	{ID: "06-junk-1", Month: 6, Kind: Junk},
	{ID: "06-junk-2", Month: 6, Kind: Junk},
	// 7 Red bush clover (홍싸리)
	{ID: "07-animal", Month: 7, Kind: Animal},
	{ID: "07-ribbon", Month: 7, Kind: Ribbon, Set: Grass},
	{ID: "07-junk-1", Month: 7, Kind: Junk},
	{ID: "07-junk-2", Month: 7, Kind: Junk},
	// 8 Pampas grass and moon (공산)
	{ID: "08-bright", Month: 8, Kind: Bright},
	{ID: "08-animal", Month: 8, Kind: Animal, Bird: true},
	{ID: "08-junk-1", Month: 8, Kind: Junk},
	{ID: "08-junk-2", Month: 8, Kind: Junk},
	// 9 Chrysanthemum (국진)
	{ID: "09-animal", Month: 9, Kind: Animal, Swing: true},
	{ID: "09-ribbon", Month: 9, Kind: Ribbon, Set: Blue},
	{ID: "09-junk-1", Month: 9, Kind: Junk},
	{ID: "09-junk-2", Month: 9, Kind: Junk},
	// 10 Maple (단풍)
	{ID: "10-animal", Month: 10, Kind: Animal},
	{ID: "10-ribbon", Month: 10, Kind: Ribbon, Set: Blue},
	{ID: "10-junk-1", Month: 10, Kind: Junk},
	{ID: "10-junk-2", Month: 10, Kind: Junk},
	// 11 Paulownia (오동)
	{ID: "11-bright", Month: 11, Kind: Bright},
	{ID: "11-double-junk", Month: 11, Kind: DoubleJunk},
	{ID: "11-junk-1", Month: 11, Kind: Junk},
	{ID: "11-junk-2", Month: 11, Kind: Junk},
	// 12 Rain (비)
	{ID: "12-bright", Month: 12, Kind: Bright, Rain: true},
	{ID: "12-animal", Month: 12, Kind: Animal},
	{ID: "12-ribbon", Month: 12, Kind: Ribbon},
	{ID: "12-double-junk", Month: 12, Kind: DoubleJunk},
}

// Deck returns a copy of all 48 cards, so callers cannot change the original.
func Deck() []Card {
	return append([]Card(nil), deck...)
}

// CardByID finds a card by its ID. The second result reports whether it exists,
// Go's usual "comma ok" pattern instead of returning nil or throwing.
func CardByID(id string) (Card, bool) {
	for _, c := range deck {
		if c.ID == id {
			return c, true
		}
	}
	return Card{}, false
}
