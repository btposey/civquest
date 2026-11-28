---
name: gortex-system1-10-dirs-int32
description: "Work in the system1 +10 dirs · int32 area — 1936 symbols across 59 files (74% cohesion)"
---

# system1 +10 dirs · int32

1936 symbols | 59 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/blueprints/frontier_cabin.go`
- `orchestrator-go/internal/crafting/recipe_graph_test.go`
- `orchestrator-go/internal/eval/advanced_scenarios.go`
- `orchestrator-go/internal/eval/architect_build_smoke_test.go`
- `orchestrator-go/internal/eval/blueprint_builder_e2e_test.go`
- `orchestrator-go/internal/eval/detectors.go`
- `orchestrator-go/internal/eval/playtest_recipes.go`
- `orchestrator-go/internal/eval/playtest_sim.go`
- `orchestrator-go/internal/eval/playtest_sim_air.go`
- `orchestrator-go/internal/eval/playtest_sim_fauna.go`
- `orchestrator-go/internal/eval/scenarios.go`
- `orchestrator-go/internal/eval/synthetic_world.go`
- `orchestrator-go/internal/eval/synthetic_world_hazards.go`
- `orchestrator-go/internal/eval/synthetic_world_perimeter_test.go`
- `orchestrator-go/internal/eval/synthetic_world_test.go`
- `orchestrator-go/internal/eval/timewarp.go`
- `orchestrator-go/internal/eval/timewarp_test.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/system1/bed_claim.go`
- `orchestrator-go/internal/system1/bed_claim_test.go`
- `orchestrator-go/internal/system1/climb_out.go`
- `orchestrator-go/internal/system1/felling.go`
- `orchestrator-go/internal/system1/felling_test.go`
- `orchestrator-go/internal/system1/ladder_activity.go`
- `orchestrator-go/internal/system1/needs.go`
- `orchestrator-go/internal/system1/needs_test.go`
- `orchestrator-go/internal/system1/paving.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/recover_blocks.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/shelter_openings.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/spatialmem/spatialmem_test.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/stations.go`
- `orchestrator-go/internal/system1/task.go`
- `orchestrator-go/internal/system2/chronicler.go`
- `orchestrator-go/test/integration/cabin_fittings_test.go`
- `orchestrator-go/test/integration/drowning_cave_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`
- `orchestrator-go/test/integration/ladder_escape_test.go`
- `orchestrator-go/test/integration/overhead_block_test.go`
- `orchestrator-go/test/integration/playtest2_fixes_test.go`
- `orchestrator-go/test/integration/playtest3_fixes_test.go`
- `orchestrator-go/test/integration/playtest7_fixes_test.go`
- `orchestrator-go/test/integration/playtest8_fixes_test.go`
- `orchestrator-go/test/integration/pocket_escape_test.go`
- `orchestrator-go/test/integration/refused_break_test.go`
- `orchestrator-go/test/integration/settlement_plots_test.go`
- `orchestrator-go/test/integration/shelter_body_test.go`
- `orchestrator-go/test/integration/station_reuse_test.go`
- `orchestrator-go/test/integration/walk_arrival_test.go`
- `orchestrator-go/test/smoke/fishing_smoke_test.go`
- `orchestrator-go/test/smoke/gather_smoke_test.go`
- `orchestrator-go/test/smoke/survival_smoke_test.go`
- `orchestrator-go/test/smoke/tree_choice_smoke_test.go`
- `orchestrator-go/test/smoke/wool_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Title, delete, int32, Ceil |
| `orchestrator-go/internal/agent/runtime.go` | AgentDB |
| `orchestrator-go/internal/blueprints/frontier_cabin.go` | FrontierCabinIntents, center, cx, cz, intent, ... |
| `orchestrator-go/internal/crafting/recipe_graph_test.go` | planksAccepted, logsAccepted, coalAccepted, cobbleAccepted, buildStandardTestNodes |
| `orchestrator-go/internal/eval/advanced_scenarios.go` | bx, world, FinalPosition, pages, CrossedSuccessfully, ... |
| `orchestrator-go/internal/eval/architect_build_smoke_test.go` | err, client, t, coord, intents, ... |
| `orchestrator-go/internal/eval/blueprint_builder_e2e_test.go` | fg, intent, posKey, ok, constructionSkill, ... |
| `orchestrator-go/internal/eval/detectors.go` | FromState, Tick, Reason, Transitions, Count, ... |
| `orchestrator-go/internal/eval/playtest_recipes.go` | VanillaRecipeGraph, VanillaRecipeNodes |
| `orchestrator-go/internal/eval/playtest_sim.go` | hasPick, secs, id, isSimSolid, bodyRefusals, ... |
| `orchestrator-go/internal/eval/playtest_sim_air.go` | dt, cost, k, path, airBlocker, ... |
| `orchestrator-go/internal/eval/playtest_sim_fauna.go` | Catches, Drops, cands, d, applyFaunaIntent, ... |
| `orchestrator-go/internal/eval/scenarios.go` | cfg, traversal, err, err, sim, ... |
| `orchestrator-go/internal/eval/synthetic_world.go` | x, gx, tierHeight, z, dx, ... |
| `orchestrator-go/internal/eval/synthetic_world_hazards.go` | blockID, x, dz, y, height, ... |
| `orchestrator-go/internal/eval/synthetic_world_perimeter_test.go` | to, s, TestFillGroundPerimeterStopsWalkers, i, w, ... |
| `orchestrator-go/internal/eval/synthetic_world_test.go` | sim, tmpDir, id, ok, carrotCount, ... |
| `orchestrator-go/internal/eval/timewarp.go` | runtime, sh, DepositedContainerItems, err, stateBefore, ... |
| `orchestrator-go/internal/eval/timewarp_test.go` | totalTicks, i, tmpDir, TestTimeWarp_Scenario5_NighttimeContemplation, t, ... |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | ok, ItemId, GetIngredients, GetCount, state, ... |
| `orchestrator-go/internal/system1/bed_claim.go` | SetBedRegistry, r |
| `orchestrator-go/internal/system1/bed_claim_test.go` | y, k, agent, x, z, ... |
| `orchestrator-go/internal/system1/climb_out.go` | sideOf, i, dz, sideSet, d, ... |
| `orchestrator-go/internal/system1/felling.go` | tx, cellUnderTrunk, ty, tz, y, ... |
| `orchestrator-go/internal/system1/felling_test.go` | t, TestFelling_HangingTrunkIsStoodUnderOnTheGround, cell |
| `orchestrator-go/internal/system1/ladder_activity.go` | frameSolid, closure@115, f |
| `orchestrator-go/internal/system1/needs.go` | score, bestItem, bestScore, bestItem, it, ... |
| `orchestrator-go/internal/system1/needs_test.go` | t, item, inventory, found, TestFindOptimalFood, ... |
| `orchestrator-go/internal/system1/paving.go` | hasPavedNeighborLocked, neighborKey, key, neighbor, dy, ... |
| `orchestrator-go/internal/system1/recover_activity.go` | cx, bz, obstructed, dz, cz, ... |
| `orchestrator-go/internal/system1/recover_blocks.go` | b, frame, x, y, FindVisibleBlockAt, ... |
| `orchestrator-go/internal/system1/shelter_activity.go` | z, focusTree, x |
| `orchestrator-go/internal/system1/shelter_openings.go` | closed, c |
| `orchestrator-go/internal/system1/spatial_index.go` | x, y, pois, out, z, ... |
| `orchestrator-go/internal/system1/spatialmem/spatialmem_test.go` | mb, ma, build, closure@160, b, ... |
| `orchestrator-go/internal/system1/state.go` | IsTreeOnCooldownLocked, y, x, tick, failedTick, ... |
| `orchestrator-go/internal/system1/stations.go` | z, id, b, y, x, ... |
| `orchestrator-go/internal/system1/task.go` | isAirOrPassableAt, frame, soilBlock, z, canPlantSaplingAt, ... |
| `orchestrator-go/internal/system2/chronicler.go` | ChronicledIDs, BookChronicle, Author, Intent, Pages, ... |
| `orchestrator-go/test/integration/cabin_fittings_test.go` | c, placedIn, out, closure@152, n, ... |
| `orchestrator-go/test/integration/drowning_cave_test.go` | closure@44, closure@49, floodedCave, TestDrowning_FloodedCaveAgentGetsToAir, y, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | vanillaTestRecipeNodes, Radius, dx, Name, forestStand, ... |
| `orchestrator-go/test/integration/ladder_escape_test.go` | abs32, v |
| `orchestrator-go/test/integration/overhead_block_test.go` | closure@31, closure@27, pick, overhead, TestOverheadBlockIsMinedFromBelow, ... |
| `orchestrator-go/test/integration/playtest2_fixes_test.go` | ok, h, t, TestPlaytest2_05_ZombieEngagementDecidedOnce, closure@429, ... |
| `orchestrator-go/test/integration/playtest3_fixes_test.go` | t, closure@114, inv, closure@54, start, ... |
| `orchestrator-go/test/integration/playtest7_fixes_test.go` | closure@76, t, step, s, TestPlaytest7_03_CabinIsBuiltFromWhateverWoodIsHeld, ... |
| `orchestrator-go/test/integration/playtest8_fixes_test.go` | w, w, inv, TestPlaytest8_02_CabinGivenUpIsNotWalkedTo, closure@65, ... |
| `orchestrator-go/test/integration/pocket_escape_test.go` | f, dist, out, dy, add, ... |
| `orchestrator-go/test/integration/refused_break_test.go` | k, stones, broken, w, TestSandbox2_StoneBesideWaterIsMined, ... |
| `orchestrator-go/test/integration/settlement_plots_test.go` | t, closure@89, closure@44, w, id, ... |
| `orchestrator-go/test/integration/shelter_body_test.go` | closure@26, start, closure@45, t, err, ... |
| `orchestrator-go/test/integration/station_reuse_test.go` | t, s, step, t, timberKit, ... |
| `orchestrator-go/test/integration/walk_arrival_test.go` | asked, step, c, TestPlaytest11_RememberedTreeWalkThatIsOverIsNotRepeated, t, ... |
| `orchestrator-go/test/smoke/fishing_smoke_test.go` | f, s, t, assertStayedDry, ok, ... |
| `orchestrator-go/test/smoke/gather_smoke_test.go` | t, t, w, ore, TestSmoke_ExplorerGathersAlongTheWay, ... |
| `orchestrator-go/test/smoke/survival_smoke_test.go` | targets, maxFoodAfterMin, tg, t, d, ... |
| `orchestrator-go/test/smoke/tree_choice_smoke_test.go` | closure@24, w, t, small, s, ... |
| `orchestrator-go/test/smoke/wool_smoke_test.go` | ClaimBed, a, harvestWorld, pred, f, ... |

## Connected Communities

- **system1 +18 dirs** (123 cross-edges)
- **system1 +20 dirs** (90 cross-edges)
- **system1 +10 dirs · Tick** (69 cross-edges)
- **system1 +15 dirs** (68 cross-edges)
- **system1 +14 dirs** (54 cross-edges)
- **blueprints +9 dirs** (37 cross-edges)
- **db +17 dirs** (34 cross-edges)
- **system1 +5 dirs** (27 cross-edges)
- **system2 +13 dirs** (17 cross-edges)
- **cmd/cq +34 dirs** (15 cross-edges)
- **agent +11 dirs** (15 cross-edges)
- **system1 +8 dirs** (13 cross-edges)
- **test/smoke +2 dirs** (9 cross-edges)
- **blueprints +14 dirs** (9 cross-edges)
- **system1 +7 dirs · After** (7 cross-edges)
- **system1 +13 dirs** (7 cross-edges)
- **system1 · Snapshot** (7 cross-edges)
- **agent +2 dirs · Put** (4 cross-edges)
- **system1 +2 dirs · GetBool** (3 cross-edges)
- **system1 +3 dirs · ScoreChecks** (3 cross-edges)
- **test/integration +1 dirs** (3 cross-edges)
- **inference +1 dirs** (2 cross-edges)
- **blueprints +1 dirs · Execute** (2 cross-edges)
- **agent +15 dirs** (2 cross-edges)
- **system1 +3 dirs · PlanNextStep** (2 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (2 cross-edges)
- **crafting/craftingtest** (2 cross-edges)
- **system1/plan +1 dirs** (1 cross-edges)
- **agent +1 dirs · TestIntegration_Reflex_CreeperF…** (1 cross-edges)
- **eval** (1 cross-edges)
- **eval +1 dirs** (1 cross-edges)
- **studio +1 dirs** (1 cross-edges)
- **system1 · TestFoodScore_CommonFoods** (1 cross-edges)
- **proto/v1 +1 dirs** (1 cross-edges)
- **system1 · upsertLocked** (1 cross-edges)
- **test/integration · refusingRigs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-178")
explore(operation:"context", task:"understand system1 +10 dirs · int32", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
