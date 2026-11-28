---
name: gortex-system1-7-dirs-after
description: "Work in the system1 +7 dirs · After area — 473 symbols across 16 files (61% cohesion)"
---

# system1 +7 dirs · After

473 symbols | 16 files | 61% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/civquest-agent/main_test.go`
- `orchestrator-go/internal/agent/inventory.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/daemon/supervisor.go`
- `orchestrator-go/internal/launcher/launcher.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/system1/activity_managed.go`
- `orchestrator-go/internal/system1/kernel_adapter.go`
- `orchestrator-go/internal/system1/paving.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/live_server_test.go`
- `orchestrator-go/test/integration/trading_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | TempDir, After, CommandContext, WithCancel |
| `orchestrator-go/cmd/civquest-agent/main_test.go` | ctx, serverAddr, stdout, t, resolver, ... |
| `orchestrator-go/internal/agent/inventory.go` | cache, Items, ReadInventoryCache, targetPath, InventoryCache, ... |
| `orchestrator-go/internal/agent/runtime.go` | DialogueService, LastProcessedSequenceID, PavingTracker |
| `orchestrator-go/internal/agent/runtime_test.go` | err, client, clearedCache, conn, gotAttackReflex, ... |
| `orchestrator-go/internal/daemon/supervisor.go` | StdoutPipe, Restarting, proc, w, mu, ... |
| `orchestrator-go/internal/launcher/launcher.go` | Kill |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | GetPlaceSignpost, GetTradeResponse, x, x, x, ... |
| `orchestrator-go/internal/system1/activity_managed.go` | cancel |
| `orchestrator-go/internal/system1/kernel_adapter.go` | in, isEatIntent |
| `orchestrator-go/internal/system1/paving.go` | SetThreshold, threshold, threshold |
| `orchestrator-go/internal/system1/runtime_state.go` | LastProcessedSeqID |
| `orchestrator-go/internal/system1/state.go` | GetPavingTracker |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | close |
| `orchestrator-go/test/integration/live_server_test.go` | err, ctx, runProductionAgentBinaryProbe, meta, agentBin, ... |
| `orchestrator-go/test/integration/trading_smoke_test.go` | rt, t, tr, tradeIntentFrom, deadline |

## Entry Points

- `orchestrator-go/internal/agent/runtime_test.go::TestRuntime_AsynchronousDialogueDispatch`

## Connected Communities

- **agent +11 dirs** (60 cross-edges)
- **cmd/cq +34 dirs** (57 cross-edges)
- **system2 +13 dirs** (44 cross-edges)
- **db +17 dirs** (38 cross-edges)
- **blueprints +9 dirs** (21 cross-edges)
- **system1 +10 dirs · Tick** (17 cross-edges)
- **agent +15 dirs** (9 cross-edges)
- **system1 +3 dirs · ScoreChecks** (8 cross-edges)
- **system1 +20 dirs** (8 cross-edges)
- **system1 +18 dirs** (7 cross-edges)
- **system1 +14 dirs** (5 cross-edges)
- **agent +2 dirs · Put** (4 cross-edges)
- **system1 +13 dirs** (2 cross-edges)
- **db · TestLandmarksDB_CRUDAndNearestQ…** (2 cross-edges)
- **agent +1 dirs · TestIntegration_Reflex_CreeperF…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-408")
explore(operation:"context", task:"understand system1 +7 dirs · After", format:"gcx")
relations(operation:"usages", target:{symbol:"orchestrator-go/internal/agent/runtime_test.go::TestRuntime_AsynchronousDialogueDispatch"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
