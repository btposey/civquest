---
name: gortex-db-17-dirs
description: "Work in the db +17 dirs area — 3947 symbols across 73 files (76% cohesion)"
---

# db +17 dirs

3947 symbols | 73 files | 76% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `mod-neoforge/src/main/java/com/civquest/mod/StreamRegistry.java`
- `orchestrator-go/cmd/cq/admin_client.go`
- `orchestrator-go/cmd/cq/agent.go`
- `orchestrator-go/internal/agent/inventory.go`
- `orchestrator-go/internal/agent/permadeath_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/settlement.go`
- `orchestrator-go/internal/agent/settlement_test.go`
- `orchestrator-go/internal/agent/strategy.go`
- `orchestrator-go/internal/blueprints/blueprint.go`
- `orchestrator-go/internal/blueprints/blueprint_test.go`
- `orchestrator-go/internal/blueprints/bom.go`
- `orchestrator-go/internal/blueprints/bom_test.go`
- `orchestrator-go/internal/blueprints/library.go`
- `orchestrator-go/internal/blueprints/library_test.go`
- `orchestrator-go/internal/blueprints/quadrant.go`
- `orchestrator-go/internal/blueprints/quadrant_test.go`
- `orchestrator-go/internal/blueprints/tracker.go`
- `orchestrator-go/internal/blueprints/tracker_test.go`
- `orchestrator-go/internal/bridge/discovery.go`
- `orchestrator-go/internal/bridge/discovery_test.go`
- `orchestrator-go/internal/db/agent_db.go`
- `orchestrator-go/internal/db/agent_db_test.go`
- `orchestrator-go/internal/db/civic_registry.go`
- `orchestrator-go/internal/db/civic_registry_test.go`
- `orchestrator-go/internal/db/clan_storage.go`
- `orchestrator-go/internal/db/clan_storage_test.go`
- `orchestrator-go/internal/db/clan_vote.go`
- `orchestrator-go/internal/db/contracts.go`
- `orchestrator-go/internal/db/contracts_test.go`
- `orchestrator-go/internal/db/danger.go`
- `orchestrator-go/internal/db/diplomacy.go`
- `orchestrator-go/internal/db/diplomacy_test.go`
- `orchestrator-go/internal/db/governance.go`
- `orchestrator-go/internal/db/governance_test.go`
- `orchestrator-go/internal/db/horizon_survey_test.go`
- `orchestrator-go/internal/db/landmarks.go`
- `orchestrator-go/internal/db/models.go`
- `orchestrator-go/internal/db/plot_claims.go`
- `orchestrator-go/internal/db/plot_claims_test.go`
- `orchestrator-go/internal/db/reputation.go`
- `orchestrator-go/internal/db/reputation_test.go`
- `orchestrator-go/internal/db/rumors.go`
- `orchestrator-go/internal/db/rumors_test.go`
- `orchestrator-go/internal/db/settlement.go`
- `orchestrator-go/internal/db/site_score.go`
- `orchestrator-go/internal/db/vector.go`
- `orchestrator-go/internal/db/vector_test.go`
- `orchestrator-go/internal/eval/advanced_scenarios.go`
- `orchestrator-go/internal/eval/scenarios.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/memory/pipeline.go`
- `orchestrator-go/internal/memory/pipeline_test.go`
- `orchestrator-go/internal/memory/resilient_embedder_test.go`
- `orchestrator-go/internal/memory/types.go`
- `orchestrator-go/internal/roles/agrarian/specialization.go`
- `orchestrator-go/internal/roles/caravan/caravan.go`
- `orchestrator-go/internal/roles/tavern/tavern.go`
- `orchestrator-go/internal/roles/tavern/tavern_test.go`
- `orchestrator-go/internal/server/manager.go`
- `orchestrator-go/internal/server/manager_test.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system2/chronicler_test.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/contemplation_test.go`
- `orchestrator-go/internal/system2/governor_test.go`
- `orchestrator-go/internal/xdg/config.go`
- `orchestrator-go/internal/xdg/config_test.go`
- `orchestrator-go/internal/xdg/paths.go`
- `orchestrator-go/test/integration/clan_smoke_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Parse, Open, Is, WithValue, Errorf, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/StreamRegistry.java` | isClosed |
| `orchestrator-go/cmd/cq/admin_client.go` | x, y, parseCoords, err, raw, ... |
| `orchestrator-go/cmd/cq/agent.go` | curiosity, aggressiveness, skinPath, agentCmd, sociability, ... |
| `orchestrator-go/internal/agent/inventory.go` | dir, data, err, err, WriteInventoryCache, ... |
| `orchestrator-go/internal/agent/permadeath_test.go` | SendFrame, frame |
| `orchestrator-go/internal/agent/runtime.go` | err, decayAndOptionallyInvalidatePOIAsync, closure@2930, n, ctx, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | SendFrame, batch, Context, frame, Send |
| `orchestrator-go/internal/agent/settlement.go` | ctx, c, err, ok, st, ... |
| `orchestrator-go/internal/agent/settlement_test.go` | t, civic, z, endorse, err, ... |
| `orchestrator-go/internal/agent/strategy.go` | strategyRow, persistStrategy, err, cancel, ctx, ... |
| `orchestrator-go/internal/blueprints/blueprint.go` | minY, SaveYAML, ok, baseItem, bp, ... |
| `orchestrator-go/internal/blueprints/blueprint_test.go` | TestBlueprint_ValidationErrors, bp, TestBlueprint_GranaryAliasNormalization, err, TestBlueprint_GenerateTemplateAndValidate, ... |
| `orchestrator-go/internal/blueprints/bom.go` | FulfillmentPercent, Available, ctx, inventory, granary, ... |
| `orchestrator-go/internal/blueprints/bom_test.go` | report2, err, err, err, err, ... |
| `orchestrator-go/internal/blueprints/library.go` | err, hasBlueprints, EnsureStarterBlueprints, bp, hasBlueprints, ... |
| `orchestrator-go/internal/blueprints/library_test.go` | err, TestLibrary_DirectionalBlocksBOMAggregation, t, bp |
| `orchestrator-go/internal/blueprints/quadrant.go` | OwnerAgentID, RegisterCompletedZoneRequest, zone, WorldTick, AnchorZ, ... |
| `orchestrator-go/internal/blueprints/quadrant_test.go` | itemID, bp, err, tz, t, ... |
| `orchestrator-go/internal/blueprints/tracker.go` | projectID, AnchorX, bp, reservedMap, p, ... |
| `orchestrator-go/internal/blueprints/tracker_test.go` | err, err, err, civicDB, count, ... |
| `orchestrator-go/internal/bridge/discovery.go` | lastErr, meta, ctx, ticker, lastErr, ... |
| `orchestrator-go/internal/bridge/discovery_test.go` | cancel, filePath, t, filePath, err, ... |
| `orchestrator-go/internal/db/agent_db.go` | err, limit, rel, ctx, minRatio, ... |
| `orchestrator-go/internal/db/agent_db_test.go` | rels, TestCloseAndClosedErrors, n1, ctx, t, ... |
| `orchestrator-go/internal/db/civic_registry.go` | isClosed, zoneID, z, itemID, RegisterZoneContext, ... |
| `orchestrator-go/internal/db/civic_registry_test.go` | err, err, found, tempDir, infProj, ... |
| `orchestrator-go/internal/db/clan_storage.go` | contracts, diplo, err, rep, errs, ... |
| `orchestrator-go/internal/db/clan_storage_test.go` | err, err, err, clanDir, resolver, ... |
| `orchestrator-go/internal/db/clan_vote.go` | radius, clanID, found, x, n, ... |
| `orchestrator-go/internal/db/contracts.go` | agentID, ReassignContractAgent, err, res, sc, ... |
| `orchestrator-go/internal/db/contracts_test.go` | contractsDB, count, err, wg, c3, ... |
| `orchestrator-go/internal/db/danger.go` | d, err, ctx, sinceTick, out, ... |
| `orchestrator-go/internal/db/diplomacy.go` | newStatus, currentStatus, currentVolume, logs, query, ... |
| `orchestrator-go/internal/db/diplomacy_test.go` | err, got, err, dbPath, err, ... |
| `orchestrator-go/internal/db/governance.go` | e, ctx, GetAssemblyContext, id, rows, ... |
| `orchestrator-go/internal/db/governance_test.go` | err, v1Update, err, lateVote, civicDB, ... |
| `orchestrator-go/internal/db/horizon_survey_test.go` | adb, err, sweep2, recent, all, ... |
| `orchestrator-go/internal/db/landmarks.go` | lm, RegisterLandmarkContext, landmarkID, query, GetLandmarkContext, ... |
| `orchestrator-go/internal/db/models.go` | ItemID, Label, WorldTick, Y, EdictTitle, ... |
| `orchestrator-go/internal/db/plot_claims.go` | others, rows, ClaimPlot, candidates, err, ... |
| `orchestrator-go/internal/db/plot_claims_test.go` | far, claim, err, TestClaimPlot_NeverOverlapsAnotherAgent, err, ... |
| `orchestrator-go/internal/db/reputation.go` | limit, tx, writeMu, err, RecordPrestigeDelta, ... |
| `orchestrator-go/internal/db/reputation_test.go` | tempDir, query, TestReputationDB_ConcurrentDeltas, err, err, ... |
| `orchestrator-go/internal/db/rumors.go` | RecordDiffusion, ClanID, Path, rumor, updateQuery, ... |
| `orchestrator-go/internal/db/rumors_test.go` | err, err, err, TestRumorsDB_Validation, err, ... |
| `orchestrator-go/internal/db/settlement.go` | clanSiteLocked, ChosenBy, err, clanID, SettlementClaim, ... |
| `orchestrator-go/internal/db/site_score.go` | rows, err, s, x, blockID, ... |
| `orchestrator-go/internal/db/vector.go` | ValidateVector, f, val, v, vec, ... |
| `orchestrator-go/internal/db/vector_test.go` | t, closure@192, closure@208, closure@238, exp, ... |
| `orchestrator-go/internal/eval/advanced_scenarios.go` | world, assignedBed, RunBedtimeSettlementRoutingScenario, reachedBed, err, ... |
| `orchestrator-go/internal/eval/scenarios.go` | origin, RunFrontierAdvancementScenario, err, targetLegs, err, ... |
| `orchestrator-go/internal/governor/reproduction.go` | query, civicDB, findUnclaimedResidentialZone, err, childID, ... |
| `orchestrator-go/internal/memory/pipeline.go` | mem, err, err, minSal, minSaliency, ... |
| `orchestrator-go/internal/memory/pipeline_test.go` | tempDir, cleanup, validCases, p, embedder, ... |
| `orchestrator-go/internal/memory/resilient_embedder_test.go` | text, CreateEmbedding, ctx, failingEmbedder |
| `orchestrator-go/internal/memory/types.go` | DefaultSaliency, Alias, Valid, LocationCoords, data, ... |
| `orchestrator-go/internal/roles/agrarian/specialization.go` | RecordSpecializationMemory, worldTick, summary, mem, ctx, ... |
| `orchestrator-go/internal/roles/caravan/caravan.go` | exists, ctx, i, guards, intents, ... |
| `orchestrator-go/internal/roles/tavern/tavern.go` | ctx, nodeA, agentB, FindTavernZone, edgeA, ... |
| `orchestrator-go/internal/roles/tavern/tavern_test.go` | name, t, report, dbA, setupAgentDB, ... |
| `orchestrator-go/internal/server/manager.go` | runScriptPath, err, propsContent, err, err, ... |
| `orchestrator-go/internal/server/manager_test.go` | err, opts, mgr, pid, t, ... |
| `orchestrator-go/internal/system1/runtime_state.go` | v, k, vals, SetTradeValuations, cp |
| `orchestrator-go/internal/system2/chronicler_test.go` | err, err, tmpDir, svc, chronicle, ... |
| `orchestrator-go/internal/system2/companion.go` | s, agentDB, closure@483, repDB, NewCompanionService, ... |
| `orchestrator-go/internal/system2/contemplation.go` | DistanceToFrontier, TavernRumorsSummary, RecentTreaties, GranarySummary, ClanAffinities, ... |
| `orchestrator-go/internal/system2/contemplation_test.go` | prof, err, ledger, err, err, ... |
| `orchestrator-go/internal/system2/governor_test.go` | gov, TestGovernor_PreCanceledContext, t, ctx, cancel, ... |
| `orchestrator-go/internal/xdg/config.go` | err, path, writeYAMLFile, err, Validate, ... |
| `orchestrator-go/internal/xdg/config_test.go` | TestNaNValidation, closure@659, closure@673, t, closure@626 |
| `orchestrator-go/internal/xdg/paths.go` | uuid, validateGraveyardUUID, trimmed |
| `orchestrator-go/test/integration/clan_smoke_test.go` | t, ballots, winner, ledger, ctx, ... |

## Connected Communities

- **cmd/cq +34 dirs** (273 cross-edges)
- **system1 +20 dirs** (144 cross-edges)
- **system1 +15 dirs** (71 cross-edges)
- **blueprints +9 dirs** (70 cross-edges)
- **system1 +18 dirs** (45 cross-edges)
- **system1 +8 dirs** (43 cross-edges)
- **system1 +13 dirs** (39 cross-edges)
- **db +2 dirs** (32 cross-edges)
- **system2 +13 dirs** (30 cross-edges)
- **system1 +14 dirs** (27 cross-edges)
- **agent +11 dirs** (26 cross-edges)
- **memory · TestPipeline_ThreadSafeSettersA…** (16 cross-edges)
- **system1 +7 dirs · After** (15 cross-edges)
- **blueprints +14 dirs** (7 cross-edges)
- **system1 +10 dirs · int32** (6 cross-edges)
- **db · TestDiplomacyDB_AffinityTransit…** (5 cross-edges)
- **system2 · TestGovernor_Lifecycle** (4 cross-edges)
- **agent +15 dirs** (4 cross-edges)
- **system1 +10 dirs · Tick** (3 cross-edges)
- **db · TestLandmarksDB_CRUDAndNearestQ…** (3 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (3 cross-edges)
- **system1 +5 dirs** (3 cross-edges)
- **db +1 dirs · TestCivicRegistryDB_BedClaimsSc…** (3 cross-edges)
- **blueprints +1 dirs · Execute** (3 cross-edges)
- **blueprints · ComputeExcavation** (3 cross-edges)
- **db · TestCivicRegistryDB_MergeExplor…** (2 cross-edges)
- **agent +2 dirs · Put** (1 cross-edges)
- **agent · TestStallMonitorReportsHungFrame** (1 cross-edges)
- **roles/caravan · TestIsPackBeast** (1 cross-edges)
- **system1 +1 dirs · TestSafeNodes_SnapshotImmutable…** (1 cross-edges)
- **roles/tavern +1 dirs · TestTavernGathering_EveningSoci…** (1 cross-edges)
- **db · TestDiplomacyDB_ValidationAndCl…** (1 cross-edges)
- **roles/caravan · CheckEconomicConditions** (1 cross-edges)
- **agent +1 dirs · TestSettlement_ClanSelectsOneSi…** (1 cross-edges)
- **agent +1 dirs · TestPeerConversationGate_Global…** (1 cross-edges)
- **genetics +3 dirs** (1 cross-edges)
- **db +1 dirs · GenerateToponym** (1 cross-edges)
- **system1/htpda +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-394")
explore(operation:"context", task:"understand db +17 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
