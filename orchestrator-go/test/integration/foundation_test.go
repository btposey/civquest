package integration

// cq-vce: cabins were laid at the founder's height and hung in mid-air over uneven ground.

import (
	"strings"
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/eval"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1"
)

// column sets the ground of one column to end at top (the plain's ground is at 63).
func column(w *eval.SyntheticStartingWorld, x, z, top int32) {
	for y := top + 1; y <= 66; y++ {
		delete(w.Blocks, eval.BlockPosKey{X: x, Y: y, Z: z})
	}
	for y := int32(58); y <= top; y++ {
		w.Blocks[eval.BlockPosKey{X: x, Y: y, Z: z}] = "minecraft:dirt"
	}
}

// solidGround is groundWorld with earth down to 58, so that a hollow is one.
func solidGround(half int32) *eval.SyntheticStartingWorld {
	w := groundWorld(half)
	for z := -half; z <= half; z++ {
		for x := -half; x <= half; x++ {
			for y := int32(58); y < 63; y++ {
				w.Blocks[eval.BlockPosKey{X: x, Y: y, Z: z}] = "minecraft:dirt"
			}
		}
	}
	return w
}

// checkFoundation asserts that nothing hangs: under every footprint column and the doorstep the
// ground runs unbroken up to the floor, and the way to the door is at most a step off it.
func checkFoundation(t *testing.T, s *eval.PlaytestSim, site *civquestv1.BlockPosProto) {
	t.Helper()
	solid := func(x, y, z int32) bool { return s.World.Blocks[eval.BlockPosKey{X: x, Y: y, Z: z}] != "" }
	for dz := int32(-2); dz <= 3; dz++ {
		for dx := int32(-2); dx <= 2; dx++ {
			if dz == 3 && dx != 0 {
				continue
			}
			x, z := site.X+dx, site.Z+dz
			for y := site.Y - 1; y >= 58; y-- {
				if !solid(x, y, z) {
					t.Errorf("hollow under the cabin at %d,%d,%d (floor %d)", x, y, z, site.Y)
					break
				}
			}
		}
	}
	for y := site.Y; y < site.Y+3; y++ {
		if solid(site.X, y, site.Z+3) {
			t.Errorf("doorstep blocked at height %d", y)
		}
	}
	if !solid(site.X, site.Y-2, site.Z+4) || solid(site.X, site.Y+1, site.Z+4) {
		t.Errorf("the way to the door is more than a step off the floor")
	}
	for _, k := range s.Placed {
		under := k.X >= site.X-2 && k.X <= site.X+2 && k.Z >= site.Z-2 && k.Z <= site.Z+2 && k.Y < site.Y
		if under && !strings.HasSuffix(s.World.Blocks[k], "dirt") && !strings.HasSuffix(s.World.Blocks[k], "cobblestone") {
			t.Errorf("%s placed under the floor at %v", s.World.Blocks[k], k)
		}
	}
}

func unevenWorld(shape string) *eval.SyntheticStartingWorld {
	w := solidGround(20)
	for z := int32(-12); z <= 12; z++ {
		for x := int32(-12); x <= 12; x++ {
			switch {
			case shape == "slope" && x < 0:
				column(w, x, z, max(63+x, 61))
			case shape == "pit under a corner" && x >= 1 && x <= 3 && z <= -1 && z >= -3:
				column(w, x, z, 60)
			case shape == "mound inside" && x >= -1 && x <= 0 && z >= -1 && z <= 0:
				column(w, x, z, 65)
			}
		}
	}
	return w
}

func TestFoundation_UnevenGroundIsLevelledBeforeTheFloor(t *testing.T) {
	for _, shape := range []string{"slope", "pit under a corner", "mound inside"} {
		for _, fill := range []string{"carried", "dug nearby"} {
			t.Run(shape+", fill "+fill, func(t *testing.T) {
				extra := []*civquestv1.ItemStackProto{{ItemId: "minecraft:spruce_planks", Count: 100}}
				if fill == "carried" {
					extra = append(extra, &civquestv1.ItemStackProto{ItemId: "minecraft:cobblestone", Count: 40})
				}
				s, state := buildCabinIn(t, unevenWorld(shape), extra...)
				site := state.GetShelterPos()
				checkFoundation(t, s, site)
				t.Logf("floor %d, %d dug, %d placed", site.Y, len(s.Harvests), len(s.Placed))
				floor := 0
				for i, k := range s.Placed {
					if k.Y == site.Y && strings.HasSuffix(s.World.Blocks[k], "_planks") {
						floor++
						for _, later := range s.Placed[i+1:] {
							if later.Y < site.Y && max(later.X-site.X, site.X-later.X) <= 2 && max(later.Z-site.Z, site.Z-later.Z) <= 2 {
								t.Fatalf("filled %v after the floor was begun", later)
							}
						}
						break
					}
				}
				if floor == 0 || s.BodyRefusals() != 0 {
					t.Errorf("floor blocks %d, body refusals %d", floor, s.BodyRefusals())
				}
			})
		}
	}
}

// A plot that needs too much work is passed over; the cabin goes up on level ground.
func TestFoundation_ADeepPitPlotIsPassedOver(t *testing.T) {
	w := solidGround(20)
	for z := int32(-2); z <= -1; z++ {
		for x := int32(1); x <= 2; x++ {
			column(w, x, z, 57)
		}
	}
	s, state := buildCabinIn(t, w, &civquestv1.ItemStackProto{ItemId: "minecraft:spruce_planks", Count: 100})
	site := state.GetShelterPos()
	if site.X == 0 && site.Z == 0 {
		t.Fatalf("built over the pit at %v", site)
	}
	checkFoundation(t, s, site)
}

// With nothing to fill with and nothing to dig it from, no floor is laid over the hollows and
// the agent goes on to other things.
func TestFoundation_NoFillMeansNoSuspendedFloor(t *testing.T) {
	w := eval.NewBlankWorld()
	w.FillGround(-30, -30, 30, 30, "minecraft:sandstone")
	for z := int32(-30); z <= 30; z++ {
		for x := int32(-30); x <= 30; x++ {
			if x%4 != 2 && x%4 != -2 || z%4 != 2 && z%4 != -2 {
				w.Blocks[eval.BlockPosKey{X: x, Y: 62, Z: z}] = "minecraft:sandstone"
			} else {
				delete(w.Blocks, eval.BlockPosKey{X: x, Y: 63, Z: z}) // a hollow two deep
			}
			for y := int32(58); y <= 61; y++ {
				w.Blocks[eval.BlockPosKey{X: x, Y: y, Z: z}] = "minecraft:sandstone"
			}
		}
	}
	var state *system1.AgentState
	s := eval.NewPlaytestSim(eval.PlaytestSimConfig{
		Profession: "EXPLORER", Stage: system1.StageBootstrap, World: w, TimeOfDay: 11800,
		Start: eval.SimVec{X: 0.5, Y: 64, Z: 0.5}, Inventory: append(simKit(), &civquestv1.ItemStackProto{ItemId: "minecraft:spruce_planks", Count: 100}),
		Setup: func(st *system1.AgentState) { state = st },
	})
	s.Run(4 * simTicksPerMinute)
	if state.GetCabinBuilt() != 0 {
		t.Fatalf("%d blocks of a cabin laid at %v with nothing to fill under it", state.GetCabinBuilt(), state.GetShelterPos())
	}
}
