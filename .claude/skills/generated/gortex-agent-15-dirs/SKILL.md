---
name: gortex-agent-15-dirs
description: "Work in the agent +15 dirs area — 590 symbols across 28 files (79% cohesion)"
---

# agent +15 dirs

590 symbols | 28 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::dep:google.golang.org/grpc`
- `external-call::dep:google.golang.org/grpc/credentials/insecure`
- `external-call::dep:google.golang.org/grpc/health`
- `external-call::dep:google.golang.org/grpc/health/grpc_health_v1`
- `external-call::dep:google.golang.org/grpc/metadata`
- `external-call::dep:google.golang.org/grpc/status`
- `external-call::dep:google.golang.org/grpc/test/bufconn`
- `orchestrator-go/cmd/civquest-agent/main_test.go`
- `orchestrator-go/cmd/cq/admin_client.go`
- `orchestrator-go/cmd/cq/cq_extended_test.go`
- `orchestrator-go/internal/agent/permadeath_test.go`
- `orchestrator-go/internal/agent/recipe_catalog.go`
- `orchestrator-go/internal/agent/recipe_catalog_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/bridge/client.go`
- `orchestrator-go/internal/bridge/client_test.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/proto/v1/civquest_grpc.pb.go`
- `orchestrator-go/internal/system1/recipe_graph_state.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/live_server_test.go`
- `orchestrator-go/test/integration/playtest_scenarios_test.go`
- `orchestrator-go/test/smoke/libcontract_smoke_test.go`
- `orchestrator-go/test/smoke/survival_smoke_test.go`
- `proto/civquest/v1/civquest.proto`

## Key Files

| File | Symbols |
|------|---------|
| `` | new, Listen, subtle, ConstantTimeCompare |
| `external-call::dep:google.golang.org/grpc` | google.golang.org/grpc |
| `external-call::dep:google.golang.org/grpc/credentials/insecure` | google.golang.org/grpc/credentials/insecure |
| `external-call::dep:google.golang.org/grpc/health` | google.golang.org/grpc/health |
| `external-call::dep:google.golang.org/grpc/health/grpc_health_v1` | google.golang.org/grpc/health/grpc_health_v1 |
| `external-call::dep:google.golang.org/grpc/metadata` | google.golang.org/grpc/metadata |
| `external-call::dep:google.golang.org/grpc/status` | google.golang.org/grpc/status |
| `external-call::dep:google.golang.org/grpc/test/bufconn` | google.golang.org/grpc/test/bufconn |
| `orchestrator-go/cmd/civquest-agent/main_test.go` | sendDead, sendDead, s, err, t, ... |
| `orchestrator-go/cmd/cq/admin_client.go` | ctx, ExportRecipeGraph, client, req, sharedKey, ... |
| `orchestrator-go/cmd/cq/cq_extended_test.go` | err, out, err, target, despawnResp, ... |
| `orchestrator-go/internal/agent/permadeath_test.go` | closure@497, stream, permadeathMockBridgeServer, intent, err, ... |
| `orchestrator-go/internal/agent/recipe_catalog.go` | err, cancel, ctx, callCtx, syncRecipeGraph, ... |
| `orchestrator-go/internal/agent/recipe_catalog_test.go` | client, ctx, UnimplementedCivQuestBridgeServiceServer, lis, rt, ... |
| `orchestrator-go/internal/agent/runtime.go` | StreamConnector |
| `orchestrator-go/internal/agent/runtime_test.go` | mockBridgeServer, receivedIntents, ConnectAgent, ctx, stream, ... |
| `orchestrator-go/internal/bridge/client.go` | conn, ConnectAgent, ExportRecipeGraph, dialOpts, opts, ... |
| `orchestrator-go/internal/bridge/client_test.go` | frame, setup, UnimplementedCivQuestBridgeServiceServer, cancel, client, ... |
| `orchestrator-go/internal/governor/reproduction.go` | s, SetSpawner, EntitySpawner |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | ExportRecipeRequest, TimeoutTicks, Intents, Recipes, Reset, ... |
| `orchestrator-go/internal/proto/v1/civquest_grpc.pb.go` | srv, srv, cc, err, in, ... |
| `orchestrator-go/internal/system1/recipe_graph_state.go` | RecipeGraph |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | err, inMemBridgeStream, Send, ctx, closed, ... |
| `orchestrator-go/test/integration/live_server_test.go` | sharedKey, err, intent, ok, err, ... |
| `orchestrator-go/test/integration/playtest_scenarios_test.go` | outputDir, reportPath, lis, client, err, ... |
| `orchestrator-go/test/smoke/libcontract_smoke_test.go` | closure@36, steps, got, err, closure@131, ... |
| `orchestrator-go/test/smoke/survival_smoke_test.go` | err, ident, id, sim, cfg, ... |
| `proto/civquest/v1/civquest.proto` | ConnectAgent, SpawnAgentEntity, ExportRecipeGraph, DespawnAgentEntity, CivQuestBridgeService |

## Connected Communities

- **cmd/cq +34 dirs** (27 cross-edges)
- **db +17 dirs** (25 cross-edges)
- **system1 +20 dirs** (14 cross-edges)
- **system1 +15 dirs** (9 cross-edges)
- **agent +11 dirs** (9 cross-edges)
- **system1 +14 dirs** (8 cross-edges)
- **system1 +8 dirs** (8 cross-edges)
- **system1 +10 dirs · Tick** (5 cross-edges)
- **blueprints +9 dirs** (4 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (4 cross-edges)
- **system2 +13 dirs** (4 cross-edges)
- **system1 +3 dirs · PlanNextStep** (4 cross-edges)
- **system1 +18 dirs** (2 cross-edges)
- **system1 +7 dirs · After** (2 cross-edges)
- **system1 +5 dirs** (2 cross-edges)
- **test/smoke +2 dirs** (2 cross-edges)
- **system1 +13 dirs** (2 cross-edges)
- **system1 +10 dirs · int32** (2 cross-edges)
- **protobuf/runtime +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-164")
explore(operation:"context", task:"understand agent +15 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
