---
name: gortex-blueprints-14-dirs
description: "Work in the blueprints +14 dirs area — 661 symbols across 32 files (66% cohesion)"
---

# blueprints +14 dirs

661 symbols | 32 files | 66% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/cq/agent.go`
- `orchestrator-go/internal/agent/settlement.go`
- `orchestrator-go/internal/agent/settlement_test.go`
- `orchestrator-go/internal/blueprints/blueprint.go`
- `orchestrator-go/internal/blueprints/blueprint_test.go`
- `orchestrator-go/internal/blueprints/frontier_cabin.go`
- `orchestrator-go/internal/blueprints/materials_test.go`
- `orchestrator-go/internal/blueprints/quadrant.go`
- `orchestrator-go/internal/blueprints/quadrant_test.go`
- `orchestrator-go/internal/blueprints/schematic.go`
- `orchestrator-go/internal/blueprints/voxel.go`
- `orchestrator-go/internal/blueprints/voxel_test.go`
- `orchestrator-go/internal/eval/playtest_sim_air.go`
- `orchestrator-go/internal/genetics/genetics.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/inference/gateway.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/proto/v1/place_block.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping.go`
- `orchestrator-go/internal/system1/climb_out.go`
- `orchestrator-go/internal/system1/confidence.go`
- `orchestrator-go/internal/system1/confidence_test.go`
- `orchestrator-go/internal/system1/htpda/fixtures_test.go`
- `orchestrator-go/internal/system1/shelter_openings.go`
- `orchestrator-go/internal/system1/shelter_site.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/vertical/escape.go`
- `orchestrator-go/internal/system1/vertical/vertical.go`
- `orchestrator-go/internal/system1/vertical/vertical_test.go`
- `orchestrator-go/internal/system2/sanitizer.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | SortStableFunc, Rect, byte, uint8, int, ... |
| `orchestrator-go/cmd/cq/agent.go` | createDefaultSkinPNG, err, skinColor, y, targetPath, ... |
| `orchestrator-go/internal/agent/settlement.go` | need, need, SiteQuorum, clanSize, living |
| `orchestrator-go/internal/agent/settlement_test.go` | c, TestSettlement_Quorum, t, got |
| `orchestrator-go/internal/blueprints/blueprint.go` | vm, FromVoxelMatrix, ToVoxelMatrix, newBp |
| `orchestrator-go/internal/blueprints/blueprint_test.go` | TestBlueprint_SubterraneanBasementAndExcavation, st, err, bp, err, ... |
| `orchestrator-go/internal/blueprints/frontier_cabin.go` | i, i, Type, blocks, b, ... |
| `orchestrator-go/internal/blueprints/materials_test.go` | t, n, in, vm, half, ... |
| `orchestrator-go/internal/blueprints/quadrant.go` | width, scaffoldX, midX, scaffoldX, CustomZ, ... |
| `orchestrator-go/internal/blueprints/quadrant_test.go` | vm, anchorY, it, X, closure@32, ... |
| `orchestrator-go/internal/blueprints/schematic.go` | reader, b, rawState, width, length, ... |
| `orchestrator-go/internal/blueprints/voxel.go` | Author, ok, row, data, b, ... |
| `orchestrator-go/internal/blueprints/voxel_test.go` | err, err, err, air, tmpDir, ... |
| `orchestrator-go/internal/eval/playtest_sim_air.go` | simAirQueue, i, Less, Len, cost, ... |
| `orchestrator-go/internal/genetics/genetics.go` | rSkin, x, choice, rng, v, ... |
| `orchestrator-go/internal/governor/reproduction.go` | a, b, maxInt |
| `orchestrator-go/internal/inference/gateway.go` | waitHeap, i, j, j, Less, ... |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | Descriptor, Descriptor, Descriptor, Descriptor, Descriptor, ... |
| `orchestrator-go/internal/proto/v1/place_block.go` | PlaceBlockIntent |
| `orchestrator-go/internal/roles/agrarian/sharecropping.go` | currentTick, ctx, proposal, chat, err, ... |
| `orchestrator-go/internal/system1/climb_out.go` | f, pos, pocketsBeforeClimb, walls, d |
| `orchestrator-go/internal/system1/confidence.go` | FoodScore, itemID |
| `orchestrator-go/internal/system1/confidence_test.go` | score, item, hazardous, found, TestFoodScore_HazardousFoodRejected, ... |
| `orchestrator-go/internal/system1/htpda/fixtures_test.go` | k, GetInt, v, ok |
| `orchestrator-go/internal/system1/shelter_openings.go` | v, sampledAround, pos, dy, c, ... |
| `orchestrator-go/internal/system1/shelter_site.go` | beside, closure@66, out, dist, f, ... |
| `orchestrator-go/internal/system1/state.go` | idx, SetPatrolWaypointIndex |
| `orchestrator-go/internal/system1/vertical/escape.go` | dz, FacingFrom, h, dx |
| `orchestrator-go/internal/system1/vertical/vertical.go` | a, minInt, b |
| `orchestrator-go/internal/system1/vertical/vertical_test.go` | n, max0 |
| `orchestrator-go/internal/system2/sanitizer.go` | maxLen, closure@164, WithMaxChatLength |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | civicDBPath, countClanHorizonRows, err, t, count, ... |

## Connected Communities

- **blueprints +1 dirs · TestDirection_RotateClockwise90** (21 cross-edges)
- **db +17 dirs** (21 cross-edges)
- **blueprints +9 dirs** (17 cross-edges)
- **system1 +20 dirs** (16 cross-edges)
- **system1 +10 dirs · int32** (14 cross-edges)
- **cmd/cq +34 dirs** (12 cross-edges)
- **system1 +15 dirs** (9 cross-edges)
- **system1 · shelterMoveLocked** (3 cross-edges)
- **system1 +5 dirs** (2 cross-edges)
- **. +1 dirs · file_civquest_v1_civquest_proto…** (2 cross-edges)
- **system1 +18 dirs** (2 cross-edges)
- **system1 +14 dirs** (2 cross-edges)
- **. +1 dirs · readNBTValue** (2 cross-edges)
- **system1 +13 dirs** (2 cross-edges)
- **. +1 dirs · generateRandomID** (1 cross-edges)
- **system1 +3 dirs · PlanNextStep** (1 cross-edges)
- **system2 +13 dirs** (1 cross-edges)
- **roles/agrarian · TestIsTenancyAccepted** (1 cross-edges)
- **system1 · TestFoodScore_CommonFoods** (1 cross-edges)
- **blueprints · ComputeExcavation** (1 cross-edges)
- **blueprints · GetQuadrantBounds** (1 cross-edges)
- **system1 +8 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-162")
explore(operation:"context", task:"understand blueprints +14 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
