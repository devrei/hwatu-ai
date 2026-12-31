// Package game runs a two-player Go-Stop (맞고, Matgo) game. The rules in plain words:
// https://github.com/devrei/hwatu-ai/blob/main/docs/HOW-TO-PLAY.md
//
// It is the referee: players only choose among the moves it offers, and it
// reports every notable moment as an Event so bots, AI agents and
// commentators can follow along.
package game

// Rules holds the numbers that vary between house rules. Go-Stop has no
// governing body, so these are one common Matgo convention, not "the" rules.
type Rules struct {
	// StopAt is the pile score that lets a player call go or stop.
	StopAt int
	// PiBakMax: if the winner scored junk points and the loser's junk value
	// is at most this, the winner's points double (피박).
	PiBakMax int
}

// DefaultRules returns the rules used unless a caller chooses others.
func DefaultRules() Rules {
	return Rules{StopAt: 7, PiBakMax: 7}
}
