---
name: gortex-system1-15-dirs
description: "Work in the system1 +15 dirs area — 1044 symbols across 38 files (61% cohesion)"
---

# system1 +15 dirs

1044 symbols | 38 files | 61% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/cq/agent.go`
- `orchestrator-go/cmd/cq/daemon.go`
- `orchestrator-go/internal/agent/frame_pipeline_golden_test.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/settlement_test.go`
- `orchestrator-go/internal/agent/slotqueue.go`
- `orchestrator-go/internal/blueprints/fittings.go`
- `orchestrator-go/internal/blueprints/frontier_cabin.go`
- `orchestrator-go/internal/crafting/craftingtest/serverjar.go`
- `orchestrator-go/internal/crafting/derivation.go`
- `orchestrator-go/internal/db/danger.go`
- `orchestrator-go/internal/eval/detectors.go`
- `orchestrator-go/internal/eval/timewarp.go`
- `orchestrator-go/internal/playtest/invariants.go`
- `orchestrator-go/internal/playtest/runner.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/climb_out.go`
- `orchestrator-go/internal/system1/evaluator.go`
- `orchestrator-go/internal/system1/evaluator_test.go`
- `orchestrator-go/internal/system1/goal_activity.go`
- `orchestrator-go/internal/system1/plan/tool_progression.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/rest.go`
- `orchestrator-go/internal/system1/shape_meter.go`
- `orchestrator-go/internal/system1/shelter_openings.go`
- `orchestrator-go/internal/system1/station_memory.go`
- `orchestrator-go/internal/system1/trapped.go`
- `orchestrator-go/internal/system1/vertical/vertical.go`
- `orchestrator-go/internal/system1/vertical/vertical_test.go`
- `orchestrator-go/internal/system1/watchdog.go`
- `orchestrator-go/internal/system1/watchdog/watchdog.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/pacer.go`
- `orchestrator-go/internal/system2/pacer_test.go`
- `orchestrator-go/internal/system2/toponymy_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | RuneCountInString, zip, NotifyContext, OpenReader, Base, ... |
| `orchestrator-go/cmd/cq/agent.go` | candidates, err, abs, candidates, r, ... |
| `orchestrator-go/cmd/cq/daemon.go` | closure@61, newDaemonStartCmd, agentNames, agentBin, pollInterval, ... |
| `orchestrator-go/internal/agent/frame_pipeline_golden_test.go` | out, intents, out, out, out, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | err, intents, intent, stream, ConnectAgent, ... |
| `orchestrator-go/internal/agent/settlement_test.go` | TestSettlement_PeriodicExchangeReachesAgreement, t, c, closure@293 |
| `orchestrator-go/internal/agent/slotqueue.go` | entry, priorityEntries, entry, priorityEntries, Drain, ... |
| `orchestrator-go/internal/blueprints/fittings.go` | FittingCrafts, out, IsWindow, out, b, ... |
| `orchestrator-go/internal/blueprints/frontier_cabin.go` | x, corners, z, z, blocks, ... |
| `orchestrator-go/internal/crafting/craftingtest/serverjar.go` | f, err, counts, jar, tags, ... |
| `orchestrator-go/internal/crafting/derivation.go` | list, item, out, preferred, ri, ... |
| `orchestrator-go/internal/db/danger.go` | err, d, ctx, args, memory, ... |
| `orchestrator-go/internal/eval/detectors.go` | BlueprintBlockRecord, target, BlockID, rec, dist, ... |
| `orchestrator-go/internal/eval/timewarp.go` | AddEntity, e |
| `orchestrator-go/internal/playtest/invariants.go` | RecordShelterOscillation, tick, desc, desc, tick, ... |
| `orchestrator-go/internal/playtest/runner.go` | TotalTicksRun, ctx, ReportPath, err, Run, ... |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | ProtoMessage, mi, GetMessage, unknownFields, BookshelfSlot, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping.go` | playerItems, playerCount, total, clanCount, stack, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | inv, targets, bootstrapToolTargets, targets, targets, ... |
| `orchestrator-go/internal/system1/climb_out.go` | p, tick, pos, notePocket, kept, ... |
| `orchestrator-go/internal/system1/evaluator.go` | maxLineRunes, forbidden, runeCount, nonEmptyLines, l, ... |
| `orchestrator-go/internal/system1/evaluator_test.go` | cSample, tChecks, tSample, t, TestEvaluateDialogueChronicleToponymOutcomes, ... |
| `orchestrator-go/internal/system1/goal_activity.go` | k, kind, ok, logicalFrames, isStrategyKind, ... |
| `orchestrator-go/internal/system1/plan/tool_progression.go` | depth, budget, slot, path, ok, ... |
| `orchestrator-go/internal/system1/recover_activity.go` | Best, kept, Last, Episodes, noteStuck, ... |
| `orchestrator-go/internal/system1/rest.go` | w, was, why, kind, now, ... |
| `orchestrator-go/internal/system1/shape_meter.go` | out, Depth, Idle, stackRecord, d, ... |
| `orchestrator-go/internal/system1/shelter_openings.go` | out, out, v, b, At, ... |
| `orchestrator-go/internal/system1/station_memory.go` | settled, inv |
| `orchestrator-go/internal/system1/trapped.go` | Z, kept, Tick, s, g, ... |
| `orchestrator-go/internal/system1/vertical/vertical.go` | LaddersNeeded, s, ok, closure@279, head, ... |
| `orchestrator-go/internal/system1/vertical/vertical_test.go` | TestVerticalAccess, s, p, y, t, ... |
| `orchestrator-go/internal/system1/watchdog.go` | activity, since, why, declaredWait |
| `orchestrator-go/internal/system1/watchdog/watchdog.go` | Observe, observers, fn, closure@54, p |
| `orchestrator-go/internal/system2/contemplation.go` | affinities, hasW, edges, err, profile, ... |
| `orchestrator-go/internal/system2/pacer.go` | current, out, w, ch, buf, ... |
| `orchestrator-go/internal/system2/pacer_test.go` | t, TestComputePacedSchedule_HistorianMultiSentencePacing, i, sched, fastSched, ... |
| `orchestrator-go/internal/system2/toponymy_test.go` | err, signIntent, t, i, err, ... |

## Connected Communities

- **cmd/cq +34 dirs** (81 cross-edges)
- **system1 +20 dirs** (66 cross-edges)
- **system1 +13 dirs** (32 cross-edges)
- **system1 +18 dirs** (32 cross-edges)
- **db +17 dirs** (27 cross-edges)
- **system1 +8 dirs** (20 cross-edges)
- **system1 +10 dirs · int32** (16 cross-edges)
- **blueprints +9 dirs** (15 cross-edges)
- **system1 +14 dirs** (11 cross-edges)
- **system2 +13 dirs** (8 cross-edges)
- **blueprints +14 dirs** (6 cross-edges)
- **system1 +5 dirs** (5 cross-edges)
- **agent +11 dirs** (5 cross-edges)
- **system1 +3 dirs · ScoreChecks** (4 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (3 cross-edges)
- **db +2 dirs** (2 cross-edges)
- **db · TestLandmarksDB_CRUDAndNearestQ…** (2 cross-edges)
- **system1/plan · expand** (2 cross-edges)
- **system1 +7 dirs · After** (2 cross-edges)
- **agent +15 dirs** (2 cross-edges)
- **system1/htpda +3 dirs** (2 cross-edges)
- **memory +1 dirs · SocketStatusResponse** (1 cross-edges)
- **system1 · Step** (1 cross-edges)
- **db +1 dirs · GenerateToponym** (1 cross-edges)
- **. +1 dirs · file_civquest_v1_civquest_proto…** (1 cross-edges)
- **system1 +3 dirs · PlanNextStep** (1 cross-edges)
- **system1 +10 dirs · Tick** (1 cross-edges)
- **memory +1 dirs · ParsePeerDialogueSummary** (1 cross-edges)
- **crafting · selectBestNextStep** (1 cross-edges)
- **system1/plan +1 dirs** (1 cross-edges)
- **protobuf/runtime +1 dirs** (1 cross-edges)
- **db · TestModels_DefensiveMethods** (1 cross-edges)
- **system2 · TestGovernor_Lifecycle** (1 cross-edges)
- **db · TestCivicRegistryDB_MergeExplor…** (1 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-157")
explore(operation:"context", task:"understand system1 +15 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
