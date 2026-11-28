package system1

import (
	"testing"

	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

// holedSurvey is a flat site round (0, 0) at floor height 64 with one hollow in the footprint.
func holedSurvey() *civquestv1.GroundSurvey {
	const size = 17
	g := &civquestv1.GroundSurvey{Origin: &civquestv1.BlockPosProto{X: -8, Y: 56, Z: -8}, Size: size, Height: 20}
	for i := 0; i < size*size; i++ {
		ground := uint32(0xff) // y 56..63
		if i%size == 8 && i/size == 8 {
			ground = 0x7f // the cell under the centre is missing
		}
		g.Terrain = append(g.Terrain, ground)
		g.Occupied = append(g.Occupied, ground)
	}
	return g
}

// cq-vce: levelling walked again and again to a standing spot already given up (live smoke
// 2026-11-28: "WATCHDOG refused on shelter").
func TestLevelGround_NeverWalksToAPlaceGivenUp(t *testing.T) {
	st := NewAgentState()
	frame := rf(100, 1000)
	frame.Status.Position = &civquestv1.Vec3{X: 7.5, Y: 64, Z: 0.5} // too far to place from
	frame.Status.Inventory = []*civquestv1.ItemStackProto{{ItemId: "minecraft:dirt", Count: 8}}
	frame.GroundSurvey = holedSurvey()
	lw := &fsmWorld{ctx: &FSMContext{AgentID: "a", State: st, Frame: frame}, tick: 1000}
	l := shelterLocal{Pos: &civquestv1.BlockPosProto{X: 0, Y: 64, Z: 0}}
	walks := 0
	for tick := int64(1000); tick < 1400; tick += levelPace {
		frame.WorldTick, lw.tick = tick, tick
		intents, verdict, _ := lw.levelGround(&l)
		if verdict == groundRefused {
			if walks == 0 {
				t.Fatal("the site was refused before any spot was tried")
			}
			return // every spot given up: the owner leaves the site
		}
		for _, in := range intents {
			at := in.GetNavigate().GetTarget()
			if at == nil {
				continue
			}
			if st.givenUp(at.X, at.Y, at.Z, tick) {
				t.Fatalf("tick %d: walk to %v, a place already given up", tick, at)
			}
			walks++
			st.MarkTargetUnreachable(at.X, at.Y, at.Z, tick, DefaultUnreachableTargetTTL)
		}
	}
	t.Fatalf("after %d walks the site was neither levelled nor left", walks)
}

// cq-vce: a levelled plot nobody could walk back to was neither built on nor left, and the
// agent stood there all night (live smoke 2026-11-28: "WATCHDOG no_progress on shelter").
func TestSiteCabin_LevelledPlotWithNoWayBackIsPassedOver(t *testing.T) {
	st := NewAgentState()
	st.SetCollectiveSettlementSite(0.5, 64, 0.5)
	frame := rf(100, 1000)
	frame.Status.Position = &civquestv1.Vec3{X: 20.5, Y: 56, Z: 14.5}
	frame.Status.Inventory = []*civquestv1.ItemStackProto{{ItemId: "minecraft:cobblestone", Count: 33}}
	lw := &fsmWorld{ctx: &FSMContext{AgentID: "a", State: st, Frame: frame}, tick: 1000}
	l := shelterLocal{}
	lw.siteCabin(&l)
	if l.Pos == nil {
		t.Fatal("no plot chosen")
	}
	at := lightSite(l.Pos)
	l.Ground = groundJob{At: at, Done: true}
	if _, v := lw.siteCabin(&l); v != siteBuild || l.Pos == nil {
		t.Fatalf("verdict %v local %+v, want the levelled plot built on", v, l)
	}
	st.MarkTargetUnreachable(float64(at.X)+0.5, float64(at.Y), float64(at.Z)+0.5, 1000, DefaultUnreachableTargetTTL)
	if _, v := lw.siteCabin(&l); v != siteWait || l.Pos != nil {
		t.Fatalf("verdict %v local %+v, want the plot passed over", v, l)
	}
}
