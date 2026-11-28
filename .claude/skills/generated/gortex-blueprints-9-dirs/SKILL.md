---
name: gortex-blueprints-9-dirs
description: "Work in the blueprints +9 dirs area — 856 symbols across 38 files (60% cohesion)"
---

# blueprints +9 dirs

856 symbols | 38 files | 60% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/blueprints/blueprint.go`
- `orchestrator-go/internal/blueprints/blueprint_test.go`
- `orchestrator-go/internal/blueprints/bom.go`
- `orchestrator-go/internal/blueprints/bom_test.go`
- `orchestrator-go/internal/blueprints/library.go`
- `orchestrator-go/internal/blueprints/quadrant.go`
- `orchestrator-go/internal/blueprints/taxonomy.go`
- `orchestrator-go/internal/blueprints/taxonomy_test.go`
- `orchestrator-go/internal/blueprints/voxel.go`
- `orchestrator-go/internal/blueprints/voxel_test.go`
- `orchestrator-go/internal/eval/detectors.go`
- `orchestrator-go/internal/eval/harness.go`
- `orchestrator-go/internal/eval/synthetic_world.go`
- `orchestrator-go/internal/eval/system1_harness.go`
- `orchestrator-go/internal/eval/timewarp.go`
- `orchestrator-go/internal/genetics/genetics.go`
- `orchestrator-go/internal/roles/caravan/caravan.go`
- `orchestrator-go/internal/roles/caravan/caravan_test.go`
- `orchestrator-go/internal/system1/blueprint_evaluator.go`
- `orchestrator-go/internal/system1/construction_skill.go`
- `orchestrator-go/internal/system1/construction_skill_test.go`
- `orchestrator-go/internal/system1/diag.go`
- `orchestrator-go/internal/system1/evaluator.go`
- `orchestrator-go/internal/system1/habit_trails.go`
- `orchestrator-go/internal/system1/paving.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/skills.go`
- `orchestrator-go/internal/system2/architect.go`
- `orchestrator-go/internal/system2/architect_test.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/system2/dialogue_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/llm_harness_test.go`
- `orchestrator-go/test/integration/system1_harness_test.go`
- `orchestrator-go/test/smoke/libcontract_smoke_test.go`
- `orchestrator-go/test/smoke/settlement_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | RemoveAll, make, url, Strings, Parse |
| `orchestrator-go/internal/agent/runtime_test.go` | newMockBridgeServer |
| `orchestrator-go/internal/blueprints/blueprint.go` | Layer, Version, w, layers, cleanType, ... |
| `orchestrator-go/internal/blueprints/blueprint_test.go` | TestBlueprint_MultiBlockBOMAccounting, t, bp, bom |
| `orchestrator-go/internal/blueprints/bom.go` | totalAvail, availQty, missing, normalizedAvailable, ComputeBOMReport, ... |
| `orchestrator-go/internal/blueprints/bom_test.go` | required, TestBOM_SatisfiedWhenStockSufficient, report, t, report, ... |
| `orchestrator-go/internal/blueprints/library.go` | i, layers, h, layers, createLoreLibrary, ... |
| `orchestrator-go/internal/blueprints/quadrant.go` | cc, vm, Tracker, IsComplete, Matrix, ... |
| `orchestrator-go/internal/blueprints/taxonomy.go` | totalAvailable, needed, satisfied, surplus, needed, ... |
| `orchestrator-go/internal/blueprints/taxonomy_test.go` | satisfied, TestTaxonomy_EvaluateTaxonomyBOM, t, surplus, bom, ... |
| `orchestrator-go/internal/blueprints/voxel.go` | idx, ToBlueprint, nextIdx, style, idx, ... |
| `orchestrator-go/internal/blueprints/voxel_test.go` | count, k, count, err, vm, ... |
| `orchestrator-go/internal/eval/detectors.go` | NewFSMOscillationDetector, NewNavigationStallDetector, FSMOscillationDetector, placements, WindowTicks, ... |
| `orchestrator-go/internal/eval/harness.go` | RunSuite, trials, sc, TrialsPerScenario, cfg, ... |
| `orchestrator-go/internal/eval/synthetic_world.go` | k, k, Clone, clone, blockID, ... |
| `orchestrator-go/internal/eval/system1_harness.go` | trials, trials, RunSystem1Suite, samples, trialDir, ... |
| `orchestrator-go/internal/eval/timewarp.go` | rt, err, attachFSMObserver, NewTimeWarpSimulation, agentDB, ... |
| `orchestrator-go/internal/genetics/genetics.go` | k, k, valA, valB, keys, ... |
| `orchestrator-go/internal/roles/caravan/caravan.go` | id, n2, pathRev, u, prev, ... |
| `orchestrator-go/internal/roles/caravan/caravan_test.go` | nodes, err, route, TestPlanPavedRoute, edgesNoPaved, ... |
| `orchestrator-go/internal/system1/blueprint_evaluator.go` | p, missingList, err, missingFact, closure@313, ... |
| `orchestrator-go/internal/system1/construction_skill.go` | NewConstructionSkill, skill, coord |
| `orchestrator-go/internal/system1/construction_skill_test.go` | ctx, err, stateA, bState, stateB, ... |
| `orchestrator-go/internal/system1/diag.go` | out, n, id, out, totals, ... |
| `orchestrator-go/internal/system1/evaluator.go` | PassProbability, d, sb, status, MinScore, ... |
| `orchestrator-go/internal/system1/habit_trails.go` | out, w, Waypoints, i |
| `orchestrator-go/internal/system1/paving.go` | threshold, capacity, threshold, Clear, capacity, ... |
| `orchestrator-go/internal/system1/shelter_activity.go` | ConstructionLocal, Index |
| `orchestrator-go/internal/system1/skills.go` | Reset, NewEngineRegistry |
| `orchestrator-go/internal/system2/architect.go` | Dimensions, err, row, bp, err, ... |
| `orchestrator-go/internal/system2/architect_test.go` | jsonResponse, TestArchitect_ParseArchitecturalDerivative_SubterraneanBasement, t, bp, err, ... |
| `orchestrator-go/internal/system2/companion.go` | copyRel, SetRelationshipInMemory, rel |
| `orchestrator-go/internal/system2/dialogue_test.go` | vec, input, CreateEmbedding, ctx |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | onBatch, newInMemBridgeStream, ctx |
| `orchestrator-go/test/integration/llm_harness_test.go` | model, u, s, isEndpointReachable, r, ... |
| `orchestrator-go/test/integration/system1_harness_test.go` | t, TestSystem1ImpulseAgentHarness_ProbabilisticEvaluator, r, allPassed, reports, ... |
| `orchestrator-go/test/smoke/libcontract_smoke_test.go` | err, civicDB, state, bp, frame, ... |
| `orchestrator-go/test/smoke/settlement_smoke_test.go` | b, k, skill, builders, err, ... |

## Connected Communities

- **system1 +20 dirs** (49 cross-edges)
- **db +17 dirs** (45 cross-edges)
- **system1 +15 dirs** (26 cross-edges)
- **cmd/cq +34 dirs** (26 cross-edges)
- **system1 +13 dirs** (19 cross-edges)
- **system1 +10 dirs · Tick** (16 cross-edges)
- **system1 +18 dirs** (8 cross-edges)
- **system1 +8 dirs** (8 cross-edges)
- **system2 +13 dirs** (6 cross-edges)
- **system1 +2 dirs · GetBool** (5 cross-edges)
- **system1 +10 dirs · int32** (5 cross-edges)
- **agent +11 dirs** (5 cross-edges)
- **blueprints +1 dirs · Execute** (5 cross-edges)
- **blueprints +14 dirs** (5 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (4 cross-edges)
- **system1 +14 dirs** (4 cross-edges)
- **system1 +5 dirs** (3 cross-edges)
- **db +2 dirs** (2 cross-edges)
- **blueprints · ResolveInSituBlock** (2 cross-edges)
- **system1 +7 dirs · After** (2 cross-edges)
- **test/smoke +2 dirs** (2 cross-edges)
- **system1 +3 dirs · ScoreChecks** (2 cross-edges)
- **blueprints · ComputeExcavation** (1 cross-edges)
- **genetics +3 dirs** (1 cross-edges)
- **agent +15 dirs** (1 cross-edges)
- **agent +1 dirs · boolToScore** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-169")
explore(operation:"context", task:"understand blueprints +9 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
