package agents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hwatu-ai/arena"
	"hwatu-ai/game"
	"hwatu-ai/lobby"
)

// fakeOllama answers with the given replies in order, one per request.
func fakeOllama(t *testing.T, replies ...string) *Ollama {
	t.Helper()
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request: %v", err)
		}
		reply := replies[min(i, len(replies)-1)]
		i++
		json.NewEncoder(w).Encode(chatResponse{Message: Message{Role: "assistant", Content: reply}})
	}))
	t.Cleanup(srv.Close)
	return &Ollama{BaseURL: srv.URL, HTTP: srv.Client()}
}

func position(t *testing.T) (game.View, []game.Move) {
	t.Helper()
	g := game.New(5, game.DefaultRules())
	legal := g.LegalMoves()
	if len(legal) < 2 {
		t.Fatal("need a position with a choice")
	}
	return g.ViewFor(0), legal
}

func TestChooseValidAnswer(t *testing.T) {
	v, legal := position(t)
	a := New(Personas["halmeoni"], "test", fakeOllama(t, `{"move":"m2","reason":"safe"}`))
	if got := a.Choose(v, legal); got != legal[1] {
		t.Errorf("got %+v, want %+v", got, legal[1])
	}
	if a.Stats.Decisions != 1 || a.Stats.Retries != 0 || len(a.Reasons) != 1 {
		t.Errorf("stats %+v reasons %v", a.Stats, a.Reasons)
	}
}

func TestChooseRetriesThenSucceeds(t *testing.T) {
	v, legal := position(t)
	a := New(Personas["gogo"], "test", fakeOllama(t, `not json`, `{"move":"m99","reason":"?"}`, `{"move":"m1","reason":"ok"}`))
	if got := a.Choose(v, legal); got != legal[0] {
		t.Errorf("got %+v, want %+v", got, legal[0])
	}
	if a.Stats.BadJSON != 1 || a.Stats.UnknownMove != 1 || a.Stats.Retries != 2 || a.Stats.Failed != 0 {
		t.Errorf("stats %+v", a.Stats)
	}
	// Every reply is kept word for word, with the referee's reason for each rejection.
	ex := a.Explain()
	if ex == nil || ex.Model != "test" || ex.Reason != "ok" || len(ex.Attempts) != 3 {
		t.Fatalf("explanation %+v", ex)
	}
	if ex.Attempts[0].Reply != "not json" || ex.Attempts[0].Problem == "" ||
		ex.Attempts[1].Problem == "" || ex.Attempts[2].Problem != "" {
		t.Errorf("attempts %+v", ex.Attempts)
	}
	if a.Explain() != nil {
		t.Error("an explanation should be handed over only once")
	}
	var _ arena.Explainer = a
}

func TestChooseGivesUp(t *testing.T) {
	v, legal := position(t)
	a := New(Personas["professor"], "test", fakeOllama(t, `{"move":"play the crane"}`))
	if got := a.Choose(v, legal); got != (game.Move{}) {
		t.Errorf("got %+v, want an empty move for the arena to reject", got)
	}
	if a.Stats.Failed != 1 || a.Stats.UnknownMove != 3 {
		t.Errorf("stats %+v", a.Stats)
	}
}

func TestChooseRole(t *testing.T) {
	a := New(Personas["chatterbox"], "test", fakeOllama(t, `{"role":"commentator","reason":"I love to talk!"}`))
	inv := lobby.Invitation{Open: map[lobby.Role]int{lobby.Player: 2, lobby.Commentator: 1, lobby.Spectator: -1}}
	role, reason, err := a.ChooseRole(inv, "")
	if err != nil || role != "commentator" || reason == "" {
		t.Errorf("got %q %q %v", role, reason, err)
	}
	// The agent can be used wherever the lobby expects a Chooser.
	var _ lobby.Chooser = a
}

func TestPromptShowsOnlyVisibleCards(t *testing.T) {
	g := game.New(5, game.DefaultRules())
	p := buildPrompt(g.ViewFor(0), g.LegalMoves())
	for _, c := range g.ViewFor(1).Hand {
		if strings.Contains(p, c.ID+" (") {
			t.Errorf("prompt reveals opponent card %s", c.ID)
		}
	}
	if !strings.Contains(p, "m1:") {
		t.Error("prompt lists no moves")
	}
}
