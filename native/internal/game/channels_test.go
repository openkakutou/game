package game

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The web keeps its own slots (src/audio/sound-channels.ts), because only the
// page knows which sounds still play: its test reads the same cases.
func TestRequestSlot(t *testing.T) {
	raw, err := os.ReadFile("testdata/sound-channels.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string
		Slots []struct {
			Owner, Channel int
			Playing        bool
			Priority       int
			Started        int64
		}
		Owner, Channel int
		LowPriority    bool
		Priority       int
		Want           int
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var slots []SoundSlot
			for _, s := range c.Slots {
				slots = append(slots, SoundSlot{Owner: s.Owner, Priority: s.Priority, ChannelNo: s.Channel, Playing: s.Playing, Started: s.Started})
			}
			if got := RequestSlot(slots, c.Owner, c.Channel, c.Priority, c.LowPriority); got != c.Want {
				t.Errorf("slot = %d, want %d", got, c.Want)
			}
		})
	}
}

func TestQueueCues_CarriesChannelAndLowPriority(t *testing.T) {
	m := &Match{}
	m.queueCues([match.MaxPlayers][]evaluator.SoundEvent{{{Group: 1, Sample: 0, Channel: 2, LowPriority: true}}, nil})
	c := m.DrainCues(nil)
	if len(c) != 1 || c[0].Channel != 2 || !c[0].LowPriority {
		t.Fatalf("cues = %+v, want channel 2 lowpriority", c)
	}
}
