package eval

import (
	"strings"

	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

// The box the mod's GroundSurveyor reports (cq-vce).
const (
	simSurveyReach  = int32(8)
	simSurveyDown   = int32(8)
	simSurveyHeight = int32(20)
)

// simBuiltBlock mirrors the surveyor's test of what someone made, for the blocks tests use.
func simBuiltBlock(id string) bool {
	for _, s := range []string{"_planks", "_door", "_slab", "_stairs", "_fence", "_trapdoor", "torch", "campfire",
		"crafting_table", "furnace", "chest", "barrel", "_bed", "ladder", "glass", "bricks", "cobblestone", "farmland"} {
		if strings.Contains(id, s) {
			return true
		}
	}
	return false
}

// groundSurvey mirrors the mod's GroundSurveyor.
func (s *PlaytestSim) groundSurvey(feet BlockPosKey) *civquestv1.GroundSurvey {
	n := 2*simSurveyReach + 1
	g := &civquestv1.GroundSurvey{Size: n, Height: simSurveyHeight,
		Origin: &civquestv1.BlockPosProto{X: feet.X - simSurveyReach, Y: feet.Y - simSurveyDown, Z: feet.Z - simSurveyReach}}
	lists := []*[]uint32{&g.Terrain, &g.Occupied, &g.Kept, &g.Water, &g.Lava, &g.Soil}
	for _, l := range lists {
		*l = make([]uint32, n*n)
	}
	for dz := int32(0); dz < n; dz++ {
		for dx := int32(0); dx < n; dx++ {
			i := dx + dz*n
			for dy := int32(0); dy < simSurveyHeight; dy++ {
				k := BlockPosKey{X: g.Origin.X + dx, Y: g.Origin.Y + dy, Z: g.Origin.Z + dz}
				id := s.World.Blocks[k]
				bit := uint32(1) << dy
				switch {
				case id == "":
				case isSimWater(id):
					g.Water[i] |= bit
				case strings.Contains(id, "lava"):
					g.Lava[i] |= bit
				default:
					g.Occupied[i] |= bit
					plant := strings.HasSuffix(id, "_leaves") || strings.HasSuffix(id, "_log")
					if isSimSolid(id) && !plant {
						g.Terrain[i] |= bit
					}
					if simBuiltBlock(id) || s.breakRefusedAt(k) {
						g.Kept[i] |= bit
					}
					if id == "minecraft:dirt" || id == "minecraft:grass_block" {
						g.Soil[i] |= bit
					}
				}
			}
		}
	}
	return g
}
