---
name: gortex-system1-13-dirs
description: "Work in the system1 +13 dirs area — 1350 symbols across 47 files (66% cohesion)"
---

# system1 +13 dirs

1350 symbols | 47 files | 66% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/cq/status.go`
- `orchestrator-go/internal/agent/diaglog.go`
- `orchestrator-go/internal/agent/frame_pipeline_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/blueprints/prompt.go`
- `orchestrator-go/internal/domain/detector.go`
- `orchestrator-go/internal/memory/peer_dialogue.go`
- `orchestrator-go/internal/memory/pipeline.go`
- `orchestrator-go/internal/memory/types.go`
- `orchestrator-go/internal/playtest/report.go`
- `orchestrator-go/internal/playtest/tracer.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping.go`
- `orchestrator-go/internal/roles/caravan/caravan.go`
- `orchestrator-go/internal/system1/armory.go`
- `orchestrator-go/internal/system1/armory_skill.go`
- `orchestrator-go/internal/system1/bootstrap_evaluator.go`
- `orchestrator-go/internal/system1/bootstrap_evaluator_test.go`
- `orchestrator-go/internal/system1/circadian_evaluator.go`
- `orchestrator-go/internal/system1/diag.go`
- `orchestrator-go/internal/system1/directive.go`
- `orchestrator-go/internal/system1/facts.go`
- `orchestrator-go/internal/system1/facts_test.go`
- `orchestrator-go/internal/system1/fsm_test.go`
- `orchestrator-go/internal/system1/htpda/property_test.go`
- `orchestrator-go/internal/system1/navigation_skills.go`
- `orchestrator-go/internal/system1/navigation_skills_test.go`
- `orchestrator-go/internal/system1/plan/catalog_test.go`
- `orchestrator-go/internal/system1/progress.go`
- `orchestrator-go/internal/system1/readonly_world_test.go`
- `orchestrator-go/internal/system1/replay_test.go`
- `orchestrator-go/internal/system1/skills_test.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system1/trade_evaluator.go`
- `orchestrator-go/internal/system1/trade_evaluator_test.go`
- `orchestrator-go/internal/system1/vitals_evaluator.go`
- `orchestrator-go/internal/system1/vitals_skills_test.go`
- `orchestrator-go/internal/system2/architect.go`
- `orchestrator-go/internal/system2/chronicler.go`
- `orchestrator-go/internal/system2/chronicler_test.go`
- `orchestrator-go/internal/system2/dialogue.go`
- `orchestrator-go/internal/system2/dialogue_test.go`
- `orchestrator-go/internal/system2/pacer.go`
- `orchestrator-go/internal/system2/sanitizer.go`
- `orchestrator-go/internal/system2/sanitizer_test.go`
- `orchestrator-go/internal/system2/trade_reassessment.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Count, Join, Ints, Max, ReplaceAll, ... |
| `orchestrator-go/cmd/cq/status.go` | closure@19, newStatusCmd |
| `orchestrator-go/internal/agent/diaglog.go` | nav, names, death, dropped, batch, ... |
| `orchestrator-go/internal/agent/frame_pipeline_test.go` | closure@538, wg, r, w, TestAgentRuntime_ConcurrentStateAccessRace, ... |
| `orchestrator-go/internal/agent/runtime.go` | elevStr, playerEntity, LastReceipt, dist, frame, ... |
| `orchestrator-go/internal/blueprints/prompt.go` | charToState, lowerState, assigned, state, idx, ... |
| `orchestrator-go/internal/domain/detector.go` | h, s, d, d, formatDuration, ... |
| `orchestrator-go/internal/memory/peer_dialogue.go` | FormatCommunityDialogue, name, windowTicks, msg, maxStatements, ... |
| `orchestrator-go/internal/memory/pipeline.go` | AgentDB |
| `orchestrator-go/internal/memory/types.go` | String |
| `orchestrator-go/internal/playtest/report.go` | hasFailures, results, hasFailures, outputDir, icon, ... |
| `orchestrator-go/internal/playtest/tracer.go` | OutputDir |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | GetItemId, GetDurability, GetSequenceId |
| `orchestrator-go/internal/roles/agrarian/sharecropping.go` | bounds, GenerateProposalMessage, cropType, playerName, chestPos |
| `orchestrator-go/internal/roles/caravan/caravan.go` | req, ctx, ExpeditionID, TargetClanID, SourceClanID, ... |
| `orchestrator-go/internal/system1/armory.go` | TotalArmor, it, summary, err, CheckArmorySufficiencyWithQuotas, ... |
| `orchestrator-go/internal/system1/armory_skill.go` | quotas, inventory, ctx, needsArmor, suffEvidence, ... |
| `orchestrator-go/internal/system1/bootstrap_evaluator.go` | needsTools, taskActive, id, hasCampfire, pos, ... |
| `orchestrator-go/internal/system1/bootstrap_evaluator_test.go` | frame, shelterEval, graph, b, state, ... |
| `orchestrator-go/internal/system1/circadian_evaluator.go` | ctx, isDuskOrNight, graph, tod, shift, ... |
| `orchestrator-go/internal/system1/diag.go` | summary, summary, tick, lost, observeFrameLocked, ... |
| `orchestrator-go/internal/system1/directive.go` | worldTick, dir, active, worldTick, goalLabel, ... |
| `orchestrator-go/internal/system1/facts.go` | currentTick, content, closure@287, Float, val, ... |
| `orchestrator-go/internal/system1/facts_test.go` | TestFactGraph_PruneExpired, pruned, ok, clone, ok, ... |
| `orchestrator-go/internal/system1/fsm_test.go` | rules, r, r, r, ctx, ... |
| `orchestrator-go/internal/system1/htpda/property_test.go` | next, s, expired, kind, step, ... |
| `orchestrator-go/internal/system1/navigation_skills.go` | Preconditions, ctx, RoadPavingSkill, NewFrontierScoutingSkill, Interruptible, ... |
| `orchestrator-go/internal/system1/navigation_skills_test.go` | TestNavigationSkills_Sub5msBenchmark, frame1, facts, skill, TestCivicPatrolSkill_MetadataAndPreconditions, ... |
| `orchestrator-go/internal/system1/plan/catalog_test.go` | g, items, name, targets, TestPlannersBoundedOnCyclicCatalog, ... |
| `orchestrator-go/internal/system1/progress.go` | items, packOf, inv, it, items |
| `orchestrator-go/internal/system1/readonly_world_test.go` | g, closure@23, closure@24, write, closure@28, ... |
| `orchestrator-go/internal/system1/replay_test.go` | a, b, n, summarizeIntent, u, ... |
| `orchestrator-go/internal/system1/skills_test.go` | graph, Evaluate |
| `orchestrator-go/internal/system1/survey_explorer.go` | prio, card, formatFeatureDesc, parts, ok, ... |
| `orchestrator-go/internal/system1/trade_evaluator.go` | Decision, unitVal, maxGive, playerName, reply, ... |
| `orchestrator-go/internal/system1/trade_evaluator_test.go` | req, t, frame, dec, TestEvaluateTradeQuidProQuo |
| `orchestrator-go/internal/system1/vitals_evaluator.go` | optimalFoodID, threatType, f, isSleeping, isOnFire, ... |
| `orchestrator-go/internal/system1/vitals_skills_test.go` | state, combatSkill, skillCtx, b, elapsed, ... |
| `orchestrator-go/internal/system2/architect.go` | contextFacts, sb, BuildArchitectDerivativeUserPrompt, req |
| `orchestrator-go/internal/system2/chronicler.go` | SanitizeBookTitle, err, pages, limit, FallbackCompanionMemorialProse, ... |
| `orchestrator-go/internal/system2/chronicler_test.go` | short, got, long, got, TestSanitizeBookTitle, ... |
| `orchestrator-go/internal/system2/dialogue.go` | disobeyed, buildTradePrompt, randFn, name, Identity, ... |
| `orchestrator-go/internal/system2/dialogue_test.go` | tradeSys, currentMock, sensorySection, cleanup, chatReq, ... |
| `orchestrator-go/internal/system2/pacer.go` | tokensPerSec, PacedChatSegment, delay, u, delay, ... |
| `orchestrator-go/internal/system2/sanitizer.go` | cleanSender, cleaned, name, output, raw, ... |
| `orchestrator-go/internal/system2/sanitizer_test.go` | t, sanitizer, closure@187, closure@169, TestEnvelopeUntrustedChat, ... |
| `orchestrator-go/internal/system2/trade_reassessment.go` | sysPrompt, ctx, minRatio, TradeReassessmentResponse, updated, ... |

## Connected Communities

- **system1 +20 dirs** (60 cross-edges)
- **system1 +14 dirs** (52 cross-edges)
- **system1 +18 dirs** (47 cross-edges)
- **system2 +13 dirs** (37 cross-edges)
- **system1 +2 dirs · GetBool** (34 cross-edges)
- **system1 +8 dirs** (34 cross-edges)
- **cmd/cq +34 dirs** (31 cross-edges)
- **system1 +10 dirs · Tick** (30 cross-edges)
- **system1 +15 dirs** (28 cross-edges)
- **db +17 dirs** (27 cross-edges)
- **blueprints +14 dirs** (19 cross-edges)
- **blueprints +9 dirs** (18 cross-edges)
- **agent +11 dirs** (15 cross-edges)
- **system1 +10 dirs · int32** (10 cross-edges)
- **system1 +5 dirs** (4 cross-edges)
- **system2 · NewChatSanitizer** (4 cross-edges)
- **agent +2 dirs · Put** (3 cross-edges)
- **system1 +7 dirs · After** (3 cross-edges)
- **db +2 dirs** (3 cross-edges)
- **system1 +3 dirs · ScoreChecks** (3 cross-edges)
- **system1 +2 dirs · EvaluateCircadianRoutine** (2 cross-edges)
- **system1 +1 dirs · TestCheckArmorySufficiency_Popu…** (2 cross-edges)
- **test/integration +1 dirs** (2 cross-edges)
- **system1 · TestRoadPavingSkill_Execute** (2 cross-edges)
- **system1 +3 dirs · PlanNextStep** (2 cross-edges)
- **system1 +7 dirs · Step** (2 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (2 cross-edges)
- **system1/htpda · runLog** (2 cross-edges)
- **system1 · detectBlockHazard** (1 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (1 cross-edges)
- **system1 · EvaluateHunger** (1 cross-edges)
- **memory +1 dirs · ParsePeerDialogueSummary** (1 cross-edges)
- **memory · FormatPromptContext** (1 cross-edges)
- **blueprints · ComputeExcavation** (1 cross-edges)
- **system1 +1 dirs · advanceStrategy** (1 cross-edges)
- **agent +1 dirs · RecordChronicle** (1 cross-edges)
- **system1/htpda +2 dirs** (1 cross-edges)
- **system1/plan +1 dirs** (1 cross-edges)
- **system1/plan · TestInvalidationAndReplan** (1 cross-edges)
- **system1 · TestCombatDefenseSkill_Precondi…** (1 cross-edges)
- **agent +1 dirs · RecordThought** (1 cross-edges)
- **system1/htpda +3 dirs** (1 cross-edges)
- **memory +1 dirs · SocketStatusResponse** (1 cross-edges)
- **agent +1 dirs · RecordDialogue** (1 cross-edges)
- **proto/v1 +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-397")
explore(operation:"context", task:"understand system1 +13 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
