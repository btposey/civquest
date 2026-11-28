---
name: gortex-system1-20-dirs
description: "Work in the system1 +20 dirs area — 1673 symbols across 78 files (59% cohesion)"
---

# system1 +20 dirs

1673 symbols | 78 files | 59% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/cq/agent.go`
- `orchestrator-go/internal/agent/frame_pipeline.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/blueprints/blueprint.go`
- `orchestrator-go/internal/blueprints/blueprint_test.go`
- `orchestrator-go/internal/blueprints/bom.go`
- `orchestrator-go/internal/blueprints/bom_test.go`
- `orchestrator-go/internal/blueprints/library_test.go`
- `orchestrator-go/internal/blueprints/prompt.go`
- `orchestrator-go/internal/blueprints/prompt_test.go`
- `orchestrator-go/internal/blueprints/quadrant.go`
- `orchestrator-go/internal/blueprints/quadrant_test.go`
- `orchestrator-go/internal/blueprints/taxonomy.go`
- `orchestrator-go/internal/crafting/derivation.go`
- `orchestrator-go/internal/crafting/recipe_graph.go`
- `orchestrator-go/internal/db/agent_db.go`
- `orchestrator-go/internal/db/agent_db_test.go`
- `orchestrator-go/internal/db/models.go`
- `orchestrator-go/internal/db/rumors.go`
- `orchestrator-go/internal/db/rumors_test.go`
- `orchestrator-go/internal/db/vector.go`
- `orchestrator-go/internal/db/vector_test.go`
- `orchestrator-go/internal/domain/detector_test.go`
- `orchestrator-go/internal/eval/detectors.go`
- `orchestrator-go/internal/eval/playtest_sim_air.go`
- `orchestrator-go/internal/eval/synthetic_world_test.go`
- `orchestrator-go/internal/eval/timewarp_test.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/inference/gateway.go`
- `orchestrator-go/internal/launcher/launcher.go`
- `orchestrator-go/internal/launcher/launcher_test.go`
- `orchestrator-go/internal/memory/pipeline.go`
- `orchestrator-go/internal/memory/pipeline_test.go`
- `orchestrator-go/internal/memory/resilient_embedder.go`
- `orchestrator-go/internal/playtest/invariants.go`
- `orchestrator-go/internal/playtest/tracer.go`
- `orchestrator-go/internal/roles/agrarian/recipes.go`
- `orchestrator-go/internal/roles/agrarian/recipes_test.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping_test.go`
- `orchestrator-go/internal/roles/caravan/caravan.go`
- `orchestrator-go/internal/roles/caravan/caravan_test.go`
- `orchestrator-go/internal/roles/tavern/tavern_test.go`
- `orchestrator-go/internal/system1/blueprint_evaluator.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/confidence_test.go`
- `orchestrator-go/internal/system1/construction_activity.go`
- `orchestrator-go/internal/system1/evaluator.go`
- `orchestrator-go/internal/system1/habit_trails.go`
- `orchestrator-go/internal/system1/habit_trails_test.go`
- `orchestrator-go/internal/system1/htpda/kernel.go`
- `orchestrator-go/internal/system1/htpda/property_test.go`
- `orchestrator-go/internal/system1/navigation_evaluator.go`
- `orchestrator-go/internal/system1/needs_test.go`
- `orchestrator-go/internal/system1/playtest_events.go`
- `orchestrator-go/internal/system1/playtest_events_test.go`
- `orchestrator-go/internal/system1/replay_test.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/shelter_test.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/spatial_index_test.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/task_test.go`
- `orchestrator-go/internal/system1/tree_choice.go`
- `orchestrator-go/internal/system1/vertical/vertical.go`
- `orchestrator-go/internal/system1/vertical/vertical_test.go`
- `orchestrator-go/internal/system2/chronicler.go`
- `orchestrator-go/internal/system2/chronicler_test.go`
- `orchestrator-go/internal/system2/client.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/contemplation_test.go`
- `orchestrator-go/internal/system2/pacer_test.go`
- `orchestrator-go/internal/system2/sanitizer_test.go`
- `orchestrator-go/test/integration/cabin_refuge_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`
- `orchestrator-go/test/integration/refused_break_test.go`
- `orchestrator-go/test/integration/shelter_body_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Valid, copy, Fields, New64a, Float32frombits, ... |
| `orchestrator-go/cmd/cq/agent.go` | lines, follow, cmd, count, cmd, ... |
| `orchestrator-go/internal/agent/frame_pipeline.go` | frame, updatedPOIs, currentY, herds, si, ... |
| `orchestrator-go/internal/agent/runtime.go` | err, corridor, parts, closure@2899, pois, ... |
| `orchestrator-go/internal/blueprints/blueprint.go` | id, r, isValidID, i |
| `orchestrator-go/internal/blueprints/blueprint_test.go` | bp, jsonPath, yamlPath, t, err, ... |
| `orchestrator-go/internal/blueprints/bom.go` | bounties, quotaID, ProjectID, AssignedAgentID, sortedItems, ... |
| `orchestrator-go/internal/blueprints/bom_test.go` | q, projectID, TestBOM_QuotasAndPrestigeBounties, settlers, quotas, ... |
| `orchestrator-go/internal/blueprints/library_test.go` | expectedStarters, bp, i, err, all, ... |
| `orchestrator-go/internal/blueprints/prompt.go` | layers, yVal, numStr, parsedLayers, inPaletteSection, ... |
| `orchestrator-go/internal/blueprints/prompt_test.go` | err, palette, t, err, formatted, ... |
| `orchestrator-go/internal/blueprints/quadrant.go` | intents, GenerateScaffoldingPlan, pos, i, vm, ... |
| `orchestrator-go/internal/blueprints/quadrant_test.go` | t, TestQuadrant_ScaffoldingBottomUpAndRemovalTopDown, closure@324, closure@395, closure@313 |
| `orchestrator-go/internal/blueprints/taxonomy.go` | v, KnownTaxonomyMap, copied, result, k |
| `orchestrator-go/internal/crafting/derivation.go` | queue, result, closure@156, Reachable, queue, ... |
| `orchestrator-go/internal/crafting/recipe_graph.go` | s, targetItemID, accepted, slots, dup, ... |
| `orchestrator-go/internal/db/agent_db.go` | toPOIID, args, ids, isPaved, isPaved, ... |
| `orchestrator-go/internal/db/agent_db_test.go` | fromHome, err, err, t, err, ... |
| `orchestrator-go/internal/db/models.go` | TrailCorridor, TotalDistance, ToPOIID, TraverseCount, WaypointsJSON, ... |
| `orchestrator-go/internal/db/rumors.go` | rumorID, err, query, ctx, GetRumor, ... |
| `orchestrator-go/internal/db/rumors_test.go` | err, err, refetchedBee, ctx, undiffusedForBlacksmith, ... |
| `orchestrator-go/internal/db/vector.go` | n2, n1, n1, n0, BytesToFloat32Slice, ... |
| `orchestrator-go/internal/db/vector_test.go` | closure@26, t, closure@11, TestVectorSerialization, closure@20 |
| `orchestrator-go/internal/domain/detector_test.go` | tmpDir, TestDetectTopology_Empty, r, topology, err, ... |
| `orchestrator-go/internal/eval/detectors.go` | observedLegs, ExpectedLegs, ObservedLegs, obs, violations, ... |
| `orchestrator-go/internal/eval/playtest_sim_air.go` | n, Pop, old |
| `orchestrator-go/internal/eval/synthetic_world_test.go` | t, sim, err, page, i, ... |
| `orchestrator-go/internal/eval/timewarp_test.go` | sim, TestTimeWarp_Scenario2_ExplorerFrontierAdvancement, t, err, tmpDir, ... |
| `orchestrator-go/internal/governor/reproduction.go` | i, parentA, parentB, candidate, namePool, ... |
| `orchestrator-go/internal/inference/gateway.go` | old, Pop, n, w |
| `orchestrator-go/internal/launcher/launcher.go` | OnMaxRetries, CheckDeath, DefaultWatchdogConfig, WatchdogConfig, CrashBackoffs, ... |
| `orchestrator-go/internal/launcher/launcher_test.go` | t, TestDefaultWatchdogConfig, cfg |
| `orchestrator-go/internal/memory/pipeline.go` | limit, m, trimmedQuery, limit, queryEmbedding, ... |
| `orchestrator-go/internal/memory/pipeline_test.go` | mem, embedder, t, cleanup, normSq, ... |
| `orchestrator-go/internal/memory/resilient_embedder.go` | i, i, vec, closure@57, text, ... |
| `orchestrator-go/internal/playtest/invariants.go` | Status, StartTick, gratitudeStatus, InvariantResult, gratitudePassed, ... |
| `orchestrator-go/internal/playtest/tracer.go` | AgentID, Category, cp, Events, Summary, ... |
| `orchestrator-go/internal/roles/agrarian/recipes.go` | CraftingPlanStep, dfs, in, node, To, ... |
| `orchestrator-go/internal/roles/agrarian/recipes_test.go` | err, expectedStations, dag, r2, available, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping_test.go` | harvested, playerShare, TestCalculate5050YieldSplit, clanShare, t |
| `orchestrator-go/internal/roles/caravan/caravan.go` | goods, Cargo, DepartureTick, TargetClanID, i, ... |
| `orchestrator-go/internal/roles/caravan/caravan_test.go` | loadCount, ctx, packBeasts, it, caravanIntent, ... |
| `orchestrator-go/internal/roles/tavern/tavern_test.go` | node2, dbB, err, node3, err, ... |
| `orchestrator-go/internal/system1/blueprint_evaluator.go` | bps, err, getLibraryBlueprints, bp, bps, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | occupied, tracker, pos, state, originID, ... |
| `orchestrator-go/internal/system1/confidence_test.go` | frameStarving, res, TestEvaluateReflexes_StarvationAndPassiveDamageIgnored, resNamed, t, ... |
| `orchestrator-go/internal/system1/construction_activity.go` | current, w, quads |
| `orchestrator-go/internal/system1/evaluator.go` | varianceSum, sorted, sumScore, report, samples, ... |
| `orchestrator-go/internal/system1/habit_trails.go` | isPaved, maxDist, SimplifyWaypointsRDP, waypoints, proj, ... |
| `orchestrator-go/internal/system1/habit_trails_test.go` | ok, si2, found, corridor2, tracker, ... |
| `orchestrator-go/internal/system1/htpda/kernel.go` | DepthInStep |
| `orchestrator-go/internal/system1/htpda/property_test.go` | pickFrame, p, closure@154, randomEvent, rng, ... |
| `orchestrator-go/internal/system1/navigation_evaluator.go` | waypointIndex, waypointCount, graph, evaluatePatrolFacts, patrolActive, ... |
| `orchestrator-go/internal/system1/needs_test.go` | frame, TestEvaluateBiologicalNeeds_PrioritizesEatingOverSleeping, t, state, intents, ... |
| `orchestrator-go/internal/system1/playtest_events.go` | frames, d, stage, NavReason, routine |
| `orchestrator-go/internal/system1/playtest_events_test.go` | TestNavReasonNilSafe, t, fsm |
| `orchestrator-go/internal/system1/replay_test.go` | closure@362, TestReplay_Scenarios, sc, scs, seen, ... |
| `orchestrator-go/internal/system1/runtime_state.go` | items, MaxDurability, nodes, SetCachedInventory, c, ... |
| `orchestrator-go/internal/system1/shelter_test.go` | intents, i, first, TestFrontierCabinIntents_Offset, t, ... |
| `orchestrator-go/internal/system1/spatial_index.go` | prunedIDs, maxDistSq, toPOIID, elevationLayer, c, ... |
| `orchestrator-go/internal/system1/spatial_index_test.go` | queryPos, ok, portal, frame3, TestSpatialIndex_VerifyCloseRangePOIs, ... |
| `orchestrator-go/internal/system1/state.go` | i, p, GetPatrolWaypointIndex, GetPatrolWaypoints, out |
| `orchestrator-go/internal/system1/task_test.go` | frame, y, total, b, TestScanTreeClusterLogs_NineLogTrunkReachFromGround, ... |
| `orchestrator-go/internal/system1/tree_choice.go` | distSq, preferredTrunks, logs, large, treeTrunk, ... |
| `orchestrator-go/internal/system1/vertical/vertical.go` | Placements |
| `orchestrator-go/internal/system1/vertical/vertical_test.go` | TestTrunkHeights, h, i, closure@74, d, ... |
| `orchestrator-go/internal/system2/chronicler.go` | pIdx, prose, currentLine, currentLine, currentCharCount, ... |
| `orchestrator-go/internal/system2/chronicler_test.go` | t, closure@99, closure@37, closure@123, closure@58, ... |
| `orchestrator-go/internal/system2/client.go` | newlineIdx, escaped, close, findBalancedJSON, candArr, ... |
| `orchestrator-go/internal/system2/contemplation.go` | MaxHealth, PersonalVitals, Position, Health, FoodLevel |
| `orchestrator-go/internal/system2/contemplation_test.go` | ctx, prof, err, t, ledger, ... |
| `orchestrator-go/internal/system2/pacer_test.go` | twoSentences, reply, sched2, TestComputePacedSchedule_ConciseSingleUtterance, t, ... |
| `orchestrator-go/internal/system2/sanitizer_test.go` | sanitizer, TestSanitizeInput_WhitespaceAndLengthCap, got, raw, t |
| `orchestrator-go/test/integration/cabin_refuge_test.go` | name, from, t, TestCabin_NightIsSpentInsideBehindTheShutDoor, closure@24 |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | ci, batch, submitBatch, isPocketCraftOnlyBatchSim, reason, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | QueuedDepth, Y, surveyEmitRecord, InFlight, Z, ... |
| `orchestrator-go/test/integration/refused_break_test.go` | tc, worst, TestSandbox2_NoActivityRepeatsARefusedBreak, first, worstSpan, ... |
| `orchestrator-go/test/integration/shelter_body_test.go` | closure@58, asks, st, s, closure@63, ... |

## Connected Communities

- **db +17 dirs** (115 cross-edges)
- **blueprints +9 dirs** (92 cross-edges)
- **system1 +15 dirs** (86 cross-edges)
- **cmd/cq +34 dirs** (84 cross-edges)
- **system1 +18 dirs** (66 cross-edges)
- **system1 +10 dirs · int32** (45 cross-edges)
- **system1 +13 dirs** (42 cross-edges)
- **system1 +14 dirs** (36 cross-edges)
- **system1 +8 dirs** (30 cross-edges)
- **system1 +10 dirs · Tick** (24 cross-edges)
- **blueprints +14 dirs** (15 cross-edges)
- **agent +11 dirs** (9 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (5 cross-edges)
- **system2 +13 dirs** (5 cross-edges)
- **memory · TestPipeline_ThreadSafeSettersA…** (5 cross-edges)
- **system1 +7 dirs · After** (5 cross-edges)
- **system1 +5 dirs** (4 cross-edges)
- **system1 +3 dirs · PlanNextStep** (3 cross-edges)
- **system1 · TestSpatialIndex_DecayPOIReliab…** (2 cross-edges)
- **test/integration · refusingRigs** (2 cross-edges)
- **system1 · upsertLocked** (2 cross-edges)
- **blueprints · ComputeExcavation** (2 cross-edges)
- **roles/caravan · TestFullExpeditionLifecycle_Nav…** (2 cross-edges)
- **system1 · rf** (2 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (1 cross-edges)
- **system1 +7 dirs · Step** (1 cross-edges)
- **. +1 dirs · writesReceiver** (1 cross-edges)
- **system1 +2 dirs · TestBreakRecord_CountsOnlyItsOw…** (1 cross-edges)
- **system2 · NewChatSanitizer** (1 cross-edges)
- **system1 +1 dirs · TestSmoke_ColonizePicksNewSite** (1 cross-edges)
- **memory · FormatPromptContext** (1 cross-edges)
- **system1 +1 dirs · rigStep** (1 cross-edges)
- **system1/htpda +3 dirs** (1 cross-edges)
- **system1 +2 dirs · EvaluateCircadianRoutine** (1 cross-edges)
- **system1 +3 dirs · ScoreChecks** (1 cross-edges)
- **system1 · EvaluateHunger** (1 cross-edges)
- **crafting · buildIndex** (1 cross-edges)
- **db · TestDiplomacyDB_AffinityTransit…** (1 cross-edges)
- **agent +1 dirs · isDirectlyAddressed** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-318")
explore(operation:"context", task:"understand system1 +20 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
