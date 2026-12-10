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

// scriptedOllama answers request i with replies[i], given as the raw JSON of
// an Ollama message, and keeps every request for the test to inspect.
func scriptedOllama(t *testing.T, replies ...string) (*Ollama, *[]chatRequest) {
	t.Helper()
	var seen []chatRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request: %v", err)
		}
		seen = append(seen, req)
		w.Write([]byte(`{"message":` + replies[min(len(seen)-1, len(replies)-1)] + `}`))
	}))
	t.Cleanup(srv.Close)
	return &Ollama{BaseURL: srv.URL, HTTP: srv.Client()}, &seen
}

func call(name, args string) string {
	return `{"function":{"name":"` + name + `","arguments":` + args + `}}`
}

func TestChooseWithTools(t *testing.T) {
	v, legal := position(t)
	client, seen := scriptedOllama(t,
		`{"role":"assistant","content":"","tool_calls":[`+call("unseen_cards", `{"month":3}`)+`,`+call("score_if", `{"move":"m2"}`)+`]}`,
		`{"role":"assistant","content":"","tool_calls":[`+call("play_move", `{"move":"m99","reason":"x"}`)+`]}`,
		`{"role":"assistant","content":"","tool_calls":[`+call("play_move", `"{\"move\":\"m2\",\"reason\":\"counted the cherries\"}"`)+`]}`,
	)
	a := New(Personas["professor"], "test", client)
	a.Tools = true
	if got := a.Choose(v, legal); got != legal[1] {
		t.Fatalf("got %+v, want %+v", got, legal[1])
	}
	if !strings.Contains(a.Name(), ", tools)") {
		t.Errorf("name %q does not say tools", a.Name())
	}
	want := map[string]int{"unseen_cards": 1, "score_if": 1, "play_move": 2}
	for k, n := range want {
		if a.Stats.ToolCalls[k] != n {
			t.Errorf("tool calls %v, want %v", a.Stats.ToolCalls, want)
		}
	}
	if a.Stats.UnknownMove != 1 || a.Stats.Retries != 1 || a.Stats.Failed != 0 {
		t.Errorf("stats %+v", a.Stats)
	}

	// The second request carries both tool results back to the model.
	req := (*seen)[1]
	last := req.Messages[len(req.Messages)-1]
	if last.Role != "tool" || last.ToolName != "score_if" || !strings.Contains(last.Content, "score_after") {
		t.Errorf("tool result message %+v", last)
	}
	if len(req.Tools) != len(GameTools) || req.Format != nil {
		t.Errorf("request offered %d tools, format %v", len(req.Tools), req.Format)
	}
	// The refused move is explained to the model as an error.
	if got := (*seen)[2].Messages; !strings.Contains(got[len(got)-1].Content, "not one of the offered moves") {
		t.Errorf("refusal not sent back: %+v", got[len(got)-1])
	}

	ex := a.Explain()
	if len(ex.Attempts) != 3 || ex.Reason != "counted the cherries" {
		t.Fatalf("explanation %+v", ex)
	}
	if u := ex.Attempts[0].Tools; len(u) != 2 || u[0].Result == "" || ex.Attempts[1].Tools[0].Error == "" {
		t.Errorf("tool uses %+v / %+v", u, ex.Attempts[1].Tools)
	}
}

func TestToolLoopEndsWithOnlyPlayMove(t *testing.T) {
	v, legal := position(t)
	look := `{"role":"assistant","content":"","tool_calls":[` + call("pile_breakdown", `{"player":"me"}`) + `]}`
	client, seen := scriptedOllama(t, look) // never decides on its own
	a := New(Personas["gogo"], "test", client)
	a.Tools = true
	if got := a.Choose(v, legal); got != (game.Move{}) {
		t.Errorf("got %+v, want no move", got)
	}
	if len(*seen) != maxToolSteps || a.Stats.Failed != 1 {
		t.Fatalf("%d requests, stats %+v", len(*seen), a.Stats)
	}
	final := (*seen)[maxToolSteps-1].Tools
	if len(final) != 1 || final[0].Function.Name != PlayMove {
		t.Errorf("last step offered %+v", final)
	}
}

func TestToolLoopAcceptsAWrittenAnswer(t *testing.T) {
	v, legal := position(t)
	client, _ := scriptedOllama(t, `{"role":"assistant","content":"I decided:\n`+"```json"+`\n{\"move\":\"m2\",\"reason\":\"safe\"}\n`+"```"+`"}`)
	a := New(Personas["halmeoni"], "test", client)
	a.Tools = true
	if got := a.Choose(v, legal); got != legal[1] {
		t.Fatalf("got %+v", got)
	}
	if a.Stats.TextAnswers != 1 || a.Stats.Retries != 0 {
		t.Errorf("stats %+v", a.Stats)
	}
}
