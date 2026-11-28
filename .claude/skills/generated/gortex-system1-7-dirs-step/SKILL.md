---
name: gortex-system1-7-dirs-step
description: "Work in the system1 +7 dirs · Step area — 1409 symbols across 52 files (77% cohesion)"
---

# system1 +7 dirs · Step

1409 symbols | 52 files | 77% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/crafting/recipe_graph.go`
- `orchestrator-go/internal/eval/playtest_sim_air.go`
- `orchestrator-go/internal/inference/gateway.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/system1/activity_levels.go`
- `orchestrator-go/internal/system1/activity_managed.go`
- `orchestrator-go/internal/system1/activity_priorities.go`
- `orchestrator-go/internal/system1/bearing.go`
- `orchestrator-go/internal/system1/bed_activity.go`
- `orchestrator-go/internal/system1/bootstrap_activity.go`
- `orchestrator-go/internal/system1/climb_out.go`
- `orchestrator-go/internal/system1/construction_activity.go`
- `orchestrator-go/internal/system1/craft_latch.go`
- `orchestrator-go/internal/system1/craft_latch_test.go`
- `orchestrator-go/internal/system1/directive.go`
- `orchestrator-go/internal/system1/directive_activity.go`
- `orchestrator-go/internal/system1/emergency_activity.go`
- `orchestrator-go/internal/system1/expedition_activity.go`
- `orchestrator-go/internal/system1/expedition_settled_test.go`
- `orchestrator-go/internal/system1/exploration_activity.go`
- `orchestrator-go/internal/system1/felling.go`
- `orchestrator-go/internal/system1/foraging_activity.go`
- `orchestrator-go/internal/system1/gather_activity.go`
- `orchestrator-go/internal/system1/goal_activity.go`
- `orchestrator-go/internal/system1/htpda/fixtures_test.go`
- `orchestrator-go/internal/system1/htpda/hierarchy.go`
- `orchestrator-go/internal/system1/htpda/kernel.go`
- `orchestrator-go/internal/system1/htpda/types.go`
- `orchestrator-go/internal/system1/kernel_adapter.go`
- `orchestrator-go/internal/system1/ladder_activity.go`
- `orchestrator-go/internal/system1/needs.go`
- `orchestrator-go/internal/system1/plan_activity.go`
- `orchestrator-go/internal/system1/plan_memory.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/recover_activity_test.go`
- `orchestrator-go/internal/system1/recover_contract_test.go`
- `orchestrator-go/internal/system1/refused_breaks.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/shelter_openings.go`
- `orchestrator-go/internal/system1/station_memory.go`
- `orchestrator-go/internal/system1/strategy.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system1/task.go`
- `orchestrator-go/internal/system1/task_activity.go`
- `orchestrator-go/internal/system1/task_slot.go`
- `orchestrator-go/internal/system1/walk_activity.go`
- `orchestrator-go/internal/system1/walk_local.go`
- `orchestrator-go/internal/system1/wool.go`
- `orchestrator-go/internal/system1/work_backoff.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | any, ChecksumIEEE, crc32 |
| `orchestrator-go/internal/agent/runtime_test.go` | sendCount, Trailer, SendMsg, CloseSend, mockFailingStream, ... |
| `orchestrator-go/internal/crafting/recipe_graph.go` | inv, candidates, hasTable, fallback, Requires3x3, ... |
| `orchestrator-go/internal/eval/playtest_sim_air.go` | x, Push |
| `orchestrator-go/internal/inference/gateway.go` | Push, x, w |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | init |
| `orchestrator-go/internal/system1/activity_levels.go` | Level, Level, Level, Level, Level, ... |
| `orchestrator-go/internal/system1/activity_managed.go` | clear, exit, local, args, sl, ... |
| `orchestrator-go/internal/system1/activity_priorities.go` | activityPriority, kind |
| `orchestrator-go/internal/system1/bearing.go` | why, w, agentID, holdForScan |
| `orchestrator-go/internal/system1/bed_activity.go` | ok, Propose, available, fallThrough, w, ... |
| `orchestrator-go/internal/system1/bootstrap_activity.go` | bl, w, fallThrough, lw, Init, ... |
| `orchestrator-go/internal/system1/climb_out.go` | e, onChildDone, out, failed, climbDone, ... |
| `orchestrator-go/internal/system1/construction_activity.go` | p, vm, Breaks, Propose, local, ... |
| `orchestrator-go/internal/system1/craft_latch.go` | i, rebuild, r, Fingerprint, rebuild, ... |
| `orchestrator-go/internal/system1/craft_latch_test.go` | closure@52, g, TestReleaseCraftOnReceipt, got, st, ... |
| `orchestrator-go/internal/system1/directive.go` | frame, hasSurvivalPreemption |
| `orchestrator-go/internal/system1/directive_activity.go` | w, ev, Propose, fi, intents, ... |
| `orchestrator-go/internal/system1/emergency_activity.go` | Init, Kind, t, w, Propose, ... |
| `orchestrator-go/internal/system1/expedition_activity.go` | Scope, settledAt, Kind, loc, lw, ... |
| `orchestrator-go/internal/system1/expedition_settled_test.go` | step, ok, TestExpedition_SettledBootstrapTripScoutsInsteadOfEnding, w, loc, ... |
| `orchestrator-go/internal/system1/exploration_activity.go` | lw, local, Breaks, Walk, local, ... |
| `orchestrator-go/internal/system1/felling.go` | tl, ok, walkingIntoCell, local |
| `orchestrator-go/internal/system1/foraging_activity.go` | run, intents, fi, Spatial, Propose, ... |
| `orchestrator-go/internal/system1/gather_activity.go` | f, ready, intents, frame, fishAlongTheWay, ... |
| `orchestrator-go/internal/system1/goal_activity.go` | ok, frames, p, ok, score, ... |
| `orchestrator-go/internal/system1/htpda/fixtures_test.go` | Step, w, args, local, Init, ... |
| `orchestrator-go/internal/system1/htpda/hierarchy.go` | Leveled |
| `orchestrator-go/internal/system1/htpda/kernel.go` | FramesInStep |
| `orchestrator-go/internal/system1/htpda/types.go` | StartTick, Bid, RenewOnProgress, StoreWrite, tick, ... |
| `orchestrator-go/internal/system1/kernel_adapter.go` | pending, tick, top, in, skipped, ... |
| `orchestrator-go/internal/system1/ladder_activity.go` | loc, lw, w, Init, p, ... |
| `orchestrator-go/internal/system1/needs.go` | st, wounded, maxHP, NeedsForaging, hasFood, ... |
| `orchestrator-go/internal/system1/plan_activity.go` | l, ok, frameBase, open, intents, ... |
| `orchestrator-go/internal/system1/plan_memory.go` | f, visitWrite, spatial |
| `orchestrator-go/internal/system1/recover_activity.go` | budget, recoverNav, loc, Step, closure@594, ... |
| `orchestrator-go/internal/system1/recover_activity_test.go` | Propose, Kind, rig, Init, ok, ... |
| `orchestrator-go/internal/system1/recover_contract_test.go` | c, f, TestRecoverContract_RealJavaFactsClassifyCause, got, t, ... |
| `orchestrator-go/internal/system1/refused_breaks.go` | unbreakable, b, tick |
| `orchestrator-go/internal/system1/runtime_state.go` | kind, SetActiveActivityKind |
| `orchestrator-go/internal/system1/shelter_activity.go` | done, done, local, w, shelterActivity, ... |
| `orchestrator-go/internal/system1/shelter_openings.go` | c, openingView, Cells, s, State, ... |
| `orchestrator-go/internal/system1/station_memory.go` | st, walk, closure@165, local, ok, ... |
| `orchestrator-go/internal/system1/strategy.go` | strategyAllows, strategy, objective |
| `orchestrator-go/internal/system1/survey_explorer.go` | dz, vectorToBearingDeg, dx, deg |
| `orchestrator-go/internal/system1/task.go` | delta, CompensateSuspension |
| `orchestrator-go/internal/system1/task_activity.go` | w, ctx, ok, si, tickTaskSubroutineActivity, ... |
| `orchestrator-go/internal/system1/task_slot.go` | handOffPendingTask, i, rebuild, frames, local, ... |
| `orchestrator-go/internal/system1/walk_activity.go` | walk, fi, st, wrap, halt, ... |
| `orchestrator-go/internal/system1/walk_local.go` | lastExploreProgressDist, frontierAzimuthRad, lastHeadingRad, lastBootstrapNavTick, craftLatch, ... |
| `orchestrator-go/internal/system1/wool.go` | w, intents, local, run, fallThrough, ... |
| `orchestrator-go/internal/system1/work_backoff.go` | st, kind, Kind, Until, popNoWork, ... |

## Connected Communities

- **system1 +18 dirs** (82 cross-edges)
- **system1 +10 dirs · Tick** (49 cross-edges)
- **system1 +20 dirs** (36 cross-edges)
- **system1 +15 dirs** (13 cross-edges)
- **agent +11 dirs** (12 cross-edges)
- **cmd/cq +34 dirs** (9 cross-edges)
- **system1/htpda +3 dirs** (8 cross-edges)
- **system1 +1 dirs · IntentReceipt** (7 cross-edges)
- **system1 +3 dirs · PlanNextStep** (7 cross-edges)
- **system1 · Step** (6 cross-edges)
- **system1 +10 dirs · int32** (6 cross-edges)
- **system1 · tickExplorationActivity** (6 cross-edges)
- **blueprints +14 dirs** (6 cross-edges)
- **system1 · Intents** (5 cross-edges)
- **system1 +13 dirs** (5 cross-edges)
- **system1 +14 dirs** (5 cross-edges)
- **system1 +2 dirs · commitTrunk** (4 cross-edges)
- **system1 +3 dirs · TestIntegration_SimMotorFactsMa…** (4 cross-edges)
- **blueprints +9 dirs** (4 cross-edges)
- **system1 · shelterMoveLocked** (4 cross-edges)
- **system1 · shelterLocal** (3 cross-edges)
- **system1 +8 dirs** (3 cross-edges)
- **system1 +2 dirs · TestBreakRecord_CountsOnlyItsOw…** (3 cross-edges)
- **system1 +1 dirs · advanceStrategy** (3 cross-edges)
- **system1 · project** (2 cross-edges)
- **system1 +5 dirs** (2 cross-edges)
- **system1 +1 dirs · RegisterDefaultEvaluatorsAndSki…** (2 cross-edges)
- **system1/plan · TestInvalidationAndReplan** (2 cross-edges)
- **system1/plan +1 dirs** (2 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (1 cross-edges)
- **system1 · woolLocal** (1 cross-edges)
- **agent +15 dirs** (1 cross-edges)
- **system2 +13 dirs** (1 cross-edges)
- **system1 +7 dirs · After** (1 cross-edges)
- **system1 · rf** (1 cross-edges)
- **. +1 dirs · file_civquest_v1_civquest_proto…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-238")
explore(operation:"context", task:"understand system1 +7 dirs · Step", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
