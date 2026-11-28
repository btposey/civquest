---
name: gortex-system1-10-dirs-tick
description: "Work in the system1 +10 dirs · Tick area — 2937 symbols across 119 files (74% cohesion)"
---

# system1 +10 dirs · Tick

2937 symbols | 119 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/survey_origin.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping_test.go`
- `orchestrator-go/internal/system1/activity_gates.go`
- `orchestrator-go/internal/system1/activity_managed_test.go`
- `orchestrator-go/internal/system1/activity_skills.go`
- `orchestrator-go/internal/system1/activity_test.go`
- `orchestrator-go/internal/system1/armory.go`
- `orchestrator-go/internal/system1/armory_test.go`
- `orchestrator-go/internal/system1/bearing.go`
- `orchestrator-go/internal/system1/bed_activity.go`
- `orchestrator-go/internal/system1/bed_claim_test.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/bootstrap_activity.go`
- `orchestrator-go/internal/system1/bootstrap_skills_test.go`
- `orchestrator-go/internal/system1/bootstrap_test.go`
- `orchestrator-go/internal/system1/climb_out.go`
- `orchestrator-go/internal/system1/construction_activity.go`
- `orchestrator-go/internal/system1/construction_skill_test.go`
- `orchestrator-go/internal/system1/danger.go`
- `orchestrator-go/internal/system1/danger_test.go`
- `orchestrator-go/internal/system1/diag.go`
- `orchestrator-go/internal/system1/directive.go`
- `orchestrator-go/internal/system1/directive_activity.go`
- `orchestrator-go/internal/system1/directive_test.go`
- `orchestrator-go/internal/system1/emergency_activity.go`
- `orchestrator-go/internal/system1/emergency_activity_test.go`
- `orchestrator-go/internal/system1/emergency_blockhazard.go`
- `orchestrator-go/internal/system1/emergency_blockhazard_test.go`
- `orchestrator-go/internal/system1/emergency_hazards.go`
- `orchestrator-go/internal/system1/emergency_hold_test.go`
- `orchestrator-go/internal/system1/expedition_activity.go`
- `orchestrator-go/internal/system1/expedition_activity_test.go`
- `orchestrator-go/internal/system1/expedition_settled_test.go`
- `orchestrator-go/internal/system1/exploration.go`
- `orchestrator-go/internal/system1/exploration_activity.go`
- `orchestrator-go/internal/system1/facts.go`
- `orchestrator-go/internal/system1/fishing_test.go`
- `orchestrator-go/internal/system1/flee_commit_test.go`
- `orchestrator-go/internal/system1/foraging.go`
- `orchestrator-go/internal/system1/foraging_activity.go`
- `orchestrator-go/internal/system1/foraging_stacked_test.go`
- `orchestrator-go/internal/system1/foraging_test.go`
- `orchestrator-go/internal/system1/fsm.go`
- `orchestrator-go/internal/system1/fsm_context.go`
- `orchestrator-go/internal/system1/fsm_test.go`
- `orchestrator-go/internal/system1/gather_felling_test.go`
- `orchestrator-go/internal/system1/goal_activity.go`
- `orchestrator-go/internal/system1/habit_trails.go`
- `orchestrator-go/internal/system1/habit_trails_test.go`
- `orchestrator-go/internal/system1/hfsm_test.go`
- `orchestrator-go/internal/system1/htpda/fixtures_test.go`
- `orchestrator-go/internal/system1/htpda/property_test.go`
- `orchestrator-go/internal/system1/init.go`
- `orchestrator-go/internal/system1/inline_task_test.go`
- `orchestrator-go/internal/system1/kernel_adapter.go`
- `orchestrator-go/internal/system1/light_washed_away_test.go`
- `orchestrator-go/internal/system1/loop_retry_test.go`
- `orchestrator-go/internal/system1/needs_test.go`
- `orchestrator-go/internal/system1/patrol_test.go`
- `orchestrator-go/internal/system1/plan_activity.go`
- `orchestrator-go/internal/system1/plan_memory.go`
- `orchestrator-go/internal/system1/playtest_events.go`
- `orchestrator-go/internal/system1/profession.go`
- `orchestrator-go/internal/system1/profession_test.go`
- `orchestrator-go/internal/system1/progress.go`
- `orchestrator-go/internal/system1/recipe_graph_state.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/recover_activity_test.go`
- `orchestrator-go/internal/system1/recovered_behaviours_test.go`
- `orchestrator-go/internal/system1/refused_breaks.go`
- `orchestrator-go/internal/system1/replay_plan_test.go`
- `orchestrator-go/internal/system1/replay_test.go`
- `orchestrator-go/internal/system1/rest.go`
- `orchestrator-go/internal/system1/rest_test.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/scheduler.go`
- `orchestrator-go/internal/system1/scheduler_test.go`
- `orchestrator-go/internal/system1/scouting_test.go`
- `orchestrator-go/internal/system1/shape_meter.go`
- `orchestrator-go/internal/system1/shelter.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/shelter_activity_test.go`
- `orchestrator-go/internal/system1/shelter_light_test.go`
- `orchestrator-go/internal/system1/shelter_test.go`
- `orchestrator-go/internal/system1/skills.go`
- `orchestrator-go/internal/system1/skills_test.go`
- `orchestrator-go/internal/system1/sleep_giveup_test.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/stage_skills.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/state_view.go`
- `orchestrator-go/internal/system1/station_memory_test.go`
- `orchestrator-go/internal/system1/strategy.go`
- `orchestrator-go/internal/system1/strategy_fsm.go`
- `orchestrator-go/internal/system1/strategy_test.go`
- `orchestrator-go/internal/system1/survey_bounded_test.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system1/task.go`
- `orchestrator-go/internal/system1/task_activity.go`
- `orchestrator-go/internal/system1/task_rig_test.go`
- `orchestrator-go/internal/system1/terrain_test.go`
- `orchestrator-go/internal/system1/tool_requirements_test.go`
- `orchestrator-go/internal/system1/trapped.go`
- `orchestrator-go/internal/system1/trapped_test.go`
- `orchestrator-go/internal/system1/walk_chooser_test.go`
- `orchestrator-go/internal/system1/walk_guard_test.go`
- `orchestrator-go/internal/system1/walk_policy.go`
- `orchestrator-go/internal/system1/watchdog.go`
- `orchestrator-go/internal/system1/watchdog/watchdog.go`
- `orchestrator-go/internal/system1/watchdog/watchdogtest/watchdogtest.go`
- `orchestrator-go/internal/system1/watchdog_test.go`
- `orchestrator-go/internal/system1/work_backoff_test.go`
- `orchestrator-go/internal/xdg/config.go`
- `orchestrator-go/internal/xdg/config_test.go`
- `orchestrator-go/test/integration/refused_break_test.go`
- `orchestrator-go/test/smoke/wool_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | SetOutput, uint64 |
| `orchestrator-go/internal/agent/runtime.go` | lt, st, Goals, gh, identity, ... |
| `orchestrator-go/internal/agent/survey_origin.go` | s, frame, surveyFromFeet |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | GetHealth, GetMode, GetToAir, GetIsOnFire, GetAction, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping_test.go` | visibleBlocks, t, TestPlanDailyHarvestRoutine, intents, replantIntent, ... |
| `orchestrator-go/internal/system1/activity_gates.go` | routine, isBootstrapWindowOpen, isColonizeNightShelterGated, ctx, routine, ... |
| `orchestrator-go/internal/system1/activity_managed_test.go` | t, fedFrame, closure@129, logs, inv, ... |
| `orchestrator-go/internal/system1/activity_skills.go` | facts, Preconditions |
| `orchestrator-go/internal/system1/activity_test.go` | task0, i, task1, id0, tl, ... |
| `orchestrator-go/internal/system1/armory.go` | recipeToCraft, needsArrows, canCraftStoneSword, recipeToCraft, cfg, ... |
| `orchestrator-go/internal/system1/armory_test.go` | state, TestEvaluateArmoryMaintenance_CraftingTableInteraction, state, intent1, frameNearby, ... |
| `orchestrator-go/internal/system1/bearing.go` | takesFreshBearing, nav, withheld, kind, w, ... |
| `orchestrator-go/internal/system1/bed_activity.go` | bl, intents, tick, intents, in, ... |
| `orchestrator-go/internal/system1/bed_claim_test.go` | TestBedClaim_LegacyNoRegistryBedSuppressesShelter, id, tickNight, fsm, fsm, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | pos, HasSurvivalKit, walk, cfg, inv, ... |
| `orchestrator-go/internal/system1/bootstrap_activity.go` | stage, routine, isBootstrapActivityEligible, ctx |
| `orchestrator-go/internal/system1/bootstrap_skills_test.go` | t, frame, ctx, state, TestFSMIntegration_BootstrapAndShelterSkills, ... |
| `orchestrator-go/internal/system1/bootstrap_test.go` | expectedSequence, TestCraftingTableStoneUpgrade, state, poiID, dugoutPOIID, ... |
| `orchestrator-go/internal/system1/climb_out.go` | pockets, climbMemory |
| `orchestrator-go/internal/system1/construction_activity.go` | progress |
| `orchestrator-go/internal/system1/construction_skill_test.go` | digIntents, nearFrame, err, civicDB, dig, ... |
| `orchestrator-go/internal/system1/danger.go` | out, out, Dangers, tick, d |
| `orchestrator-go/internal/system1/danger_test.go` | t, t, t, st, got, ... |
| `orchestrator-go/internal/system1/diag.go` | frame, bodyDetails, d, tick, notes, ... |
| `orchestrator-go/internal/system1/directive.go` | agentID, agentID, agentID, state, EvaluateStrategicDirective, ... |
| `orchestrator-go/internal/system1/directive_activity.go` | frame, routine, routine, routine, ctx, ... |
| `orchestrator-go/internal/system1/directive_test.go` | resSetNav, TestAgentFSM_ExecutesDirectiveInBootstrapAndSettlement, TestEvaluateGoals_PreservesSystem2DirectiveGoalAndYieldsToEmergencies, state, agentID, ... |
| `orchestrator-go/internal/system1/emergency_activity.go` | LastFleeTarget, LastHostileTick, resolved, LastDamageTick, out, ... |
| `orchestrator-go/internal/system1/emergency_activity_test.go` | el, fsm, t, el, ctx, ... |
| `orchestrator-go/internal/system1/emergency_blockhazard.go` | blockHazardKind |
| `orchestrator-go/internal/system1/emergency_blockhazard_test.go` | away, TestBlockHazardDamageIsNotCombat, f, ctx, ins, ... |
| `orchestrator-go/internal/system1/emergency_hazards.go` | eye, b, ctx, tick, reachableAirBlocker, ... |
| `orchestrator-go/internal/system1/emergency_hold_test.go` | ctx, near, el, closure@62, el, ... |
| `orchestrator-go/internal/system1/expedition_activity.go` | ctx, SurveyBackoffUntil, setActivityKinds, f, kinds, ... |
| `orchestrator-go/internal/system1/expedition_activity_test.go` | x, closure@338, z, report, st, ... |
| `orchestrator-go/internal/system1/expedition_settled_test.go` | TestExpedition_SettledAgentDoesNotStartAndFinishEveryTick, pushes, closure@15, tick, t, ... |
| `orchestrator-go/internal/system1/exploration.go` | immediate, immediate, longTerm, e, closure@337, ... |
| `orchestrator-go/internal/system1/exploration_activity.go` | ctx, stage, isExplorationActivityEligible, routine |
| `orchestrator-go/internal/system1/facts.go` | Freeze |
| `orchestrator-go/internal/system1/fishing_test.go` | step, TestEvaluateFishingUtilityAndLineState, tick, in, closure@48, ... |
| `orchestrator-go/internal/system1/flee_commit_test.go` | targets, tick, res, frame, at, ... |
| `orchestrator-go/internal/system1/foraging.go` | g, state, NewForagingSkill, state, setForagingGoal, ... |
| `orchestrator-go/internal/system1/foraging_activity.go` | directiveForcesForaging, stage, Init, eligible, routine, ... |
| `orchestrator-go/internal/system1/foraging_stacked_test.go` | idle, fsm, walking, t, i, ... |
| `orchestrator-go/internal/system1/foraging_test.go` | stateB, BenchmarkForagingSkill_Sub5ms, b, fsm, state, ... |
| `orchestrator-go/internal/system1/fsm.go` | stageTransitioned, reg, activeProgress, Band, prevR, ... |
| `orchestrator-go/internal/system1/fsm_context.go` | exists, h, BlockHazard, ctx, lastHarvest, ... |
| `orchestrator-go/internal/system1/fsm_test.go` | ctx, state, res0, resTavern, fsm, ... |
| `orchestrator-go/internal/system1/gather_felling_test.go` | got, ok, TestGather_FellingThatEndsAtOnceIsNotRestarted, fsm, tl, ... |
| `orchestrator-go/internal/system1/goal_activity.go` | activities |
| `orchestrator-go/internal/system1/habit_trails.go` | intent, UpdateNavigation, CurrentWaypointIndex, currWP, intent, ... |
| `orchestrator-go/internal/system1/habit_trails_test.go` | jsonStr, advanced, w2, corridor, next, ... |
| `orchestrator-go/internal/system1/hfsm_test.go` | state, TestTwoTierHFSM_CivicPatrolRoutine, foundCraft, wg, fsm, ... |
| `orchestrator-go/internal/system1/htpda/fixtures_test.go` | intent, tag |
| `orchestrator-go/internal/system1/htpda/property_test.go` | mix, h, h, xs, h, ... |
| `orchestrator-go/internal/system1/init.go` | NewDefaultEngineRegistry, reg |
| `orchestrator-go/internal/system1/inline_task_test.go` | kinds, fsm, res, ks, fsm, ... |
| `orchestrator-go/internal/system1/kernel_adapter.go` | ctx, n, out, i, DrainRecoverGiveUps, ... |
| `orchestrator-go/internal/system1/light_washed_away_test.go` | ib, fsm, inv, inv, fsm, ... |
| `orchestrator-go/internal/system1/loop_retry_test.go` | st, closure@59, lw, c, fsm, ... |
| `orchestrator-go/internal/system1/needs_test.go` | closure@353, closure@225, TestEvaluateSleep_BedFSM, closure@265, f, ... |
| `orchestrator-go/internal/system1/patrol_test.go` | TestEvaluatePatrolDirect, dist, t, state, intent, ... |
| `orchestrator-go/internal/system1/plan_activity.go` | st |
| `orchestrator-go/internal/system1/plan_memory.go` | ActivityDepth |
| `orchestrator-go/internal/system1/playtest_events.go` | f, k, d, emitVitalsLocked, cat, ... |
| `orchestrator-go/internal/system1/profession.go` | EffectiveIdentity, want, want, settled, st, ... |
| `orchestrator-go/internal/system1/profession_test.go` | got, run, prof, t, got, ... |
| `orchestrator-go/internal/system1/progress.go` | askedAction, breaks, what, frame, asked, ... |
| `orchestrator-go/internal/system1/recipe_graph_state.go` | SetRecipeGraph, graph |
| `orchestrator-go/internal/system1/recover_activity.go` | RecoverCause, String |
| `orchestrator-go/internal/system1/recover_activity_test.go` | opts, f, world, tick, cfg |
| `orchestrator-go/internal/system1/recovered_behaviours_test.go` | sleepFSM, tick, fsm, a, k, ... |
| `orchestrator-go/internal/system1/refused_breaks.go` | sent, b, in, intents |
| `orchestrator-go/internal/system1/replay_plan_test.go` | st, planGraph |
| `orchestrator-go/internal/system1/replay_test.go` | rec, i, lastEmitFrame, f, fsm, ... |
| `orchestrator-go/internal/system1/rest.go` | restOf, r, ok, ok, top, ... |
| `orchestrator-go/internal/system1/rest_test.go` | t, name, lit, TestShelterRest_UndeclaredQuietIsStillReported, closure@54 |
| `orchestrator-go/internal/system1/runtime_state.go` | LatestWorldTick, LastActivePos, ClearActiveActivityKind, RuntimeIdleTracking, LastContemplatedDay, ... |
| `orchestrator-go/internal/system1/scheduler.go` | state, shelterOrBedSatisfied, gateBootstrapCircadianRoutine, isStateShelterOrBedSatisfied, routine, ... |
| `orchestrator-go/internal/system1/scheduler_test.go` | agentCfg, tests, TestEvaluateUtility_TimeBrackets, t, tt, ... |
| `orchestrator-go/internal/system1/scouting_test.go` | state, duration, t, pos, TestEvaluateScoutingDirect, ... |
| `orchestrator-go/internal/system1/shape_meter.go` | walkGivenUp |
| `orchestrator-go/internal/system1/shelter.go` | agentID, navState, frame, cfg, prog, ... |
| `orchestrator-go/internal/system1/shelter_activity.go` | hasShelterWorkOrMaterials, kind, ctx, inv, ctx, ... |
| `orchestrator-go/internal/system1/shelter_activity_test.go` | l1, f, id1, l, cfg, ... |
| `orchestrator-go/internal/system1/shelter_light_test.go` | t, cells, total, fsm, inv, ... |
| `orchestrator-go/internal/system1/shelter_test.go` | cfg, t, state, TestEvaluateShelterGoals_AntiTetherAndSpatialIndexLogFallback, state, ... |
| `orchestrator-go/internal/system1/skills.go` | newEvaluatorContext, ec, ctx |
| `orchestrator-go/internal/system1/skills_test.go` | TestEngineRegistry_AndAgentFSMWithRegistry_ParallelIsolation, closure@443, t, closure@484, closure@388, ... |
| `orchestrator-go/internal/system1/sleep_giveup_test.go` | st, f, t, in, tries, ... |
| `orchestrator-go/internal/system1/spatial_index.go` | z, x, poi, y, category, ... |
| `orchestrator-go/internal/system1/stage_skills.go` | evalCtx, reg, ensureFSMFacts, ctx |
| `orchestrator-go/internal/system1/state.go` | MarkDirectiveRescue, GetLastCraftTick, action, Routine, establishing, ... |
| `orchestrator-go/internal/system1/state_view.go` | StateView |
| `orchestrator-go/internal/system1/station_memory_test.go` | st, ask, closure@58, closure@53, closure@68, ... |
| `orchestrator-go/internal/system1/strategy.go` | rhythm, strategy, routine |
| `orchestrator-go/internal/system1/strategy_fsm.go` | ok, ctx, change, advanceStrategy, sink |
| `orchestrator-go/internal/system1/strategy_test.go` | changes, t, frame, tick, want, ... |
| `orchestrator-go/internal/system1/survey_bounded_test.go` | nav, scoutDirectiveFSM, k, nav, res, ... |
| `orchestrator-go/internal/system1/survey_explorer.go` | defaultBlockID, accessY, tick, IngestHorizonSurveyReport, SetClanSize, ... |
| `orchestrator-go/internal/system1/task.go` | TaskPhase |
| `orchestrator-go/internal/system1/task_activity.go` | eligible, routine, ctx, stage, lw |
| `orchestrator-go/internal/system1/task_rig_test.go` | fsmTask, fsm, state, treeOf, w, ... |
| `orchestrator-go/internal/system1/terrain_test.go` | intent, state, nav, blocks, TestEvaluateTerrainExplorationIntents, ... |
| `orchestrator-go/internal/system1/tool_requirements_test.go` | intent, TestBootstrap_CraftsWoodenThenStonePickaxe, items, cfg, stoneNear, ... |
| `orchestrator-go/internal/system1/trapped.go` | tick, pos, spotGiveUp |
| `orchestrator-go/internal/system1/trapped_test.go` | TestRecover_RepeatedGiveUpsOnOneSpotEscalateToDigging, a, here, tick, fsm, ... |
| `orchestrator-go/internal/system1/walk_chooser_test.go` | cfg, res, res, got, pos, ... |
| `orchestrator-go/internal/system1/walk_guard_test.go` | frame, in, TestWalk_FoodDropThatCannotBeReachedIsGivenUp, res, st, ... |
| `orchestrator-go/internal/system1/walk_policy.go` | steersItself, since, waiting, nav, waiting, ... |
| `orchestrator-go/internal/system1/watchdog.go` | in, top, kind, watchStandstill, kind, ... |
| `orchestrator-go/internal/system1/watchdog/watchdog.go` | Condition |
| `orchestrator-go/internal/system1/watchdog/watchdogtest/watchdogtest.go` | n, condition, closure@128, source, activity, ... |
| `orchestrator-go/internal/system1/watchdog_test.go` | progress, want, got, TestWatchdog_ProgressIsNotAStandstill, tod, ... |
| `orchestrator-go/internal/system1/work_backoff_test.go` | TestBed_OfferedOnlyWhenTheStepCanProgress, fsm, countPushes, fsm, got, ... |
| `orchestrator-go/internal/xdg/config.go` | name, DefaultAgentIdentityConfig |
| `orchestrator-go/internal/xdg/config_test.go` | tex, closure@433, validTextures, tests, badUUID, ... |
| `orchestrator-go/test/integration/refused_break_test.go` | batch, receipt, tick, in, res, ... |
| `orchestrator-go/test/smoke/wool_smoke_test.go` | isShear, in |

## Connected Communities

- **system1 +18 dirs** (232 cross-edges)
- **system1 +20 dirs** (109 cross-edges)
- **system1 · rf** (72 cross-edges)
- **system1 +15 dirs** (53 cross-edges)
- **agent +11 dirs** (36 cross-edges)
- **system1 +7 dirs · Step** (32 cross-edges)
- **system1 +10 dirs · int32** (30 cross-edges)
- **cmd/cq +34 dirs** (25 cross-edges)
- **system1 · Intents** (24 cross-edges)
- **system1 +13 dirs** (22 cross-edges)
- **system1 +14 dirs** (15 cross-edges)
- **system1 +2 dirs · GetBool** (15 cross-edges)
- **system1 +1 dirs · RegisterDefaultEvaluatorsAndSki…** (15 cross-edges)
- **system1 +8 dirs** (14 cross-edges)
- **system1/htpda +3 dirs** (13 cross-edges)
- **blueprints +9 dirs** (11 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (10 cross-edges)
- **blueprints +14 dirs** (8 cross-edges)
- **system1 · tickExplorationActivity** (8 cross-edges)
- **system1 +3 dirs · PlanNextStep** (8 cross-edges)
- **system1 · Step** (8 cross-edges)
- **system1 +2 dirs · EvaluateCircadianRoutine** (7 cross-edges)
- **system1 · observeDangers** (6 cross-edges)
- **system2 +13 dirs** (6 cross-edges)
- **system1 +3 dirs · ScoreChecks** (6 cross-edges)
- **system1 +1 dirs · advanceStrategy** (6 cross-edges)
- **system1/htpda +2 dirs** (5 cross-edges)
- **system1 +1 dirs · IntentReceipt** (5 cross-edges)
- **system1 +3 dirs · TestIntegration_SimMotorFactsMa…** (4 cross-edges)
- **db +17 dirs** (4 cross-edges)
- **system1 · detectBlockHazard** (4 cross-edges)
- **system1 +7 dirs · After** (4 cross-edges)
- **system1 +1 dirs · rigStep** (3 cross-edges)
- **system1 +1 dirs · releaseFrame** (3 cross-edges)
- **blueprints +1 dirs · Execute** (3 cross-edges)
- **crafting/craftingtest** (3 cross-edges)
- **. +1 dirs · observeProgress** (3 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (3 cross-edges)
- **system1 +1 dirs · TestCheckArmorySufficiency_Popu…** (3 cross-edges)
- **agent +2 dirs · Put** (2 cross-edges)
- **system1 +1 dirs · TestSmoke_ColonizePicksNewSite** (2 cross-edges)
- **. +3 dirs** (2 cross-edges)
- **blueprints +1 dirs · TestTaxonomy_MatchesTaxonomy** (1 cross-edges)
- **system1 +2 dirs · TestBreakRecord_CountsOnlyItsOw…** (1 cross-edges)
- **system1 · applyStoreWrites** (1 cross-edges)
- **system1 +2 dirs · commitTrunk** (1 cross-edges)
- **system1 · TestDiagnostics_Bounded** (1 cross-edges)
- **system1 · upsertLocked** (1 cross-edges)
- **system1 · walkOutIfRefused** (1 cross-edges)
- **system1/plan +1 dirs** (1 cross-edges)
- **system1 · planBank** (1 cross-edges)
- **system1 · TestTaskSubroutine_GenericPhase…** (1 cross-edges)
- **system1 · EvaluateUtility** (1 cross-edges)
- **system1 · shelterLocal** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-278")
explore(operation:"context", task:"understand system1 +10 dirs · Tick", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
