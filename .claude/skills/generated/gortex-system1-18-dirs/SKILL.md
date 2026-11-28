---
name: gortex-system1-18-dirs
description: "Work in the system1 +18 dirs area — 5463 symbols across 138 files (72% cohesion)"
---

# system1 +18 dirs

5463 symbols | 138 files | 72% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/frame_pipeline.go`
- `orchestrator-go/internal/agent/frame_pipeline_golden_test.go`
- `orchestrator-go/internal/agent/peer_dialogue.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/strategy.go`
- `orchestrator-go/internal/agent/survey_sync.go`
- `orchestrator-go/internal/agent/survey_sync_test.go`
- `orchestrator-go/internal/blueprints/blueprint_test.go`
- `orchestrator-go/internal/blueprints/fittings.go`
- `orchestrator-go/internal/blueprints/frontier_cabin.go`
- `orchestrator-go/internal/crafting/recipe_graph.go`
- `orchestrator-go/internal/db/civic_registry.go`
- `orchestrator-go/internal/db/models.go`
- `orchestrator-go/internal/db/vector.go`
- `orchestrator-go/internal/db/vector_test.go`
- `orchestrator-go/internal/eval/detectors.go`
- `orchestrator-go/internal/eval/playtest_sim.go`
- `orchestrator-go/internal/eval/playtest_sim_fauna.go`
- `orchestrator-go/internal/eval/synthetic_world.go`
- `orchestrator-go/internal/eval/timewarp.go`
- `orchestrator-go/internal/genetics/genetics_test.go`
- `orchestrator-go/internal/memory/resilient_embedder_test.go`
- `orchestrator-go/internal/playtest/invariants.go`
- `orchestrator-go/internal/playtest/playtest_test.go`
- `orchestrator-go/internal/playtest/runner.go`
- `orchestrator-go/internal/playtest/tracer.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/proto/v1/civquest_test.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping.go`
- `orchestrator-go/internal/roles/tavern/tavern.go`
- `orchestrator-go/internal/roles/tavern/tavern_test.go`
- `orchestrator-go/internal/system1/activity_skills.go`
- `orchestrator-go/internal/system1/bearing.go`
- `orchestrator-go/internal/system1/bed_activity.go`
- `orchestrator-go/internal/system1/bed_claim.go`
- `orchestrator-go/internal/system1/bed_claim_test.go`
- `orchestrator-go/internal/system1/bed_release.go`
- `orchestrator-go/internal/system1/bed_release_test.go`
- `orchestrator-go/internal/system1/blacklist.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/bootstrap_test.go`
- `orchestrator-go/internal/system1/bootstrap_trunk_focus_test.go`
- `orchestrator-go/internal/system1/confidence.go`
- `orchestrator-go/internal/system1/confidence_test.go`
- `orchestrator-go/internal/system1/construction_skill.go`
- `orchestrator-go/internal/system1/danger.go`
- `orchestrator-go/internal/system1/danger_test.go`
- `orchestrator-go/internal/system1/diag.go`
- `orchestrator-go/internal/system1/directive.go`
- `orchestrator-go/internal/system1/directive_activity.go`
- `orchestrator-go/internal/system1/drops.go`
- `orchestrator-go/internal/system1/emergency_activity.go`
- `orchestrator-go/internal/system1/emergency_blockhazard.go`
- `orchestrator-go/internal/system1/emergency_hazards.go`
- `orchestrator-go/internal/system1/evaluator.go`
- `orchestrator-go/internal/system1/expedition_activity.go`
- `orchestrator-go/internal/system1/exploration.go`
- `orchestrator-go/internal/system1/exploration_test.go`
- `orchestrator-go/internal/system1/farming.go`
- `orchestrator-go/internal/system1/felling.go`
- `orchestrator-go/internal/system1/fishing.go`
- `orchestrator-go/internal/system1/flee_commit_test.go`
- `orchestrator-go/internal/system1/foraging.go`
- `orchestrator-go/internal/system1/foraging_test.go`
- `orchestrator-go/internal/system1/fsm_context.go`
- `orchestrator-go/internal/system1/gather_activity.go`
- `orchestrator-go/internal/system1/habit_trails.go`
- `orchestrator-go/internal/system1/habit_trails_test.go`
- `orchestrator-go/internal/system1/htpda/fixtures_test.go`
- `orchestrator-go/internal/system1/kernel_adapter.go`
- `orchestrator-go/internal/system1/needs.go`
- `orchestrator-go/internal/system1/patrol.go`
- `orchestrator-go/internal/system1/patrol_test.go`
- `orchestrator-go/internal/system1/paving.go`
- `orchestrator-go/internal/system1/paving_test.go`
- `orchestrator-go/internal/system1/plan_activity.go`
- `orchestrator-go/internal/system1/plan_activity_test.go`
- `orchestrator-go/internal/system1/plan_memory.go`
- `orchestrator-go/internal/system1/profession.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/refused_breaks.go`
- `orchestrator-go/internal/system1/refused_breaks_test.go`
- `orchestrator-go/internal/system1/replay_emergency_test.go`
- `orchestrator-go/internal/system1/rest_test.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/scouting.go`
- `orchestrator-go/internal/system1/scouting_test.go`
- `orchestrator-go/internal/system1/shelter.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/shelter_bivouac.go`
- `orchestrator-go/internal/system1/shelter_fittings.go`
- `orchestrator-go/internal/system1/shelter_material.go`
- `orchestrator-go/internal/system1/shelter_material_test.go`
- `orchestrator-go/internal/system1/shelter_openings.go`
- `orchestrator-go/internal/system1/shelter_site.go`
- `orchestrator-go/internal/system1/shelter_site_test.go`
- `orchestrator-go/internal/system1/shelter_test.go`
- `orchestrator-go/internal/system1/site_sightings.go`
- `orchestrator-go/internal/system1/skills_test.go`
- `orchestrator-go/internal/system1/sleep_giveup_test.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/spatial_index_test.go`
- `orchestrator-go/internal/system1/spatialmem/spatialmem.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/station_memory.go`
- `orchestrator-go/internal/system1/station_memory_test.go`
- `orchestrator-go/internal/system1/stations.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system1/survey_explorer_test.go`
- `orchestrator-go/internal/system1/task.go`
- `orchestrator-go/internal/system1/task_slot.go`
- `orchestrator-go/internal/system1/task_test.go`
- `orchestrator-go/internal/system1/terrain.go`
- `orchestrator-go/internal/system1/terrain_test.go`
- `orchestrator-go/internal/system1/trapped.go`
- `orchestrator-go/internal/system1/tree_choice.go`
- `orchestrator-go/internal/system1/vertical/vertical.go`
- `orchestrator-go/internal/system1/vertical/vertical_test.go`
- `orchestrator-go/internal/system1/vitals_evaluator.go`
- `orchestrator-go/internal/system1/walk_local.go`
- `orchestrator-go/internal/system1/walk_policy.go`
- `orchestrator-go/internal/system1/watchdog_test.go`
- `orchestrator-go/internal/system1/wool.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/system2/companion_test.go`
- `orchestrator-go/internal/system2/pacer.go`
- `orchestrator-go/internal/system2/sanitizer.go`
- `orchestrator-go/test/integration/cabin_refuge_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`
- `orchestrator-go/test/integration/playtest8_fixes_test.go`
- `orchestrator-go/test/integration/pocket_escape_test.go`
- `orchestrator-go/test/integration/reflex_smoke_test.go`
- `orchestrator-go/test/integration/refused_break_test.go`
- `orchestrator-go/test/integration/terrain_hazard_scenarios_test.go`
- `orchestrator-go/test/smoke/survival_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Abs, Sqrt, Mod, Atan2, Hypot, ... |
| `orchestrator-go/internal/agent/frame_pipeline.go` | intent, worldTick, shouldDeduplicateFleeNav, nav |
| `orchestrator-go/internal/agent/frame_pipeline_golden_test.go` | oz, dx, dx, bearing, forestSectors, ... |
| `orchestrator-go/internal/agent/peer_dialogue.go` | x, z, formatCoords, y |
| `orchestrator-go/internal/agent/runtime.go` | selfPos, Food, bravery, conf, tick, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | pathingFrame, agentDB, closure@3542, clanID, dist0, ... |
| `orchestrator-go/internal/agent/strategy.go` | contemplationHour, h, agentID |
| `orchestrator-go/internal/agent/survey_sync.go` | sec, out, fallbackTick, tick, survey, ... |
| `orchestrator-go/internal/agent/survey_sync_test.go` | dx, forestSectors, bearing, i, bearing, ... |
| `orchestrator-go/internal/blueprints/blueprint_test.go` | posCentered, stop, t, targetVoxel, center, ... |
| `orchestrator-go/internal/blueprints/fittings.go` | index, raw, CabinFittingAt |
| `orchestrator-go/internal/blueprints/frontier_cabin.go` | targetVoxel, normX, hDist, vDist, dirX, ... |
| `orchestrator-go/internal/crafting/recipe_graph.go` | IsEmpty |
| `orchestrator-go/internal/db/civic_registry.go` | sumStone, sumIce, target, RankCollectiveSettlementCandidates, sightings, ... |
| `orchestrator-go/internal/db/models.go` | ElevationDelta, HorizonSector, OriginY, OriginZ, ID, ... |
| `orchestrator-go/internal/db/vector.go` | dot, a, d2, i, d2, ... |
| `orchestrator-go/internal/db/vector_test.go` | testCases, valid, TestCosineSimilarity_NaNAndInf, closure@153, t, ... |
| `orchestrator-go/internal/eval/detectors.go` | routine, fsmState, tick, expectedLegs, isSleeping, ... |
| `orchestrator-go/internal/eval/playtest_sim.go` | closure@996, bodyIn, k, over |
| `orchestrator-go/internal/eval/playtest_sim_fauna.go` | fi, out, out, dist, dr, ... |
| `orchestrator-go/internal/eval/synthetic_world.go` | foodUnits, buildingMaterials, CalculateEconomicSurplusRatio, consumptionDemand, consumptionDemand, ... |
| `orchestrator-go/internal/eval/timewarp.go` | frame, occluded, stepDist, i, oz, ... |
| `orchestrator-go/internal/genetics/genetics_test.go` | t, expectedMean, sum, bf, sum, ... |
| `orchestrator-go/internal/memory/resilient_embedder_test.go` | normSq, t, normSq, emb, v, ... |
| `orchestrator-go/internal/playtest/invariants.go` | agentAABBIntersectsSolid, dist, throwerMatchesPlayer, tick, ShelterLastPlacementY, ... |
| `orchestrator-go/internal/playtest/playtest_test.go` | target48, r, origin, results, campfire, ... |
| `orchestrator-go/internal/playtest/runner.go` | layers, yaw, executeScenarioA_ScoutExploration, ctx, corridorPos, ... |
| `orchestrator-go/internal/playtest/tracer.go` | details, tick, pitch, blockBox, agentID, ... |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | String, sizeCache, Receipt, sizeCache, unknownFields, ... |
| `orchestrator-go/internal/proto/v1/civquest_test.go` | err, data, unmarshaled, intent, err, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping.go` | contract, GenerateDepositIntents, clanShare, visibleBlocks, contract, ... |
| `orchestrator-go/internal/roles/tavern/tavern.go` | tod, IsOffShift, timeOfDay |
| `orchestrator-go/internal/roles/tavern/tavern_test.go` | ctx, t, tc, tests, closure@359, ... |
| `orchestrator-go/internal/system1/activity_skills.go` | ctx, Execute, res |
| `orchestrator-go/internal/system1/bearing.go` | why, wantFreshBearing |
| `orchestrator-go/internal/system1/bed_activity.go` | best, p, best, pos, Breaks, ... |
| `orchestrator-go/internal/system1/bed_claim.go` | frame, pos, p, BedAvailableFor, agentID, ... |
| `orchestrator-go/internal/system1/bed_claim_test.go` | t, o, id, b, t, ... |
| `orchestrator-go/internal/system1/bed_release.go` | due, err, frame, bedDistance, agentID, ... |
| `orchestrator-go/internal/system1/bed_release_test.go` | st, b, TestBedRelease_AbandonedAccessTargetIsNotRetaken, reg, tick, ... |
| `orchestrator-go/internal/system1/blacklist.go` | givenUpLocked, x, pos, x, y, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | stickCount, ok, cobbleCount, state, navIntent, ... |
| `orchestrator-go/internal/system1/bootstrap_test.go` | pos, state, frame, tc, TestBootstrapLightCrafting_ADR029StrictRecipes, ... |
| `orchestrator-go/internal/system1/bootstrap_trunk_focus_test.go` | intent2, t, pos, z, x, ... |
| `orchestrator-go/internal/system1/confidence.go` | aHP, FindBestFoodItem, FleeTarget, slot, HostilesCount, ... |
| `orchestrator-go/internal/system1/confidence_test.go` | att, hasNavigate, BenchmarkEvaluateReflexes, res, res, ... |
| `orchestrator-go/internal/system1/construction_skill.go` | navIntent, unbreakable, targetVoxel, targetWork, item, ... |
| `orchestrator-go/internal/system1/danger.go` | bestAlong, dist, d, at, dist, ... |
| `orchestrator-go/internal/system1/danger_test.go` | t, nav, mem, leg, t, ... |
| `orchestrator-go/internal/system1/diag.go` | d, summary, frame, taskDetails, details, ... |
| `orchestrator-go/internal/system1/directive.go` | raw, pos, anchor, agentID, loc, ... |
| `orchestrator-go/internal/system1/directive_activity.go` | Breaks, ScoutStep, directiveLocal, directiveWaiting, l, ... |
| `orchestrator-go/internal/system1/drops.go` | state, agentID, pos, walkToDrop, frame, ... |
| `orchestrator-go/internal/system1/emergency_activity.go` | ux, escapeTarget, ok, e, dist, ... |
| `orchestrator-go/internal/system1/emergency_blockhazard.go` | agentID, same, f, blockHazardIntent, lastTick, ... |
| `orchestrator-go/internal/system1/emergency_hazards.go` | water, d, hazardWalkIntent, s, f, ... |
| `orchestrator-go/internal/system1/evaluator.go` | lower, upper, denom, WilsonScoreInterval95, k, ... |
| `orchestrator-go/internal/system1/expedition_activity.go` | f, bearing, dist, dist, jitterHash, ... |
| `orchestrator-go/internal/system1/exploration.go` | cfg, h, gearMult, pos, state, ... |
| `orchestrator-go/internal/system1/exploration_test.go` | warmupFrame, intent, TestEvaluateExplorationBackwardCompatibility, t, cfg, ... |
| `orchestrator-go/internal/system1/farming.go` | id, b, n, frame, state, ... |
| `orchestrator-go/internal/system1/felling.go` | ty, tz, frame, pos, frame, ... |
| `orchestrator-go/internal/system1/fishing.go` | hasRod, fl, d, pos, e, ... |
| `orchestrator-go/internal/system1/flee_commit_test.go` | fsm, res, moves, in, nodes, ... |
| `orchestrator-go/internal/system1/foraging.go` | needNewExplore, b, navigateToAnimal, id, bestPrimeDist, ... |
| `orchestrator-go/internal/system1/foraging_test.go` | i, t, TestForaging_HuntsVisiblePassiveFoodAnimals, animals, entityType, ... |
| `orchestrator-go/internal/system1/fsm_context.go` | maxHP, maxHP, IsHealthCritical |
| `orchestrator-go/internal/system1/gather_activity.go` | bestGatherFind, inv, good, inv, full, ... |
| `orchestrator-go/internal/system1/habit_trails.go` | b, coords, err, waypointsJSON, str, ... |
| `orchestrator-go/internal/system1/habit_trails_test.go` | err, TestHabitTrails_JSONSerialization, decoded, original, i, ... |
| `orchestrator-go/internal/system1/htpda/fixtures_test.go` | k, GetFloat, ok, v |
| `orchestrator-go/internal/system1/kernel_adapter.go` | GetInt, noFacts, GetBool, GetString, GetFloat |
| `orchestrator-go/internal/system1/needs.go` | isNight, isThunder, poi, agentPos, hasShelter, ... |
| `orchestrator-go/internal/system1/patrol.go` | newAz, frame, targetZ, origin, EvaluatePatrolDirect, ... |
| `orchestrator-go/internal/system1/patrol_test.go` | TestNonExplorerRotatesAzimuthAfterLegs, intent3, azDiff, target2, target0, ... |
| `orchestrator-go/internal/system1/paving.go` | a, blockID, blockID, s2, agentID, ... |
| `orchestrator-go/internal/system1/paving_test.go` | frame1, origin, frame2, tracker, TestRoadPavingTracker_YOffsetAndDirtPathHeight, ... |
| `orchestrator-go/internal/system1/plan_activity.go` | c, bestScore, frame, bestScore, f, ... |
| `orchestrator-go/internal/system1/plan_activity_test.go` | m, d, h, m, empty, ... |
| `orchestrator-go/internal/system1/plan_memory.go` | h, x, spatialPenalty, weight, f, ... |
| `orchestrator-go/internal/system1/profession.go` | Kind, Pos, RestoreSettlement, settlementLocked, Settlement, ... |
| `orchestrator-go/internal/system1/recover_activity.go` | dy, dirs, closure@669, hasAdjacentObstruction, n, ... |
| `orchestrator-go/internal/system1/refused_breaks.go` | b, pos, pos, pos, breakOrWalk, ... |
| `orchestrator-go/internal/system1/refused_breaks_test.go` | choosers, name, TestChoosersPassOverBlocksThatWillNotBreak, voxel, closure@115, ... |
| `orchestrator-go/internal/system1/replay_emergency_test.go` | z, x, zombieAt, dist, id |
| `orchestrator-go/internal/system1/rest_test.go` | w, closure@35, tc, torch, closure@28, ... |
| `orchestrator-go/internal/system1/runtime_state.go` | SetLastTradeReassessTick, day, minTicks, SetLastIdleContemplationTick, interval, ... |
| `orchestrator-go/internal/system1/scouting.go` | walk, distToTarget, legStep, newTarget, walk, ... |
| `orchestrator-go/internal/system1/scouting_test.go` | state, dist0, arriveFrame0, frame1, arriveFrame1, ... |
| `orchestrator-go/internal/system1/shelter.go` | b, blockID, drawn, nearestLog, ok, ... |
| `orchestrator-go/internal/system1/shelter_activity.go` | pos, clearTreeFocus, shelterRest, inv, prog, ... |
| `orchestrator-go/internal/system1/shelter_bivouac.go` | pos, farFromHomeLocked, st, settled |
| `orchestrator-go/internal/system1/shelter_fittings.go` | pos, pos, working, agentID, pos, ... |
| `orchestrator-go/internal/system1/shelter_material.go` | withinPlacingReach, pos, isWaterAt, approach, dy, ... |
| `orchestrator-go/internal/system1/shelter_material_test.go` | TestShelterApproachWaitsForEachWalk, ok, t, l, far |
| `orchestrator-go/internal/system1/shelter_openings.go` | byCabin, pos, o, t, hasItemID, ... |
| `orchestrator-go/internal/system1/shelter_site.go` | nearBlock, siteCabin, z, x, ok, ... |
| `orchestrator-go/internal/system1/shelter_site_test.go` | t, l, v, v, TestSiteCabin_StartedCabinIsFinishedBeforeAnother, ... |
| `orchestrator-go/internal/system1/shelter_test.go` | state, intent, t, frame, duration, ... |
| `orchestrator-go/internal/system1/site_sightings.go` | IngestLivestock, known, added, added, id, ... |
| `orchestrator-go/internal/system1/skills_test.go` | Execute |
| `orchestrator-go/internal/system1/sleep_giveup_test.go` | st, t, n, night, TestSleep_AttemptsStartOverEachNight |
| `orchestrator-go/internal/system1/spatial_index.go` | selfY, id, py, poi, layer, ... |
| `orchestrator-go/internal/system1/spatial_index_test.go` | i, elapsed, TestSpatialIndex_SubPointOneMillisecondLookup, cases, avgMs, ... |
| `orchestrator-go/internal/system1/spatialmem/spatialmem.go` | decay, now, x, VisitAt, z, ... |
| `orchestrator-go/internal/system1/state.go` | ttlTicks, x, pruneExpiredUnreachableLocked, x, farming, ... |
| `orchestrator-go/internal/system1/station_memory.go` | placeStationLocked, Held, stationsLocked, rememberStations, x, ... |
| `orchestrator-go/internal/system1/station_memory_test.go` | TestBed_DangerHidesOnlyWhatMustBeWalkedTo, t, away, gone, beside, ... |
| `orchestrator-go/internal/system1/stations.go` | b, clear, otherDistSq, bestInReach, frame, ... |
| `orchestrator-go/internal/system1/survey_explorer.go` | bearingToUnitVector, rad, a, bearing, diff, ... |
| `orchestrator-go/internal/system1/survey_explorer_test.go` | report, sectors, y, gotBearing, dz, ... |
| `orchestrator-go/internal/system1/task.go` | apexLog, dy, inReach, frame, reach, ... |
| `orchestrator-go/internal/system1/task_slot.go` | agentID, t, frame, receipt, state, ... |
| `orchestrator-go/internal/system1/task_test.go` | frame, foundBranch2, foundBranch1, interact, b, ... |
| `orchestrator-go/internal/system1/terrain.go` | highCliffs, agentID, targetZ, oppBlock, avgZ, ... |
| `orchestrator-go/internal/system1/terrain_test.go` | t, frame, agentPos, x, z, ... |
| `orchestrator-go/internal/system1/trapped.go` | boxedIn, s, pos, tick, n |
| `orchestrator-go/internal/system1/tree_choice.go` | ok, dz, seen, b, logs, ... |
| `orchestrator-go/internal/system1/vertical/vertical.go` | reach, eyeHeight, ReachableAABB, target, target, ... |
| `orchestrator-go/internal/system1/vertical/vertical_test.go` | TestReachableAABBContract, fx, t, feet, err, ... |
| `orchestrator-go/internal/system1/vitals_evaluator.go` | tod, selfHP, isRanged, eType, isCreeper, ... |
| `orchestrator-go/internal/system1/walk_local.go` | frontierAzimuth, w, orFreshWalk |
| `orchestrator-go/internal/system1/walk_policy.go` | tolerance, b, near, walkArrives, target, ... |
| `orchestrator-go/internal/system1/watchdog_test.go` | t, from, ticks, clearSurvey, tick, ... |
| `orchestrator-go/internal/system1/wool.go` | n, sheepDist, frame, isWoolDrop, bare, ... |
| `orchestrator-go/internal/system2/companion.go` | playerPos, playerName, rel, disposition, newStage, ... |
| `orchestrator-go/internal/system2/companion_test.go` | tests, t, TestComputeBondStage, tc, got |
| `orchestrator-go/internal/system2/pacer.go` | EstimateReadingTokens, text, runes |
| `orchestrator-go/internal/system2/sanitizer.go` | closure@173, SanitizerOption, WithBlockInjections, block |
| `orchestrator-go/test/integration/cabin_refuge_test.go` | dz, dx, inRefuge, p, site |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | civicDB, r, id, pos, key, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | itemID, forests, ib, dt, Stuck, ... |
| `orchestrator-go/test/integration/playtest8_fixes_test.go` | in, within, step, x, z, ... |
| `orchestrator-go/test/integration/pocket_escape_test.go` | tick, secs, secs, z, openSurvey, ... |
| `orchestrator-go/test/integration/reflex_smoke_test.go` | creeperFrame, f, dist, fuse, tick |
| `orchestrator-go/test/integration/refused_break_test.go` | i, rad, openPlains, tick, r |
| `orchestrator-go/test/integration/terrain_hazard_scenarios_test.go` | t, emittedFleeAttack, dx, frameIdx, occluded, ... |
| `orchestrator-go/test/smoke/survival_smoke_test.go` | foodLevel, sim |

## Connected Communities

- **system1 +20 dirs** (174 cross-edges)
- **system1 +10 dirs · int32** (158 cross-edges)
- **system1 +10 dirs · Tick** (150 cross-edges)
- **system1 +14 dirs** (120 cross-edges)
- **system1 +15 dirs** (119 cross-edges)
- **system1 +13 dirs** (86 cross-edges)
- **agent +11 dirs** (75 cross-edges)
- **cmd/cq +34 dirs** (55 cross-edges)
- **blueprints +9 dirs** (46 cross-edges)
- **system1 +8 dirs** (33 cross-edges)
- **system1 +3 dirs · PlanNextStep** (31 cross-edges)
- **db +17 dirs** (30 cross-edges)
- **system1 +5 dirs** (26 cross-edges)
- **system1 +7 dirs · Step** (22 cross-edges)
- **system2 +13 dirs** (21 cross-edges)
- **blueprints +14 dirs** (18 cross-edges)
- **system1 +7 dirs · After** (13 cross-edges)
- **system1 · rf** (10 cross-edges)
- **system1 +1 dirs · releaseFrame** (10 cross-edges)
- **agent +2 dirs · Put** (10 cross-edges)
- **db +2 dirs** (8 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (6 cross-edges)
- **system1 · TestRoadPavingTracker_LRUBounde…** (6 cross-edges)
- **system1 · Intents** (6 cross-edges)
- **system1 · shelterMoveLocked** (5 cross-edges)
- **system1 +2 dirs · commitTrunk** (4 cross-edges)
- **genetics +3 dirs** (4 cross-edges)
- **system1 +3 dirs · ScoreChecks** (4 cross-edges)
- **system1 · Snapshot** (4 cross-edges)
- **system1 +1 dirs · IntentReceipt** (4 cross-edges)
- **system1 +1 dirs · rigStep** (3 cross-edges)
- **system1 · upsertLocked** (3 cross-edges)
- **system1 · findNearestReliableHabitationPOI** (3 cross-edges)
- **system1 · shelterLocal** (3 cross-edges)
- **system1 · Step** (3 cross-edges)
- **blueprints · WoodSubstitute** (3 cross-edges)
- **system1 · TestTaskSubroutine_GenericPhase…** (2 cross-edges)
- **protobuf/reflect +1 dirs** (2 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (2 cross-edges)
- **system1 · TestFoodScore_CommonFoods** (2 cross-edges)
- **system1 · CalculateGearMultiplier** (2 cross-edges)
- **system1 · RecordStepWithNav** (2 cross-edges)
- **system1/plan +1 dirs** (2 cross-edges)
- **agent +15 dirs** (2 cross-edges)
- **system2 · TestCompanionService_Progressio…** (1 cross-edges)
- **system1 +2 dirs · EvaluateCircadianRoutine** (1 cross-edges)
- **test/smoke +2 dirs** (1 cross-edges)
- **system1 · gatherFind** (1 cross-edges)
- **system1 +2 dirs · GetBool** (1 cross-edges)
- **system1 · TestEngagement_HeldVerdictEscal…** (1 cross-edges)
- **test/integration · TestIntegration_Reflex_BlockHaz…** (1 cross-edges)
- **memory +1 dirs · ResilientEmbedder** (1 cross-edges)
- **blueprints · ResolveInSituBlock** (1 cross-edges)
- **system1 · TestResolveAndFormatDayPhase** (1 cross-edges)
- **system1 · isPaveable** (1 cross-edges)
- **. +1 dirs · writesReceiver** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-306")
explore(operation:"context", task:"understand system1 +18 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
