package integration

// cq-zjv: the settlers stood out the night in their doorways rather than inside.

import (
	"math"
	"strings"
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/eval"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1"
)

// inRefuge: the whole body is inside the cabin and out of the doorway, so the door can shut.
func inRefuge(p eval.SimVec, site *civquestv1.BlockPosProto) bool {
	dx, dz := p.X-float64(site.X)-0.5, p.Z-float64(site.Z)-0.5
	return math.Abs(dx) < 1.5 && dz > -1.5 && dz < 1.2 && math.Floor(p.Y) == float64(site.Y+1)
}

func TestCabin_NightIsSpentInsideBehindTheShutDoor(t *testing.T) {
	// Where the agent stands when night falls, as offsets from the cabin's centre.
	for name, from := range map[string][2]float64{"in the doorway": {0, 2}, "on the doorstep": {0, 3}, "off to the side": {4, 3}} {
		t.Run(name, func(t *testing.T) {
			s, state := buildCabin(t, &civquestv1.ItemStackProto{ItemId: "minecraft:spruce_planks", Count: 100})
			site := state.GetShelterPos()
			if len(placedIn(s, "_door")) != 1 {
				t.Fatalf("no door hung (%s)", s.InventorySummary())
			}
			var rests []string
			s.FSM.SetEventSink(func(_ int64, category, summary string, _ map[string]any) {
				if category == system1.EventRest {
					rests = append(rests, summary)
				}
			})
			s.TOD = 13000
			s.Pos = eval.SimVec{X: float64(site.X) + 0.5 + from[0], Y: float64(site.Y + 1), Z: float64(site.Z) + 0.5 + from[1]}
			s.Run(simTicksPerMinute)
			if !inRefuge(s.Pos, site) {
				t.Fatalf("not inside: pos %+v, site %v\n%s", s.Pos, site, traceTail(s, len(s.Steps)-30, len(s.Steps)))
			}
			from := len(s.Steps)
			s.RunUntil(func(s *eval.PlaytestSim) bool { return s.TOD%24000 >= 22000 }, 12*simTicksPerMinute)
			for _, st := range s.Steps[from:] {
				if !inRefuge(eval.SimVec{X: st.Pos.X, Y: st.Pos.Y, Z: st.Pos.Z}, site) {
					t.Fatalf("left in the night at tick %d: %+v", st.Tick, st.Pos)
				}
			}
			if len(rests) == 0 || !strings.Contains(rests[len(rests)-1], "resting") || !strings.Contains(rests[len(rests)-1], "shut door") {
				t.Errorf("no rest declared behind the door: %v", rests)
			}
			s.RunUntil(func(s *eval.PlaytestSim) bool { return s.TOD%24000 < 11000 }, 3*simTicksPerMinute)
			s.Run(simTicksPerMinute / 2)
			if len(rests) == 0 || !strings.Contains(rests[len(rests)-1], "rest over") {
				t.Errorf("still resting in the morning: %v", rests)
			}
		})
	}
}
