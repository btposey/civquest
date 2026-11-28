---
name: gortex-system1-rf
description: "Work in the system1 · rf area — 491 symbols across 19 files (80% cohesion)"
---

# system1 · rf

491 symbols | 19 files | 80% cohesion

## When to Use

Use this skill when working on files in:
- `orchestrator-go/internal/system1/construction_activity_test.go`
- `orchestrator-go/internal/system1/danger_test.go`
- `orchestrator-go/internal/system1/diag_test.go`
- `orchestrator-go/internal/system1/emergency_hold_test.go`
- `orchestrator-go/internal/system1/expedition_activity_test.go`
- `orchestrator-go/internal/system1/expedition_settled_test.go`
- `orchestrator-go/internal/system1/felling_below_test.go`
- `orchestrator-go/internal/system1/healing_test.go`
- `orchestrator-go/internal/system1/ladder_descent_test.go`
- `orchestrator-go/internal/system1/ladder_reserve_test.go`
- `orchestrator-go/internal/system1/plan_activity.go`
- `orchestrator-go/internal/system1/plan_activity_test.go`
- `orchestrator-go/internal/system1/plan_memory.go`
- `orchestrator-go/internal/system1/playtest_events_test.go`
- `orchestrator-go/internal/system1/replay_emergency_test.go`
- `orchestrator-go/internal/system1/replay_plan_test.go`
- `orchestrator-go/internal/system1/replay_scenarios_test.go`
- `orchestrator-go/internal/system1/replay_test.go`
- `orchestrator-go/internal/system1/station_memory_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `orchestrator-go/internal/system1/construction_activity_test.go` | home, TestConstructionBanksProgressAndFinishedBlueprintIsNotRebuilt, n, at, tr, ... |
| `orchestrator-go/internal/system1/danger_test.go` | tick, closure@75, got, hit, cfg, ... |
| `orchestrator-go/internal/system1/diag_test.go` | d, got, standing, closure@13, closure@17, ... |
| `orchestrator-go/internal/system1/emergency_hold_test.go` | t, tc, e, ctx, got, ... |
| `orchestrator-go/internal/system1/expedition_activity_test.go` | opts, step, f, tick, sv |
| `orchestrator-go/internal/system1/expedition_settled_test.go` | TestExpedition_SettledTripWaitsForIdleness, t, kit, allowed, r, ... |
| `orchestrator-go/internal/system1/felling_below_test.go` | tick, below, steps, steps, evs, ... |
| `orchestrator-go/internal/system1/healing_test.go` | got, got, got, TestHealing_WoundedAgentsEatOrLookForFood, got, ... |
| `orchestrator-go/internal/system1/ladder_descent_test.go` | tc, TestSafeDrop_TakesOnlyWhatIsSeenToBeSafe, t, wall, name, ... |
| `orchestrator-go/internal/system1/ladder_reserve_test.go` | table, got, tr, TestReplayPlan_MakesTheLadderReserveFromSpareWood, t, ... |
| `orchestrator-go/internal/system1/plan_activity.go` | Fails, Target, LastNav, Plan, NavKey, ... |
| `orchestrator-go/internal/system1/plan_activity_test.go` | ratio, inv, in, t, l, ... |
| `orchestrator-go/internal/system1/plan_memory.go` | BankedPlan, b |
| `orchestrator-go/internal/system1/playtest_events_test.go` | want, e, e, push, ok, ... |
| `orchestrator-go/internal/system1/replay_emergency_test.go` | scenarioBurningHoldsUntilExtinguished, attacker, water, closure@51, on, ... |
| `orchestrator-go/internal/system1/replay_plan_test.go` | inv, scenarioPlanResumeAfterEmergency, a, scenarioPlanReplanSiteLost, b, ... |
| `orchestrator-go/internal/system1/replay_scenarios_test.go` | scenarioTaskSurvivesEmergency, closure@94, closure@272, scenarioExpeditionFlank, scenarioNineLogTrunkHarvestedToReach, ... |
| `orchestrator-go/internal/system1/replay_test.go` | ProbeTask, tick, closure@276, id, x, ... |
| `orchestrator-go/internal/system1/station_memory_test.go` | holding, got, f, t, got, ... |

## Connected Communities

- **system1 +10 dirs · Tick** (58 cross-edges)
- **system1 · Intents** (43 cross-edges)
- **system1 +18 dirs** (25 cross-edges)
- **system1 +15 dirs** (18 cross-edges)
- **system1 +20 dirs** (13 cross-edges)
- **system1 +13 dirs** (12 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (10 cross-edges)
- **agent +11 dirs** (4 cross-edges)
- **system1 +10 dirs · int32** (3 cross-edges)
- **system1 +14 dirs** (3 cross-edges)
- **system1 · EvaluateHunger** (3 cross-edges)
- **system1 +3 dirs · PlanNextStep** (2 cross-edges)
- **system1 +7 dirs · Step** (2 cross-edges)
- **system1 +7 dirs · After** (1 cross-edges)
- **system1 · Snapshot** (1 cross-edges)
- **system1 · observeDangers** (1 cross-edges)
- **crafting/craftingtest** (1 cross-edges)
- **cmd/cq +34 dirs** (1 cross-edges)
- **system1 +1 dirs · RegisterDefaultEvaluatorsAndSki…** (1 cross-edges)
- **system1 · shelterMoveLocked** (1 cross-edges)
- **system2 +13 dirs** (1 cross-edges)
- **system1 +2 dirs · commitTrunk** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-277")
explore(operation:"context", task:"understand system1 · rf", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
