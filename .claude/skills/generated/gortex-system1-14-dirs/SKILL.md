---
name: gortex-system1-14-dirs
description: "Work in the system1 +14 dirs area — 771 symbols across 46 files (65% cohesion)"
---

# system1 +14 dirs

771 symbols | 46 files | 65% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `orchestrator-go/cmd/cq/cq_extended_test.go`
- `orchestrator-go/cmd/cq/cq_test.go`
- `orchestrator-go/cmd/cq/studio_test.go`
- `orchestrator-go/cmd/cq/viewer_test.go`
- `orchestrator-go/internal/agent/peer_dialogue.go`
- `orchestrator-go/internal/blueprints/bom.go`
- `orchestrator-go/internal/blueprints/prompt_test.go`
- `orchestrator-go/internal/bridge/discovery.go`
- `orchestrator-go/internal/bridge/discovery_test.go`
- `orchestrator-go/internal/eval/playtest_sim.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/memory/resilient_embedder.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping.go`
- `orchestrator-go/internal/roles/agrarian/sharecropping_test.go`
- `orchestrator-go/internal/roles/tavern/tavern.go`
- `orchestrator-go/internal/server/manager.go`
- `orchestrator-go/internal/server/manager_test.go`
- `orchestrator-go/internal/studio/server.go`
- `orchestrator-go/internal/system1/armory.go`
- `orchestrator-go/internal/system1/bed_claim.go`
- `orchestrator-go/internal/system1/bootstrap.go`
- `orchestrator-go/internal/system1/bootstrap_test.go`
- `orchestrator-go/internal/system1/confidence.go`
- `orchestrator-go/internal/system1/confidence_test.go`
- `orchestrator-go/internal/system1/emergency_blockhazard.go`
- `orchestrator-go/internal/system1/emergency_hazards.go`
- `orchestrator-go/internal/system1/needs.go`
- `orchestrator-go/internal/system1/paving.go`
- `orchestrator-go/internal/system1/recover_activity_test.go`
- `orchestrator-go/internal/system1/recover_blocks.go`
- `orchestrator-go/internal/system1/refused_breaks.go`
- `orchestrator-go/internal/system1/shelter.go`
- `orchestrator-go/internal/system1/shelter_activity.go`
- `orchestrator-go/internal/system1/shelter_material.go`
- `orchestrator-go/internal/system1/shelter_test.go`
- `orchestrator-go/internal/system1/spatial_index.go`
- `orchestrator-go/internal/system1/spatial_index_test.go`
- `orchestrator-go/internal/system1/task.go`
- `orchestrator-go/internal/system1/trade_evaluator.go`
- `orchestrator-go/internal/system2/architect_test.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/dialogue_test.go`
- `orchestrator-go/internal/system2/sanitizer_test.go`
- `orchestrator-go/test/integration/congregation_and_system2_regression_test.go`
- `orchestrator-go/test/integration/explorer_horizon_loop_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ToLower, Cut, Contains, Sscanf, Index |
| `orchestrator-go/cmd/cq/cq_extended_test.go` | mockServer, t, out, err, closure@267, ... |
| `orchestrator-go/cmd/cq/cq_test.go` | out, tmpDir, out, out, err, ... |
| `orchestrator-go/cmd/cq/studio_test.go` | err, outBp, TestCivctl_Studio_Commands, err, t, ... |
| `orchestrator-go/cmd/cq/viewer_test.go` | err, t, outViewer, TestCivctl_Viewer_Commands, err, ... |
| `orchestrator-go/internal/agent/peer_dialogue.go` | kw, isPeerHazardAlert, peerChatBypassesCooldown, msg, lower, ... |
| `orchestrator-go/internal/blueprints/bom.go` | norm, basePriority, calculateQuotaPriority, basePriority, basePriority, ... |
| `orchestrator-go/internal/blueprints/prompt_test.go` | t, bp, TestPrompt_FormatASCIISlices_Basic, formatted |
| `orchestrator-go/internal/bridge/discovery.go` | maskedKey, String, maskedKey |
| `orchestrator-go/internal/bridge/discovery_test.go` | metaWithoutKey, nilMeta, metaWithKey, str, TestServerMetaStringMasking, ... |
| `orchestrator-go/internal/eval/playtest_sim.go` | hazardUnderfoot, id, k |
| `orchestrator-go/internal/governor/reproduction.go` | isFoodItem, ok, itemID, lower, a, ... |
| `orchestrator-go/internal/memory/resilient_embedder.go` | err, ctx, input, err, vec, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping.go` | stateString, IsCropMature, blockID, blockID, id, ... |
| `orchestrator-go/internal/roles/agrarian/sharecropping_test.go` | msg, chestPos, bounds, t, TestGenerateProposalMessage |
| `orchestrator-go/internal/roles/tavern/tavern.go` | rumorID, abundance, h, isResource, blocks, ... |
| `orchestrator-go/internal/server/manager.go` | OnlineMode, Gamemode, DefaultSetupOptions, cmdline, Motd, ... |
| `orchestrator-go/internal/server/manager_test.go` | t, opts, opts, err, r, ... |
| `orchestrator-go/internal/studio/server.go` | length, logBlock, purpose, length, name, ... |
| `orchestrator-go/internal/system1/armory.go` | ironCount, inspectArmoryMaterials, cobbleCount, it, featherCount, ... |
| `orchestrator-go/internal/system1/bed_claim.go` | frame, d, ok, k, props, ... |
| `orchestrator-go/internal/system1/bootstrap.go` | inventory, class, firstPlankID, id, firstLogID, ... |
| `orchestrator-go/internal/system1/bootstrap_test.go` | TestInspectBootstrapInventory_CoalAndCharcoal, inv, t |
| `orchestrator-go/internal/system1/confidence.go` | entity, idx, id, score, entity, ... |
| `orchestrator-go/internal/system1/confidence_test.go` | hasWeapon, TestScanInventoryCombatItems, hasShield, hasWeapon, inv, ... |
| `orchestrator-go/internal/system1/emergency_blockhazard.go` | id, no, yes, isSuffocatingBlock, id |
| `orchestrator-go/internal/system1/emergency_hazards.go` | id, isBlockFluid, id, id, id, ... |
| `orchestrator-go/internal/system1/needs.go` | info, ok, FoodItemInfo, Harmful, Nutrition, ... |
| `orchestrator-go/internal/system1/paving.go` | blockID, idx, id, id, isAlreadyPaved |
| `orchestrator-go/internal/system1/recover_activity_test.go` | TestRecover_PlantsAreNotObstructions, t, want, id, got |
| `orchestrator-go/internal/system1/recover_blocks.go` | id, idx, s, s, IsDiggableObstruction |
| `orchestrator-go/internal/system1/refused_breaks.go` | reason, isBreakFailure |
| `orchestrator-go/internal/system1/shelter.go` | pos, id, frame, hasVisibleHabitationAt, b |
| `orchestrator-go/internal/system1/shelter_activity.go` | hasShelterMaterials, b, ctx, inv, id |
| `orchestrator-go/internal/system1/shelter_material.go` | reason, r, isPlacementFailure |
| `orchestrator-go/internal/system1/shelter_test.go` | i, minY, minX, intent, minY, ... |
| `orchestrator-go/internal/system1/spatial_index.go` | CategorizeBlockID, name, idx, id, blockID, ... |
| `orchestrator-go/internal/system1/spatial_index_test.go` | tc, TestCategorizeBlockID, t, gotOK, cases, ... |
| `orchestrator-go/internal/system1/task.go` | isWoodDropEntity, e, name |
| `orchestrator-go/internal/system1/trade_evaluator.go` | baseVal, baseVal, rationale, scarcityMult, val, ... |
| `orchestrator-go/internal/system2/architect_test.go` | err, TestArchitect_PromptGeneration, req, userPrompt, t, ... |
| `orchestrator-go/internal/system2/contemplation.go` | isFoodItemIdentifier, lower, itemID, term |
| `orchestrator-go/internal/system2/dialogue_test.go` | t, section, TestFormatSensoryEnvironmentSection_RelativeLocationAndGoals, v |
| `orchestrator-go/internal/system2/sanitizer_test.go` | closure@457, closure@464, TestSafeInCharacterRejection, TestValidateOutput_CleanOutputWithStrayTokens, t, ... |
| `orchestrator-go/test/integration/congregation_and_system2_regression_test.go` | runtime, activeBatch, pendingBatches, recipesByID, chosenID, ... |
| `orchestrator-go/test/integration/explorer_horizon_loop_test.go` | ci, visitedPositions, count, norm, navStallTarget, ... |

## Connected Communities

- **cmd/cq +34 dirs** (24 cross-edges)
- **system1 +8 dirs** (21 cross-edges)
- **system1 +13 dirs** (21 cross-edges)
- **system1 +5 dirs** (18 cross-edges)
- **system2 +13 dirs** (13 cross-edges)
- **system1 +20 dirs** (11 cross-edges)
- **db +17 dirs** (10 cross-edges)
- **system1 +10 dirs · int32** (9 cross-edges)
- **system1 +18 dirs** (9 cross-edges)
- **system1 +15 dirs** (8 cross-edges)
- **blueprints +9 dirs** (5 cross-edges)
- **blueprints +14 dirs** (3 cross-edges)
- **system2 · NewChatSanitizer** (2 cross-edges)
- **system1 · CalculateGearMultiplier** (1 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (1 cross-edges)
- **system1 +2 dirs · GetBool** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-404")
explore(operation:"context", task:"understand system1 +14 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
