// Package shell is Hwatu as typed commands: play a game against the greedy
// bot, ask the same questions the AI players may ask, and look up cards.
// It turns one line of input into text, and nothing else, so the terminal
// program (cmd/hwatu) and the browser (cmd/wasm) run exactly the same
// commands and print exactly the same answers.
package shell

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/bridge"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
	"github.com/devrei/hwatu-ai/engine/table"
	"github.com/devrei/hwatu-ai/engine/view"
)

// Shell is one session: at most one game at a time, and the look-ups.
type Shell struct {
	t   *table.Table
	bot arena.Player
}

// New starts a session with no game dealt yet.
func New() *Shell { return &Shell{bot: arena.Greedy{}} }

// Move is a legal move as a button would show it: its id, a short label,
// and the move itself, so a page can tell which card each one plays.
type Move struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Move  game.Move `json:"move"`
}

// Reply is what one command printed, and what the player may do next.
type Reply struct {
	Text  string `json:"text"`
	Moves []Move `json:"moves"` // empty when no game is waiting on a move
	// View is what the player sees in the current game, for drawing the
	// cards; nil before the first deal.
	View  *bridge.Seen `json:"view,omitempty"`
	Over  bool         `json:"over,omitempty"`
	Error bool         `json:"error,omitempty"`
	Quit  bool         `json:"quit,omitempty"` // the player asked to leave
}

type command struct {
	use, what string
	run       func(s *Shell, args []string) (string, error)
}

// commands, in the order help lists them. Moves (m1, m2, ...) are not here:
// Run spots them first.
var commands = map[string]command{}
var order []string

func add(name, use, what string, run func(*Shell, []string) (string, error)) {
	commands[name] = command{use, what, run}
	order = append(order, name)
}

func init() {
	add("new", "new [seed] [second]", "deal a new game against greedy (second: the bot moves first)", (*Shell).deal)
	add("turn", "turn", "your hand, the table, both piles and your moves", (*Shell).turn)
	add("m1", "m1, m2, ...", "make that move; the bot answers at once", nil)
	add("unseen", "unseen <month>", "which cards of a month you have not seen yet", (*Shell).unseen)
	add("scoreif", "scoreif <move>", "what a move captures and your score after it, before the flip", (*Shell).scoreIf)
	add("pile", "pile [me|bot]", "points by category for a captured pile", (*Shell).pile)
	add("card", "card <id>", "one card, e.g. card 08-bright", (*Shell).card)
	add("month", "month <n|flower>", "the four cards of a month, e.g. month 8 or month pampas", (*Shell).month)
	add("score", "score <id> ...", "score any pile of cards", (*Shell).score)
	add("rules", "rules", "how scoring works, in short", func(*Shell, []string) (string, error) { return view.RulesSummary, nil })
	add("help", "help", "this list", func(*Shell, []string) (string, error) { return Help(), nil })
	add("quit", "quit", "leave", nil)
}

// other names people are likely to type, and the tool names the AI players use.
var aliases = map[string]string{"show": "turn", "t": "turn", "unseen_cards": "unseen", "score_if": "scoreif",
	"score-if": "scoreif", "pile_breakdown": "pile", "?": "help", "exit": "quit", "q": "quit", "deal": "new"}

// Help lists every command.
func Help() string {
	var b strings.Builder
	b.WriteString("Play Matgo against the greedy bot, or look things up.\n\n")
	for _, name := range order {
		c := commands[name]
		fmt.Fprintf(&b, "  %-19s %s\n", c.use, c.what)
	}
	return strings.TrimRight(b.String(), "\n")
}

// Run carries out one line of input.
func (s *Shell) Run(line string) Reply {
	args := strings.Fields(strings.ToLower(line))
	if len(args) == 0 {
		return s.reply("", nil)
	}
	name, args := args[0], args[1:]
	if a, ok := aliases[name]; ok {
		name = a
	}
	if name == "play" && len(args) == 1 {
		name, args = args[0], nil
	}
	if isMoveID(name) {
		return s.reply(s.play(name))
	}
	if name == "quit" {
		r := s.reply("Bye.", nil)
		r.Quit = true
		return r
	}
	c, ok := commands[name]
	if !ok || c.run == nil {
		return s.reply("", fmt.Errorf("unknown command %q: type help for the list", name))
	}
	return s.reply(c.run(s, args))
}

func (s *Shell) reply(text string, err error) Reply {
	r := Reply{Text: text, Moves: []Move{}}
	if err != nil {
		r.Text, r.Error = err.Error(), true
	}
	if s.t != nil {
		v, legal := s.t.Turn()
		for i, m := range legal {
			r.Moves = append(r.Moves, Move{ID: view.MoveID(i), Label: label(v, m), Move: m})
		}
		seen := bridge.SeenOf(v)
		r.View = &seen
		r.Over, _, _ = s.t.Result()
	}
	return r
}

func isMoveID(s string) bool {
	n, err := strconv.Atoi(strings.TrimPrefix(s, "m"))
	return strings.HasPrefix(s, "m") && err == nil && n > 0
}

var errNoGame = fmt.Errorf("no game yet: type new to deal one")

func (s *Shell) deal(args []string) (string, error) {
	seed := rand.Uint64N(1 << 32)
	seat := 0
	for _, a := range args {
		if a == "second" {
			seat = 1
			continue
		}
		n, err := strconv.ParseUint(a, 10, 64)
		if err != nil {
			return "", fmt.Errorf("new takes a seed (a whole number) and/or the word second")
		}
		seed = n
	}
	s.t = table.New(seed, game.DefaultRules(), "you", s.bot, seat)
	head := fmt.Sprintf("New game, seed %d, against %s. You move %s.\n", seed, s.bot.Name(), map[int]string{0: "first", 1: "second"}[seat])
	if seat == 1 {
		head += "\nWhat happened:\n" + s.events(s.t.Events())
	}
	return head + "\n" + s.turnText(), nil
}

func (s *Shell) turn([]string) (string, error) {
	if s.t == nil {
		return "", errNoGame
	}
	return s.turnText(), nil
}

func (s *Shell) turnText() string {
	if over, winner, r := s.t.Result(); over {
		return view.ResultText(winner, r) + " Type new to play again."
	}
	v, legal := s.t.Turn()
	return strings.TrimRight(view.Situation(v, legal), "\n")
}

func (s *Shell) events(es []game.Event) string {
	var b strings.Builder
	for _, e := range es {
		b.WriteString("  " + view.EventLine(e, s.t.Seat(), s.bot.Name()) + "\n")
	}
	return b.String()
}

func (s *Shell) play(id string) (string, error) {
	if s.t == nil {
		return "", errNoGame
	}
	_, legal := s.t.Turn()
	if len(legal) == 0 {
		return "", fmt.Errorf("the game is over: type new to play again")
	}
	i := view.MoveIndex(id, len(legal))
	if i < 0 {
		return "", fmt.Errorf("%s is not one of your moves (m1 to %s): type turn to see them", id, view.MoveID(len(legal)-1))
	}
	events, err := s.t.Play(legal[i], nil)
	if err != nil {
		return "", err
	}
	return "What happened:\n" + s.events(events) + "\n" + s.turnText(), nil
}

// current is the turn the look-up tools answer about.
func (s *Shell) current() (game.View, []game.Move, error) {
	if s.t == nil {
		return game.View{}, nil, errNoGame
	}
	v, legal := s.t.Turn()
	return v, legal, nil
}

func (s *Shell) unseen(args []string) (string, error) {
	month, err := parseMonth(args)
	if err != nil {
		return "", err
	}
	v, _, err := s.current()
	if err != nil {
		return "", err
	}
	u := view.UnseenCards(v, month)
	var b strings.Builder
	fmt.Fprintf(&b, "%s (month %d)\n  seen:   %s\n  unseen: ", u.Name, u.Month, orNone(u.Seen))
	b.WriteString(orNone(u.Unseen))
	if len(u.Unseen) > 0 {
		b.WriteString("\n  (each unseen card is in the bot's hand or the draw pile)")
	}
	return b.String(), nil
}

func (s *Shell) scoreIf(args []string) (string, error) {
	v, legal, err := s.current()
	if err != nil {
		return "", err
	}
	if len(args) != 1 {
		return "", fmt.Errorf("scoreif takes one move, e.g. scoreif m2")
	}
	i := view.MoveIndex(args[0], len(legal))
	if i < 0 {
		return "", fmt.Errorf("%s is not one of your moves: type turn to see them", args[0])
	}
	p := view.ScoreIf(v, legal[i])
	return fmt.Sprintf("%s captures: %s\nscore: %d now, %d after\n(%s)", args[0], orNone(p.Captures), p.ScoreNow, p.ScoreAfter, p.Note), nil
}

func (s *Shell) pile(args []string) (string, error) {
	v, _, err := s.current()
	if err != nil {
		return "", err
	}
	who, pile := "your", v.MyPile
	if len(args) > 0 {
		switch args[0] {
		case "me", "mine":
		case "bot", "opponent", "them", s.bot.Name():
			who, pile = "the bot's", v.TheirPile
		default:
			return "", fmt.Errorf("pile takes me or bot")
		}
	}
	return who + " pile: " + pileText(view.Breakdown(pile, v.StopAt)), nil
}

// categories in the order a player reads a score.
var categories = []string{"brights", "animals", "ribbons", "junk", "godori", "red poem", "blue", "grass"}

func pileText(p view.PileScore) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d cards, %d points", p.Cards, p.Total)
	if p.NeededToStop > 0 {
		fmt.Fprintf(&b, ", %d more to stop", p.NeededToStop)
	}
	kinds := []string{}
	for _, k := range []string{"bright", "animal", "ribbon", "junk", "double_junk"} {
		if n := p.Counts[k]; n > 0 {
			kinds = append(kinds, fmt.Sprintf("%d %s", n, strings.ReplaceAll(k, "_", " ")))
		}
	}
	if len(kinds) > 0 {
		b.WriteString("\n  cards:  " + strings.Join(kinds, ", "))
	}
	points := []string{}
	for _, c := range categories {
		if n := p.Points[c]; n > 0 {
			points = append(points, fmt.Sprintf("%s %d", c, n))
		}
	}
	if len(points) > 0 {
		b.WriteString("\n  points: " + strings.Join(points, ", "))
	}
	if p.SwingCounted != "" {
		b.WriteString("\n  the September animal is " + p.SwingCounted)
	}
	return b.String()
}

func (s *Shell) card(args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("card takes one card id, e.g. card 08-bright (month month lists a month's ids)")
	}
	c, ok := cardByID(args[0])
	if !ok {
		return "", fmt.Errorf("no card %q: ids look like 08-bright or 11-double-junk; try month 8", args[0])
	}
	var b strings.Builder
	b.WriteString(view.Describe(c))
	others := []string{}
	for _, o := range hwatu.Deck() {
		if o.Month == c.Month && o.ID != c.ID {
			others = append(others, o.ID)
		}
	}
	b.WriteString("\n  same month: " + strings.Join(others, ", "))
	if where := s.where(c); where != "" {
		b.WriteString("\n  this game:  " + where)
	}
	return b.String(), nil
}

func (s *Shell) month(args []string) (string, error) {
	month, err := parseMonth(args)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "month %d, %s:", month, view.MonthName(month))
	for _, c := range hwatu.Deck() {
		if c.Month != month {
			continue
		}
		b.WriteString("\n  " + view.Describe(c))
		if where := s.where(c); where != "" {
			b.WriteString(": " + where)
		}
	}
	return b.String(), nil
}

// where says where a card is in the current game, as far as the player
// knows; "" when no game is going.
func (s *Shell) where(c hwatu.Card) string {
	v, _, err := s.current()
	if err != nil {
		return ""
	}
	for _, seen := range view.UnseenCards(v, c.Month).Seen {
		if id, place, ok := strings.Cut(seen, " ("); ok && id == c.ID {
			return strings.TrimSuffix(place, ")")
		}
	}
	return "unseen (the bot's hand or the draw pile)"
}

func (s *Shell) score(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("score takes card ids, e.g. score 01-bright 03-bright 08-bright")
	}
	ids := make([]string, len(args))
	for i, a := range args {
		ids[i] = canonical(a)
	}
	if _, err := bridge.Score(ids); err != nil { // the same checks the rules page makes
		return "", err
	}
	pile := make([]hwatu.Card, len(ids))
	for i, id := range ids {
		pile[i], _ = hwatu.CardByID(id)
	}
	return pileText(view.Breakdown(pile, game.DefaultRules().StopAt)), nil
}

// parseMonth reads a month as a number (8) or a flower (pampas, black clover).
func parseMonth(args []string) (int, error) {
	text := strings.Join(args, " ")
	if n, err := strconv.Atoi(text); err == nil && n >= 1 && n <= 12 {
		return n, nil
	}
	for m := 1; m <= 12; m++ {
		if text != "" && view.MonthName(m) == text {
			return m, nil
		}
	}
	names := make([]string, 12)
	for m := range 12 {
		names[m] = view.MonthName(m + 1)
	}
	return 0, fmt.Errorf("a month is 1 to 12 or a flower: %s", strings.Join(names, ", "))
}

// canonical lets "8-bright" stand for "08-bright".
func canonical(id string) string {
	if len(id) > 1 && id[1] == '-' {
		return "0" + id
	}
	return id
}

func cardByID(id string) (hwatu.Card, bool) { return hwatu.CardByID(canonical(id)) }

func orNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

// label is a move as a button shows it: the card and what it takes.
func label(v game.View, m game.Move) string {
	switch m.Action {
	case game.Go:
		return "GO"
	case game.Stop:
		return "STOP"
	case game.Take:
		return "take " + m.Target
	}
	c, _ := hwatu.CardByID(m.Card)
	var caught []string
	for _, t := range v.Table {
		if t.Month == c.Month && (m.Target == "" || t.ID == m.Target) {
			caught = append(caught, t.ID)
		}
	}
	if len(caught) == 0 {
		return m.Card
	}
	return m.Card + " → " + strings.Join(caught, ", ")
}
