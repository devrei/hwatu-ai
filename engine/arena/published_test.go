package arena

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/devrei/hwatu-ai/engine/game"
)

// Every published replay must still replay to the same events and result
// with today's engine. A rule change that would alter a published game fails
// here, before the site shows a result the engine no longer agrees with.
func TestPublishedReplaysStillVerify(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "replays", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no published replays found (%v)", err)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			var r struct {
				Seed      uint64
				Rules     game.Rules
				Result    game.Result
				Illegal   [2]int
				Events    []game.Event
				Decisions []Decision
			}
			if err := json.Unmarshal(raw, &r); err != nil {
				t.Fatal(err)
			}
			rec := Record{Seed: r.Seed, Result: r.Result, Illegal: r.Illegal, Events: r.Events, Decisions: r.Decisions}
			if err := Verify(r.Rules, rec); err != nil {
				t.Error(err)
			}
		})
	}
}
