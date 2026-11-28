package integration

// Play test 2026-11-28 (cq-cly): bert, low on air in a flooded cave, walked to the top of a
// stone block as if it were dry land, hung under the ceiling at y=47.4 with every walk reported
// complete, and drowned. An agent low on air gets to air, ceiling or not.

import (
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/eval"
	"github.com/btposey/civquest/orchestrator-go/internal/system1"
)

// floodedCave is a solid mass of stone from y=44 to y=63 holding a flooded chamber at
// x -3..3, z -1..1, y 50..52.
func floodedCave() *eval.SyntheticStartingWorld {
	w := eval.NewBlankWorld()
	for x := int32(-6); x <= 6; x++ {
		for z := int32(-4); z <= 4; z++ {
			for y := int32(44); y <= 63; y++ {
				id := "minecraft:stone"
				if x >= -3 && x <= 3 && z >= -1 && z <= 1 && y >= 50 && y <= 52 {
					id = "minecraft:water"
				}
				w.Blocks[eval.BlockPosKey{X: x, Y: y, Z: z}] = id
			}
		}
	}
	return w
}

func TestDrowning_FloodedCaveAgentGetsToAir(t *testing.T) {
	for name, tc := range map[string]struct {
		open func(w *eval.SyntheticStartingWorld)
		dug  bool
	}{
		// A flooded shaft at one end of the chamber leads up and out.
		"sideways to a shaft": {open: func(w *eval.SyntheticStartingWorld) {
			for y := int32(53); y <= 63; y++ {
				w.Blocks[eval.BlockPosKey{X: 3, Y: y, Z: 0}] = "minecraft:water"
			}
		}},
		// No open way: one block of the ceiling has air above it.
		"through the ceiling": {dug: true, open: func(w *eval.SyntheticStartingWorld) {
			delete(w.Blocks, eval.BlockPosKey{X: 1, Y: 54, Z: 0})
			delete(w.Blocks, eval.BlockPosKey{X: 1, Y: 55, Z: 0})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			w := floodedCave()
			tc.open(w)
			s := eval.NewPlaytestSim(eval.PlaytestSimConfig{
				Profession: "EXPLORER", Stage: system1.StageBootstrap, World: w,
				Start: eval.SimVec{X: -1.5, Y: 51.2, Z: 0.5}, Inventory: simKit(), Air: 200,
			})
			gotAir := s.RunUntil(func(s *eval.PlaytestSim) bool { return !s.Submerged() }, 600)
			if !gotAir || s.Dead || s.HP < 20 {
				t.Fatalf("no air in time: air reached=%v hp=%v air=%d pos=%+v\n%s",
					gotAir, s.HP, s.Air, s.Pos, traceTail(s, len(s.Steps)-12, len(s.Steps)))
			}
			if dug := len(s.Harvests) > 0; dug != tc.dug {
				t.Errorf("broke blocks %v, want broken=%v", s.Harvests, tc.dug)
			}
			s.Run(400)
			if s.Dead || s.HP < 20 {
				t.Errorf("hurt after reaching air: hp=%v air=%d pos=%+v\n%s",
					s.HP, s.Air, s.Pos, traceTail(s, len(s.Steps)-12, len(s.Steps)))
			}
		})
	}
}
