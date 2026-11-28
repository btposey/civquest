---
name: gortex-agent-11-dirs
description: "Work in the agent +11 dirs area — 1741 symbols across 48 files (65% cohesion)"
---

# agent +11 dirs

1741 symbols | 48 files | 65% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::dep:google.golang.org/protobuf/proto`
- `orchestrator-go/internal/agent/companion_runtime_test.go`
- `orchestrator-go/internal/agent/danger_sync.go`
- `orchestrator-go/internal/agent/debuglog.go`
- `orchestrator-go/internal/agent/frame_pipeline.go`
- `orchestrator-go/internal/agent/frame_pipeline_golden_test.go`
- `orchestrator-go/internal/agent/frame_pipeline_test.go`
- `orchestrator-go/internal/agent/navigate_event_test.go`
- `orchestrator-go/internal/agent/peer_dialogue.go`
- `orchestrator-go/internal/agent/permadeath_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/settlement.go`
- `orchestrator-go/internal/agent/settlement_test.go`
- `orchestrator-go/internal/agent/spatial_runtime_test.go`
- `orchestrator-go/internal/agent/stall.go`
- `orchestrator-go/internal/agent/stall_smoke_test.go`
- `orchestrator-go/internal/agent/survey_sync.go`
- `orchestrator-go/internal/agent/survey_sync_test.go`
- `orchestrator-go/internal/db/agent_db.go`
- `orchestrator-go/internal/db/models.go`
- `orchestrator-go/internal/launcher/launcher.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/proto/v1/civquest_test.go`
- `orchestrator-go/internal/roles/agrarian/specialization.go`
- `orchestrator-go/internal/system1/danger.go`
- `orchestrator-go/internal/system1/expedition_activity.go`
- `orchestrator-go/internal/system1/farming.go`
- `orchestrator-go/internal/system1/foraging_test.go`
- `orchestrator-go/internal/system1/habit_trails.go`
- `orchestrator-go/internal/system1/kernel_adapter.go`
- `orchestrator-go/internal/system1/profession.go`
- `orchestrator-go/internal/system1/recover_activity.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/strategy.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/xdg/paths.go`
- `orchestrator-go/internal/xdg/paths_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`
- `orchestrator-go/test/integration/playtest2_fixes_test.go`
- `orchestrator-go/test/integration/trading_smoke_test.go`
- `orchestrator-go/test/smoke/gather_smoke_test.go`
- `orchestrator-go/test/smoke/settlement_helper_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | loadSafeNodes, loadSettlement, log, loadSpatialPOIs, runtime, ... |
| `external-call::dep:google.golang.org/protobuf/proto` | google.golang.org/protobuf/proto |
| `orchestrator-go/internal/agent/companion_runtime_test.go` | agentDB, bridgeClient, companionRel, err, err, ... |
| `orchestrator-go/internal/agent/danger_sync.go` | closure@40, closure@76, fn, idle, debugLog, ... |
| `orchestrator-go/internal/agent/debuglog.go` | ev, Level, DebugEvent, level, Details, ... |
| `orchestrator-go/internal/agent/frame_pipeline.go` | result, stageIdleAndGoalLogging, r, ctx, frame, ... |
| `orchestrator-go/internal/agent/frame_pipeline_golden_test.go` | agentDB, treeBlocks, ctx, err, closure@194, ... |
| `orchestrator-go/internal/agent/frame_pipeline_test.go` | executed, t, nilRT, intents, ok, ... |
| `orchestrator-go/internal/agent/navigate_event_test.go` | ok, t, got, TestAnnotateNavigateEventAddsTarget, d, ... |
| `orchestrator-go/internal/agent/peer_dialogue.go` | worldTick, ctx, coords, memPipe, ingestPeerChat, ... |
| `orchestrator-go/internal/agent/permadeath_test.go` | survivingSpouse, err, dispScore, resolver, err, ... |
| `orchestrator-go/internal/agent/runtime.go` | dangerBusy, vitals, agentDB, updateInventoryCache, persistMu, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | tmpDir, dutyBatch, hearthFrame, TestRuntime_TriggerContemplation_Synchronous, closure@3722, ... |
| `orchestrator-go/internal/agent/settlement.go` | periodic, clanID, err, civicDB, frame, ... |
| `orchestrator-go/internal/agent/settlement_test.go` | c, closure@182, closure@188, f, survey, ... |
| `orchestrator-go/internal/agent/spatial_runtime_test.go` | err, err, err, persisted, err, ... |
| `orchestrator-go/internal/agent/stall.go` | buf, SetFramePipeline, err, path, name, ... |
| `orchestrator-go/internal/agent/stall_smoke_test.go` | done, TestSmoke_HungBrainIsReported, closure@31, resolver, closure@35, ... |
| `orchestrator-go/internal/agent/survey_sync.go` | latest, syncRendezvousReport, settlementID, closure@131, originY, ... |
| `orchestrator-go/internal/agent/survey_sync_test.go` | ariaReport, in, civicDB, tmpDir, start, ... |
| `orchestrator-go/internal/db/agent_db.go` | query, agentName, resolver, err, poi, ... |
| `orchestrator-go/internal/db/models.go` | AccessX, AccessZ, IsActive, POIID, AgentPOI, ... |
| `orchestrator-go/internal/launcher/launcher.go` | Wait |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | AgentIntent_Chat, ok, GetDeathEvent, ProtoMessage, ok, ... |
| `orchestrator-go/internal/proto/v1/civquest_test.go` | chatIntent, err, caravanIntent, err, data, ... |
| `orchestrator-go/internal/roles/agrarian/specialization.go` | prof, norm, IsTransitionableProfession |
| `orchestrator-go/internal/system1/danger.go` | out, DrainFreshDangers |
| `orchestrator-go/internal/system1/expedition_activity.go` | agentID, QueueRendezvousReport, summary, f |
| `orchestrator-go/internal/system1/farming.go` | Water, FarmingNeeds, n, Bucket, Shelter, ... |
| `orchestrator-go/internal/system1/foraging_test.go` | closure@20, plants, blockID, t, i, ... |
| `orchestrator-go/internal/system1/habit_trails.go` | activeCorridor, CurrentDestPos, ClearBreadcrumbs, finalTargetPos, ClearDestination, ... |
| `orchestrator-go/internal/system1/kernel_adapter.go` | QueueRecoverGiveUp, g |
| `orchestrator-go/internal/system1/profession.go` | ok, SettlementEstablished |
| `orchestrator-go/internal/system1/recover_activity.go` | RecoverGiveUp, Tick, Cause, Blacklisted, Target |
| `orchestrator-go/internal/system1/runtime_state.go` | goal, shouldResolve, cp, seqID, ViewerReflections, ... |
| `orchestrator-go/internal/system1/shelter_activity.go` | walkHome, tick, at, l |
| `orchestrator-go/internal/system1/state.go` | idx, receiptSlot, SetLastReceipt, active, cloned, ... |
| `orchestrator-go/internal/system1/strategy.go` | to, tick, AssignStrategy |
| `orchestrator-go/internal/system1/survey_explorer.go` | n, n, SetCollectiveSettlementSite, SetResolvedClanSize, LatestSurveySummary, ... |
| `orchestrator-go/internal/system2/companion.go` | SetState, state, CompanionState, IsActive, pos, ... |
| `orchestrator-go/internal/xdg/paths.go` | err, ValidateAgentName, dirs, agentName, err, ... |
| `orchestrator-go/internal/xdg/paths_test.go` | r, closure@611, tc, t, validIdentifiers, ... |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | clanID, err, closure@249, cfg, err, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | tmpDir, frameIdx, p, dispersedCount, ctx, ... |
| `orchestrator-go/test/integration/playtest2_fixes_test.go` | k, TestPlaytest2_06_SettlementPlacesRecommendedBlueprintByDay, w, inv, closure@322, ... |
| `orchestrator-go/test/integration/trading_smoke_test.go` | resp, TestIntegration_Trading_System1RejectsEmptyOffer, merchant, t |
| `orchestrator-go/test/smoke/gather_smoke_test.go` | TestSmoke_SettlerGathersNearHomeAndFar, s, got, home, t |
| `orchestrator-go/test/smoke/settlement_helper_test.go` | st, consecrate |

## Connected Communities

- **cmd/cq +34 dirs** (153 cross-edges)
- **db +17 dirs** (116 cross-edges)
- **system1 +10 dirs · Tick** (101 cross-edges)
- **system1 +20 dirs** (101 cross-edges)
- **system2 +13 dirs** (89 cross-edges)
- **system1 +7 dirs · After** (65 cross-edges)
- **system1 +18 dirs** (63 cross-edges)
- **system1 +13 dirs** (31 cross-edges)
- **blueprints +9 dirs** (28 cross-edges)
- **system1 +10 dirs · int32** (22 cross-edges)
- **system1 +8 dirs** (21 cross-edges)
- **system1 +15 dirs** (19 cross-edges)
- **system1 +14 dirs** (18 cross-edges)
- **agent +2 dirs · Put** (12 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (8 cross-edges)
- **system1 +3 dirs · ScoreChecks** (8 cross-edges)
- **system1 +7 dirs · Step** (6 cross-edges)
- **db · TestCivicRegistryDB_MergeExplor…** (4 cross-edges)
- **agent +15 dirs** (4 cross-edges)
- **blueprints +14 dirs** (3 cross-edges)
- **agent +1 dirs · endorseSite** (3 cross-edges)
- **system1 +1 dirs · advanceStrategy** (3 cross-edges)
- **roles/agrarian · TestSharecroppingEngine_Negotia…** (2 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (2 cross-edges)
- **system1 · FindPOIByTargetPos** (2 cross-edges)
- **system1 +3 dirs · PlanNextStep** (2 cross-edges)
- **system1 · NavPosition** (2 cross-edges)
- **agent · TestInventoryCache_FileHelpers** (2 cross-edges)
- **system2 · TestCompanionService_Progressio…** (2 cross-edges)
- **roles/agrarian · EvaluateSpecialization** (2 cross-edges)
- **system1 · EvaluateHunger** (2 cross-edges)
- **system1 +2 dirs · GetBool** (1 cross-edges)
- **system1 +2 dirs · EvaluateCircadianRoutine** (1 cross-edges)
- **agent +2 dirs · ChatEvent** (1 cross-edges)
- **memory · TestPipeline_ThreadSafeSettersA…** (1 cross-edges)
- **agent · TestStallMonitorReportsHungFrame** (1 cross-edges)
- **. +1 dirs · peerReplyJitterDelay** (1 cross-edges)
- **agent +1 dirs · TestPeerConversationGate_Global…** (1 cross-edges)
- **system1 +1 dirs · RegisterDefaultEvaluatorsAndSki…** (1 cross-edges)
- **system1 · eligible** (1 cross-edges)
- **memory +1 dirs · ResilientEmbedder** (1 cross-edges)
- **memory +1 dirs · SocketStatusResponse** (1 cross-edges)
- **system1 +5 dirs** (1 cross-edges)
- **db +1 dirs · GenerateToponym** (1 cross-edges)
- **protobuf/runtime +1 dirs** (1 cross-edges)
- **system2 · TestCompanionService_FollowNavi…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-239")
explore(operation:"context", task:"understand agent +11 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
