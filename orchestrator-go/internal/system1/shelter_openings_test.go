package system1

import (
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/blueprints"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

// cq-8jf: a sealed cabin is no trap. Recovery in or into it breaks the doorway's temporary
// blocks and nothing else; walls are never dug while the doorway stands.
func TestRecover_LeavesOwnCabinByTheDoorway(t *testing.T) {
	st := NewAgentState()
	st.SetCabinBuilt(blueprints.CabinTotalBlocks)
	st.SetShelterPos(&civquestv1.BlockPosProto{X: 0, Y: 64, Z: 0})
	lw := &fsmWorld{ctx: &FSMContext{AgentID: "a", State: st}}
	walls := []*civquestv1.VisibleBlock{
		blk(2, 65, 0, "minecraft:cobblestone"), blk(-2, 65, 0, "minecraft:cobblestone"), blk(0, 65, -2, "minecraft:cobblestone"),
		blk(0, 65, 2, "minecraft:cobblestone"), blk(0, 66, 2, "minecraft:cobblestone"),
	}
	frame := rf(100, 1000, withBlocks(walls...))
	for _, tc := range []struct {
		name   string
		pos    *civquestv1.Vec3
		target [3]float64
	}{
		{"enclosed inside", &civquestv1.Vec3{X: 0.5, Y: 65, Z: 0.5}, [3]float64{20, 64, 0}},
		{"coming home to the doorstep", &civquestv1.Vec3{X: 0.5, Y: 64, Z: 3.5}, [3]float64{0.5, 64, 0.5}},
	} {
		loc := recoverLocal{recoverArgs: recoverArgs{Cause: CauseEnclosed, Target: tc.target, HasTarget: true}, Climb: true}
		in, handled := loc.doorwayStep(lw, frame, tc.pos)
		got := in.GetInteractBlock()
		if !handled || got.GetPos().GetX() != 0 || got.GetPos().GetY() != 66 || got.GetPos().GetZ() != 2 {
			t.Errorf("%s: handled=%v intent=%v, want the upper doorway block broken", tc.name, handled, in)
		}
	}
	// Away from the cabin, ordinary recovery digs as before.
	loc := recoverLocal{recoverArgs: recoverArgs{Cause: CauseEnclosed}}
	if _, handled := loc.doorwayStep(lw, frame, &civquestv1.Vec3{X: 40, Y: 64, Z: 40}); handled {
		t.Error("handled a recovery away from the cabin")
	}
}

// cq-zjv: the night in a cabin. A rest is declared only inside behind a shut or blocked
// doorway; nobody in the doorway is walled out; a sealed doorway is opened from outside; and a
// way in that is never walked is reported and not rested over.
func TestCabinNight_InsideShutAndNobodyWalledOut(t *testing.T) {
	site := &civquestv1.BlockPosProto{X: 0, Y: 64, Z: 0}
	windows := []*civquestv1.VisibleBlock{blk(-2, 66, 0, "minecraft:cobblestone"), blk(2, 66, 0, "minecraft:cobblestone")}
	door := func(id, state string) []*civquestv1.VisibleBlock {
		a, b := blk(0, 65, 2, id), blk(0, 66, 2, id)
		a.BlockStateString, b.BlockStateString = state, state
		return append([]*civquestv1.VisibleBlock{a, b}, windows...)
	}
	night := func(pos *civquestv1.Vec3, tick int64, blocks []*civquestv1.VisibleBlock, others ...*civquestv1.VisibleEntity) *fsmWorld {
		st := NewAgentState()
		st.SetCabinBuilt(blueprints.CabinTotalBlocks)
		st.SetShelterPos(site)
		f := rf(tick, 14000, withBlocks(blocks...), withEntities(others...))
		f.Status.Position = pos
		f.Status.Inventory = []*civquestv1.ItemStackProto{item(0, "minecraft:cobblestone", 8)}
		return &fsmWorld{fsm: &AgentFSM{currentRoutine: RoutineSleep}, tick: tick,
			ctx: &FSMContext{AgentID: "a", State: st, Frame: f}}
	}
	centre := &civquestv1.Vec3{X: 0.5, Y: 65, Z: 0.5}
	peer := &civquestv1.VisibleEntity{EntityType: "minecraft:player", Position: &civquestv1.Vec3{X: 0.5, Y: 65, Z: 3.2}}

	for name, tc := range map[string]struct {
		blocks []*civquestv1.VisibleBlock
		rests  bool
	}{
		"shut door":    {door("minecraft:oak_door", "half=lower,open=false"), true},
		"blocked":      {door("minecraft:cobblestone", ""), true},
		"door ajar":    {door("minecraft:oak_door", "half=lower,open=true"), false},
		"half blocked": {append([]*civquestv1.VisibleBlock{blk(0, 65, 2, "minecraft:cobblestone")}, windows...), false},
	} {
		w := night(centre, 100, tc.blocks, peer)
		m := w.shelterMoveLocked(cabinTend{})
		if !m.Hold || m.Place != nil || (m.Rest != "") != tc.rests {
			t.Errorf("%s: move %+v, want a hold with rest=%v and nothing set where someone stands", name, m, tc.rests)
		}
	}
	if m := night(centre, 100, windows).shelterMoveLocked(cabinTend{}); m.Place == nil {
		t.Errorf("open doorway with nobody by it: %+v, want it blocked", m)
	}
	outside := &civquestv1.Vec3{X: 0.5, Y: 64, Z: 3.5}
	if m := night(outside, 100, door("minecraft:cobblestone", "")).shelterMoveLocked(cabinTend{}); m.Break == nil {
		t.Errorf("walled out: %+v, want the doorway broken", m)
	}
	// Blocked, but not in view from the back of the room: look from the middle before resting.
	back := &civquestv1.Vec3{X: 0.5, Y: 65, Z: -0.5}
	if m := night(back, 100, windows).shelterMoveLocked(cabinTend{}); m.Walk == nil || m.Rest != "" {
		t.Errorf("doorway out of view: %+v, want a look from the middle", m)
	}
	// Somebody in the middle: the next cell of the room is taken.
	sharer := &civquestv1.VisibleEntity{EntityType: "minecraft:player", Position: centre}
	if m := night(outside, 100, door("minecraft:oak_door", ""), sharer).shelterMoveLocked(cabinTend{}); m.Walk == nil || m.Walk.Z != -0.5 {
		t.Errorf("centre taken: %+v, want the cell behind it", m)
	}

	// A way in that is walked and walked without arriving.
	var l shelterLocal
	var w *fsmWorld
	var noted bool
	for i := int64(1); i <= tendAsks+2; i++ {
		w = night(outside, i*fittingWalk, door("minecraft:oak_door", ""))
		w.fsm.eventSink = func(_ int64, category, _ string, _ map[string]any) { noted = noted || category == EventUnreachable }
		w.tendShelter(&l)
		if l.Rest != "" {
			t.Fatalf("resting outside: %q", l.Rest)
		}
	}
	if m := w.shelterMoveLocked(l.Tend); !noted || !m.none() {
		t.Errorf("after the walks: reported=%v move %+v, want it said and given up", noted, m)
	}
	// The next night it is tried again.
	if m := night(outside, 30000, door("minecraft:oak_door", "")).shelterMoveLocked(l.Tend); m.Walk == nil {
		t.Errorf("walled out for good: %+v", m)
	}
}
