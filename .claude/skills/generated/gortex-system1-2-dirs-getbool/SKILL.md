---
name: gortex-system1-2-dirs-getbool
description: "Work in the system1 +2 dirs · GetBool area — 591 symbols across 30 files (76% cohesion)"
---

# system1 +2 dirs · GetBool

591 symbols | 30 files | 76% cohesion

## When to Use

Use this skill when working on files in:
- `orchestrator-go/internal/eval/blueprint_evaluator_test.go`
- `orchestrator-go/internal/system1/activity_skills.go`
- `orchestrator-go/internal/system1/armory_skill.go`
- `orchestrator-go/internal/system1/blueprint_evaluator.go`
- `orchestrator-go/internal/system1/blueprint_evaluator_test.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/bootstrap_evaluator.go`
- `orchestrator-go/internal/system1/bootstrap_evaluator_test.go`
- `orchestrator-go/internal/system1/bootstrap_skills.go`
- `orchestrator-go/internal/system1/bootstrap_test.go`
- `orchestrator-go/internal/system1/construction_skill.go`
- `orchestrator-go/internal/system1/construction_skill_test.go`
- `orchestrator-go/internal/system1/directive.go`
- `orchestrator-go/internal/system1/directive_test.go`
- `orchestrator-go/internal/system1/facts.go`
- `orchestrator-go/internal/system1/facts_test.go`
- `orchestrator-go/internal/system1/foraging.go`
- `orchestrator-go/internal/system1/navigation_evaluator.go`
- `orchestrator-go/internal/system1/navigation_evaluator_test.go`
- `orchestrator-go/internal/system1/navigation_skills.go`
- `orchestrator-go/internal/system1/skills.go`
- `orchestrator-go/internal/system1/skills_test.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/stage_skills.go`
- `orchestrator-go/internal/system1/state.go`
- `orchestrator-go/internal/system1/vitals_evaluator.go`
- `orchestrator-go/internal/system1/vitals_evaluator_test.go`
- `orchestrator-go/internal/system1/vitals_skills.go`
- `orchestrator-go/internal/system1/vitals_skills_test.go`
- `orchestrator-go/test/smoke/libcontract_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `orchestrator-go/internal/eval/blueprint_evaluator_test.go` | reg, TestEval_BlueprintEvaluator_Integration, tmpDir, bp, t, ... |
| `orchestrator-go/internal/system1/activity_skills.go` | facts, Preconditions, facts, Preconditions, Preconditions, ... |
| `orchestrator-go/internal/system1/armory_skill.go` | facts, Preconditions |
| `orchestrator-go/internal/system1/blueprint_evaluator.go` | e, NewBlueprintEvaluator, bp, closure@46, cached |
| `orchestrator-go/internal/system1/blueprint_evaluator_test.go` | shelterBP, err, eval, TestBlueprintEvaluator_TaxonomyBOMAndFacts, tavernBP, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | profession, settled, IsPioneerNucleationLocked |
| `orchestrator-go/internal/system1/bootstrap_evaluator.go` | Category, SurvivalKitEvaluator, Name, NewShelterEvaluator, NewSurvivalKitEvaluator |
| `orchestrator-go/internal/system1/bootstrap_evaluator_test.go` | state, err, graph1, graph, graph2, ... |
| `orchestrator-go/internal/system1/bootstrap_skills.go` | Preconditions, coalCount, plankCount, stickCount, logCount, ... |
| `orchestrator-go/internal/system1/bootstrap_test.go` | TestPioneerGenesis_SettlementNucleationLifecycle, role, err, role, specializedRoles, ... |
| `orchestrator-go/internal/system1/construction_skill.go` | zoneName, ConstructionSkill, bpPurpose, OnComplete, facts, ... |
| `orchestrator-go/internal/system1/construction_skill_test.go` | TestConstructionSkill_RegistrationAndPreconditions, ok, reg, t, skill, ... |
| `orchestrator-go/internal/system1/directive.go` | NewDirectiveEvaluator |
| `orchestrator-go/internal/system1/directive_test.go` | gExpired, got, t, state, err, ... |
| `orchestrator-go/internal/system1/facts.go` | f, key, f, FactGraph, v, ... |
| `orchestrator-go/internal/system1/facts_test.go` | ok, t, fval, i, ok, ... |
| `orchestrator-go/internal/system1/foraging.go` | Preconditions, fl, ok, facts |
| `orchestrator-go/internal/system1/navigation_evaluator.go` | homeOriginSet, NewNavigationEvaluator, NavigationEvaluator, isEnclosed, routine, ... |
| `orchestrator-go/internal/system1/navigation_evaluator_test.go` | err, stateSleep, t, eval, ctxWithNodes, ... |
| `orchestrator-go/internal/system1/navigation_skills.go` | facts, Preconditions, facts, Preconditions, routine |
| `orchestrator-go/internal/system1/skills.go` | AgentID, PavingTracker, Frame, CivicDB, Config, ... |
| `orchestrator-go/internal/system1/skills_test.go` | facts, Preconditions |
| `orchestrator-go/internal/system1/spatial_index.go` | IsSpecializedProfession, prof, norm |
| `orchestrator-go/internal/system1/stage_skills.go` | ok, reg, si, skillCtx, needsIntents, ... |
| `orchestrator-go/internal/system1/state.go` | SetCivicPatrolActive, r, waypoints, i, p, ... |
| `orchestrator-go/internal/system1/vitals_evaluator.go` | ThreatEvaluator, Category, Category, NewThreatEvaluator, NewVitalsEvaluator, ... |
| `orchestrator-go/internal/system1/vitals_evaluator_test.go` | frameFull, t, ok, graphCritical, frameHostile, ... |
| `orchestrator-go/internal/system1/vitals_skills.go` | weaponSlot, hasShield, weaponSlot, weaponSlot, Execute, ... |
| `orchestrator-go/internal/system1/vitals_skills_test.go` | bedPos, state, skillCtxDawn, factsDawn, frameDawn, ... |
| `orchestrator-go/test/smoke/libcontract_smoke_test.go` | fg, TestSmoke_FactGraphPopulatedByRuntimeTick, sim, t, r, ... |

## Connected Communities

- **system1 +13 dirs** (66 cross-edges)
- **system1 +10 dirs · Tick** (33 cross-edges)
- **blueprints +9 dirs** (13 cross-edges)
- **db +17 dirs** (12 cross-edges)
- **system1 +20 dirs** (12 cross-edges)
- **cmd/cq +34 dirs** (7 cross-edges)
- **system1 +8 dirs** (6 cross-edges)
- **system1 +7 dirs · After** (5 cross-edges)
- **agent +11 dirs** (3 cross-edges)
- **system1 +14 dirs** (3 cross-edges)
- **system1 +1 dirs · RegisterDefaultEvaluatorsAndSki…** (3 cross-edges)
- **system1 +18 dirs** (3 cross-edges)
- **system1 +10 dirs · int32** (2 cross-edges)
- **system2 +13 dirs** (2 cross-edges)
- **system1 +3 dirs · ScoreChecks** (2 cross-edges)
- **test/smoke +2 dirs** (2 cross-edges)
- **system1 · EvaluateHunger** (2 cross-edges)
- **system1 · TestRoadPavingSkill_Execute** (1 cross-edges)
- **agent +15 dirs** (1 cross-edges)
- **system1 · TestInfrastructureEvaluator_Reg…** (1 cross-edges)
- **blueprints +14 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-242")
explore(operation:"context", task:"understand system1 +2 dirs · GetBool", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
