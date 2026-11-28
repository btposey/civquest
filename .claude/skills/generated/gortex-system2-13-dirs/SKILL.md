---
name: gortex-system2-13-dirs
description: "Work in the system2 +13 dirs area — 1669 symbols across 48 files (74% cohesion)"
---

# system2 +13 dirs

1669 symbols | 48 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/danger_sync_test.go`
- `orchestrator-go/internal/agent/debuglog.go`
- `orchestrator-go/internal/agent/diaglog.go`
- `orchestrator-go/internal/agent/directive_runtime_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/strategy_test.go`
- `orchestrator-go/internal/daemon/supervisor.go`
- `orchestrator-go/internal/inference/gateway.go`
- `orchestrator-go/internal/inference/gateway_test.go`
- `orchestrator-go/internal/inference/proxy.go`
- `orchestrator-go/internal/roles/agrarian/specialization_test.go`
- `orchestrator-go/internal/studio/server.go`
- `orchestrator-go/internal/studio/server_test.go`
- `orchestrator-go/internal/system1/facts.go`
- `orchestrator-go/internal/system1/ladder_descent.go`
- `orchestrator-go/internal/system1/plan/catalog_test.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/strategy.go`
- `orchestrator-go/internal/system1/vertical/escape.go`
- `orchestrator-go/internal/system1/vertical/escape_test.go`
- `orchestrator-go/internal/system1/vertical/vertical.go`
- `orchestrator-go/internal/system2/architect.go`
- `orchestrator-go/internal/system2/architect_test.go`
- `orchestrator-go/internal/system2/chronicler.go`
- `orchestrator-go/internal/system2/chronicler_test.go`
- `orchestrator-go/internal/system2/client.go`
- `orchestrator-go/internal/system2/client_test.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/contemplation_test.go`
- `orchestrator-go/internal/system2/dialogue.go`
- `orchestrator-go/internal/system2/dialogue_test.go`
- `orchestrator-go/internal/system2/governor_test.go`
- `orchestrator-go/internal/system2/reasoning_test.go`
- `orchestrator-go/internal/system2/sanitizer_test.go`
- `orchestrator-go/internal/system2/toponymy.go`
- `orchestrator-go/internal/system2/toponymy_test.go`
- `orchestrator-go/internal/system2/types.go`
- `orchestrator-go/internal/viewer/server.go`
- `orchestrator-go/internal/xdg/config.go`
- `orchestrator-go/internal/xdg/config_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`
- `orchestrator-go/test/integration/gateway_smoke_test.go`
- `orchestrator-go/test/integration/trading_smoke_test.go`
- `orchestrator-go/test/smoke/libcontract_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | http, As, LoadInt64, httptest, close, ... |
| `orchestrator-go/internal/agent/danger_sync_test.go` | closure@22, second, got, TestDanger_SharedWithTheClan, t, ... |
| `orchestrator-go/internal/agent/debuglog.go` | Close |
| `orchestrator-go/internal/agent/diaglog.go` | closure@64, traceModelCalls, debugLog, client |
| `orchestrator-go/internal/agent/directive_runtime_test.go` | diagSvc, r, llmServer, tmpDir, tick, ... |
| `orchestrator-go/internal/agent/runtime.go` | err, data, now, data, resp, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | rt, err, TestRuntime_GracefulShutdownWithoutWaitGroupPanic, st, foundReflective, ... |
| `orchestrator-go/internal/agent/strategy_test.go` | waitFor, what, closure@88, closure@102, closure@85, ... |
| `orchestrator-go/internal/daemon/supervisor.go` | startInferenceGateway, slots, gw, err, closure@1121, ... |
| `orchestrator-go/internal/inference/gateway.go` | w, Close |
| `orchestrator-go/internal/inference/gateway_test.go` | release, c, closure@28, hold, closure@148, ... |
| `orchestrator-go/internal/inference/proxy.go` | gw, k, vs, prio, hc, ... |
| `orchestrator-go/internal/roles/agrarian/specialization_test.go` | mems, agentDB, t, err, err, ... |
| `orchestrator-go/internal/studio/server.go` | register, err, handleStatic, cleanPath, cleanPath, ... |
| `orchestrator-go/internal/studio/server_test.go` | foundCellarMinus2, srvURL, err, llmResp, bom, ... |
| `orchestrator-go/internal/system1/facts.go` | fact, Set |
| `orchestrator-go/internal/system1/ladder_descent.go` | listed, safeDrop, solid, dx, drop, ... |
| `orchestrator-go/internal/system1/plan/catalog_test.go` | t, what, within, d, start, ... |
| `orchestrator-go/internal/system1/state.go` | ClearStrategicDirective |
| `orchestrator-go/internal/system1/strategy.go` | StrategyRecord |
| `orchestrator-go/internal/system1/vertical/escape.go` | DX, dz, solid, next, dx, ... |
| `orchestrator-go/internal/system1/vertical/escape_test.go` | closure@12, closure@8, t, at, wall, ... |
| `orchestrator-go/internal/system1/vertical/vertical.go` | dx, dz, SolidFunc, Add, dy |
| `orchestrator-go/internal/system2/architect.go` | chatResp, Facts, TargetPurpose, ctx, sysPrompt, ... |
| `orchestrator-go/internal/system2/architect_test.go` | server, err, baseBP, TestArchitect_Service_GenerateDerivative, bp, ... |
| `orchestrator-go/internal/system2/chronicler.go` | client, NewChroniclerService |
| `orchestrator-go/internal/system2/chronicler_test.go` | j, page, server, err, resolver, ... |
| `orchestrator-go/internal/system2/client.go` | input, maxConcurrent, err, messages, CompleteStructuredWithClient, ... |
| `orchestrator-go/internal/system2/client_test.go` | TestClient_CreateEmbedding, server, server, client, client, ... |
| `orchestrator-go/internal/system2/companion.go` | closure@174, Close |
| `orchestrator-go/internal/system2/contemplation.go` | ledger, resp, WithFactGraph, ledger, client, ... |
| `orchestrator-go/internal/system2/contemplation_test.go` | closure@719, ledger, client, t, server, ... |
| `orchestrator-go/internal/system2/dialogue.go` | text, rep, ReputationDB, WithOwnedReputation, Client, ... |
| `orchestrator-go/internal/system2/dialogue_test.go` | agentDBDir, res, closure@345, sysContent, req, ... |
| `orchestrator-go/internal/system2/governor_test.go` | maxObserved, gov, ctx, wg, TestGovernor_ConcurrencyLimit, ... |
| `orchestrator-go/internal/system2/reasoning_test.go` | srv, c, err, TestStructuredRequestSuppressesReasoning, t, ... |
| `orchestrator-go/internal/system2/sanitizer_test.go` | handler, svc, handler, cleanup, TestDialogueService_PromptInjectionBlocked_NoLLMCall, ... |
| `orchestrator-go/internal/system2/toponymy.go` | ToponymyService, NewToponymyService, client, client |
| `orchestrator-go/internal/system2/toponymy_test.go` | err, client, err, ctx, t, ... |
| `orchestrator-go/internal/system2/types.go` | Error, ChatCompletionRequest, APIError, ReasoningContent, Content, ... |
| `orchestrator-go/internal/viewer/server.go` | w, reqPath, stat, err, idxErr, ... |
| `orchestrator-go/internal/xdg/config.go` | RequestTimeoutSeconds, InferenceGovernor, InferenceGovernorConfig, Model, CreativeTemperature, ... |
| `orchestrator-go/internal/xdg/config_test.go` | closure@133, closure@168, err, closure@203, closure@182, ... |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | calls, goal, srv, client, err, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | srv, action, target, client, err, ... |
| `orchestrator-go/test/integration/gateway_smoke_test.go` | wg, gw, st, slots, enqueue, ... |
| `orchestrator-go/test/integration/trading_smoke_test.go` | r, res, req, rt, err, ... |
| `orchestrator-go/test/smoke/libcontract_smoke_test.go` | reached, gov, closure@260, mk, wg, ... |

## Entry Points

- `orchestrator-go/internal/agent/strategy_test.go::TestRuntime_NightProposalAppliesAtDawnAndSurvivesRestart`

## Connected Communities

- **db +17 dirs** (160 cross-edges)
- **cmd/cq +34 dirs** (122 cross-edges)
- **system1 +20 dirs** (73 cross-edges)
- **agent +11 dirs** (49 cross-edges)
- **system1 +14 dirs** (46 cross-edges)
- **system1 +13 dirs** (34 cross-edges)
- **system1 +7 dirs · After** (29 cross-edges)
- **inference +1 dirs** (18 cross-edges)
- **blueprints +9 dirs** (16 cross-edges)
- **system1 +10 dirs · Tick** (12 cross-edges)
- **system1 +3 dirs · ScoreChecks** (11 cross-edges)
- **system2 · TestGovernor_Lifecycle** (9 cross-edges)
- **system1 +18 dirs** (7 cross-edges)
- **system1 +15 dirs** (7 cross-edges)
- **system1 +8 dirs** (7 cross-edges)
- **system1 +10 dirs · int32** (6 cross-edges)
- **blueprints +14 dirs** (5 cross-edges)
- **system1 +5 dirs** (4 cross-edges)
- **studio +1 dirs** (3 cross-edges)
- **inference** (3 cross-edges)
- **system1 · Snapshot** (2 cross-edges)
- **agent +15 dirs** (2 cross-edges)
- **db +1 dirs · GenerateToponym** (2 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (2 cross-edges)
- **db · TestLandmarksDB_CRUDAndNearestQ…** (2 cross-edges)
- **system1 +1 dirs · advanceStrategy** (2 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (1 cross-edges)
- **test/integration · TestIntegration_Trading_System1…** (1 cross-edges)
- **memory · TestPipeline_ThreadSafeSettersA…** (1 cross-edges)
- **system1 · Intents** (1 cross-edges)
- **system1 +2 dirs · GetBool** (1 cross-edges)
- **db +2 dirs** (1 cross-edges)
- **system1 · TestTaskSubroutine_GenericPhase…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-409")
explore(operation:"context", task:"understand system2 +13 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"orchestrator-go/internal/agent/strategy_test.go::TestRuntime_NightProposalAppliesAtDawnAndSurvivesRestart"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
