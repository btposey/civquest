---
name: gortex-cmd-cq-34-dirs
description: "Work in the cmd/cq +34 dirs area — 4937 symbols across 112 files (78% cohesion)"
---

# cmd/cq +34 dirs

4937 symbols | 112 files | 78% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `.pages/study/latency-hierarchy.html`
- `external-call::dep:github.com/spf13/cobra`
- `external-call::dep:golang.org/x/net/websocket`
- `orchestrator-go/cmd/civquest-agent/main.go`
- `orchestrator-go/cmd/civquest-agent/main_test.go`
- `orchestrator-go/cmd/cq/admin_client.go`
- `orchestrator-go/cmd/cq/agent.go`
- `orchestrator-go/cmd/cq/agent_test.go`
- `orchestrator-go/cmd/cq/agent_watchdog_test.go`
- `orchestrator-go/cmd/cq/blueprint.go`
- `orchestrator-go/cmd/cq/clan.go`
- `orchestrator-go/cmd/cq/client.go`
- `orchestrator-go/cmd/cq/cq_extended_test.go`
- `orchestrator-go/cmd/cq/cq_test.go`
- `orchestrator-go/cmd/cq/daemon.go`
- `orchestrator-go/cmd/cq/daemon_test.go`
- `orchestrator-go/cmd/cq/gateway.go`
- `orchestrator-go/cmd/cq/main.go`
- `orchestrator-go/cmd/cq/root.go`
- `orchestrator-go/cmd/cq/server.go`
- `orchestrator-go/cmd/cq/studio.go`
- `orchestrator-go/cmd/cq/viewer.go`
- `orchestrator-go/internal/agent/debuglog.go`
- `orchestrator-go/internal/agent/debuglog_level_test.go`
- `orchestrator-go/internal/agent/permadeath.go`
- `orchestrator-go/internal/agent/permadeath_test.go`
- `orchestrator-go/internal/agent/runtime.go`
- `orchestrator-go/internal/agent/runtime_test.go`
- `orchestrator-go/internal/agent/settlement_test.go`
- `orchestrator-go/internal/agent/strategy.go`
- `orchestrator-go/internal/archtest/ratchet_test.go`
- `orchestrator-go/internal/blueprints/blueprint.go`
- `orchestrator-go/internal/blueprints/library.go`
- `orchestrator-go/internal/blueprints/library_test.go`
- `orchestrator-go/internal/blueprints/schematic.go`
- `orchestrator-go/internal/blueprints/voxel_test.go`
- `orchestrator-go/internal/bridge/client.go`
- `orchestrator-go/internal/bridge/client_test.go`
- `orchestrator-go/internal/bridge/discovery.go`
- `orchestrator-go/internal/bridge/discovery_test.go`
- `orchestrator-go/internal/crafting/craftingtest/serverjar.go`
- `orchestrator-go/internal/daemon/supervisor.go`
- `orchestrator-go/internal/daemon/supervisor_deceased_log_test.go`
- `orchestrator-go/internal/daemon/supervisor_test.go`
- `orchestrator-go/internal/db/civic_registry.go`
- `orchestrator-go/internal/db/civic_registry_test.go`
- `orchestrator-go/internal/db/clan_storage_test.go`
- `orchestrator-go/internal/db/contracts.go`
- `orchestrator-go/internal/db/contracts_test.go`
- `orchestrator-go/internal/db/diplomacy.go`
- `orchestrator-go/internal/db/diplomacy_test.go`
- `orchestrator-go/internal/db/governance.go`
- `orchestrator-go/internal/db/landmarks.go`
- `orchestrator-go/internal/db/landmarks_test.go`
- `orchestrator-go/internal/db/reputation.go`
- `orchestrator-go/internal/db/reputation_test.go`
- `orchestrator-go/internal/db/rumors.go`
- `orchestrator-go/internal/db/rumors_test.go`
- `orchestrator-go/internal/domain/detector.go`
- `orchestrator-go/internal/domain/detector_test.go`
- `orchestrator-go/internal/eval/advanced_scenarios.go`
- `orchestrator-go/internal/eval/timewarp.go`
- `orchestrator-go/internal/genetics/genetics.go`
- `orchestrator-go/internal/genetics/genetics_test.go`
- `orchestrator-go/internal/governor/reproduction.go`
- `orchestrator-go/internal/governor/reproduction_test.go`
- `orchestrator-go/internal/inference/proxy.go`
- `orchestrator-go/internal/launcher/launcher.go`
- `orchestrator-go/internal/launcher/launcher_test.go`
- `orchestrator-go/internal/logging/level.go`
- `orchestrator-go/internal/logging/level_test.go`
- `orchestrator-go/internal/memory/pipeline.go`
- `orchestrator-go/internal/playtest/invariants.go`
- `orchestrator-go/internal/playtest/playtest_test.go`
- `orchestrator-go/internal/playtest/report.go`
- `orchestrator-go/internal/playtest/runner.go`
- `orchestrator-go/internal/playtest/tracer.go`
- `orchestrator-go/internal/proto/v1/civquest.pb.go`
- `orchestrator-go/internal/roles/agrarian/recipes.go`
- `orchestrator-go/internal/roles/caravan/caravan_test.go`
- `orchestrator-go/internal/roles/tavern/tavern_test.go`
- `orchestrator-go/internal/server/manager.go`
- `orchestrator-go/internal/server/manager_test.go`
- `orchestrator-go/internal/studio/server.go`
- `orchestrator-go/internal/studio/server_test.go`
- `orchestrator-go/internal/system1/plan/plan.go`
- `orchestrator-go/internal/system1/plan/tool_progression.go`
- `orchestrator-go/internal/system1/plan_activity.go`
- `orchestrator-go/internal/system1/profession.go`
- `orchestrator-go/internal/system1/replay_test.go`
- `orchestrator-go/internal/system1/runtime_state.go`
- `orchestrator-go/internal/system1/survey_explorer.go`
- `orchestrator-go/internal/system1/tool_requirements.go`
- `orchestrator-go/internal/system1/trade_evaluator.go`
- `orchestrator-go/internal/system1/watchdog/watchdogtest/guard_test.go`
- `orchestrator-go/internal/system2/client.go`
- `orchestrator-go/internal/system2/client_test.go`
- `orchestrator-go/internal/system2/companion.go`
- `orchestrator-go/internal/system2/contemplation.go`
- `orchestrator-go/internal/system2/dialogue.go`
- `orchestrator-go/internal/system2/sanitizer.go`
- `orchestrator-go/internal/viewer/server.go`
- `orchestrator-go/internal/viewer/server_test.go`
- `orchestrator-go/internal/xdg/config.go`
- `orchestrator-go/internal/xdg/config_test.go`
- `orchestrator-go/internal/xdg/paths.go`
- `orchestrator-go/internal/xdg/paths_test.go`
- `orchestrator-go/test/integration/live_server_test.go`
- `orchestrator-go/test/integration/llm_harness_test.go`
- `orchestrator-go/test/integration/playtest2_fixes_test.go`
- `orchestrator-go/test/integration/playtest_scenarios_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ReadDir, Rename, signal, Stop, Umask, ... |
| `.pages/study/latency-hierarchy.html` | f |
| `external-call::dep:github.com/spf13/cobra` | github.com/spf13/cobra |
| `external-call::dep:golang.org/x/net/websocket` | golang.org/x/net/websocket |
| `orchestrator-go/cmd/civquest-agent/main.go` | discErr, lmDB, agentID, err, grpcAddr, ... |
| `orchestrator-go/cmd/civquest-agent/main_test.go` | configPath, t, stdout, errCh, stderr, ... |
| `orchestrator-go/cmd/cq/admin_client.go` | Close, serverDir, serverDir, target, target, ... |
| `orchestrator-go/cmd/cq/agent.go` | retries, name, OnRestart, WatchdogOptions, filtered, ... |
| `orchestrator-go/cmd/cq/agent_test.go` | importAllFlagOut, err, err, err, defaultData, ... |
| `orchestrator-go/cmd/cq/agent_watchdog_test.go` | out, err, mockContent, i, err, ... |
| `orchestrator-go/cmd/cq/blueprint.go` | bType, newBlueprintValidateCmd, style, cmd, newBlueprintListCmd, ... |
| `orchestrator-go/cmd/cq/clan.go` | cmd, clanCmd, newClanPrestigeCmd, closure@129, closure@188, ... |
| `orchestrator-go/cmd/cq/client.go` | javaArgs, cmd, closure@39, minecraftDir, newClientCmd, ... |
| `orchestrator-go/cmd/cq/cq_extended_test.go` | bpPath, out, err, mockAgentScript, TestCivctl_Clan_Inspect_Prestige_Diplomacy, ... |
| `orchestrator-go/cmd/cq/cq_test.go` | err, args, mockScript, TestCivctl_Agent_Commands, TestCivctl_Status_Empty, ... |
| `orchestrator-go/cmd/cq/daemon.go` | deceasedCount, activeCount, statusStr, st, newDaemonCmd, ... |
| `orchestrator-go/cmd/cq/daemon_test.go` | out, out, TestDaemonCLI_StartStatusStop, err, st, ... |
| `orchestrator-go/cmd/cq/gateway.go` | closure@42, trials, timeout, cmd, gwCmd, ... |
| `orchestrator-go/cmd/cq/main.go` | main, err |
| `orchestrator-go/cmd/cq/root.go` | serverID, err, discPath, NewRootCmd, getResolver, ... |
| `orchestrator-go/cmd/cq/server.go` | cmd, newServerCmd, closure@49, closure@106, cmd, ... |
| `orchestrator-go/cmd/cq/studio.go` | cmd, cmd, host, cmd, closure@30, ... |
| `orchestrator-go/cmd/cq/viewer.go` | closure@38, aliases, short, use, newViewerCmd, ... |
| `orchestrator-go/internal/agent/debuglog.go` | playtestEventsPath, f, dl, agentDebugPath, agentID, ... |
| `orchestrator-go/internal/agent/debuglog_level_test.go` | l, t, l, TestDebugLoggerWatchdogIsAnError, err, ... |
| `orchestrator-go/internal/agent/permadeath.go` | dst, out, err, killerUUID, ReputationDB, ... |
| `orchestrator-go/internal/agent/permadeath_test.go` | err, TestPermadeath_MobKill_WithUUID_NotPlayerMurder, err, t, clanID, ... |
| `orchestrator-go/internal/agent/runtime.go` | ms, SetAgentUUID, pages, fields, err, ... |
| `orchestrator-go/internal/agent/runtime_test.go` | err, closure@3229, st, runErrCh, TestRuntime_System2_Contemplation_DialogueVitalsAndSocketIntegration, ... |
| `orchestrator-go/internal/agent/settlement_test.go` | err, t, out, found, want, ... |
| `orchestrator-go/internal/agent/strategy.go` | s, out, strategyOptions, out |
| `orchestrator-go/internal/archtest/ratchet_test.go` | what, checked, root, f, load, ... |
| `orchestrator-go/internal/blueprints/blueprint.go` | path, path, lastUnderscore, bp, bp, ... |
| `orchestrator-go/internal/blueprints/library.go` | err, closure@197, ListLibraryBlueprints, err, cleanTarget, ... |
| `orchestrator-go/internal/blueprints/library_test.go` | count, err, tmpRoot, err, dataDir, ... |
| `orchestrator-go/internal/blueprints/schematic.go` | err, path, f, f, path, ... |
| `orchestrator-go/internal/blueprints/voxel_test.go` | data, osWrite, path |
| `orchestrator-go/internal/bridge/client.go` | String, key, FormatBearerToken, trimmed |
| `orchestrator-go/internal/bridge/client_test.go` | actual, TestFormatBearerToken, tests, t, tc |
| `orchestrator-go/internal/bridge/discovery.go` | GetWorldName, fi, cand, ctx, getCandidateDiscoveryPaths, ... |
| `orchestrator-go/internal/bridge/discovery_test.go` | filePath, err, tempDataDir, t, meta, ... |
| `orchestrator-go/internal/crafting/craftingtest/serverjar.go` | FindServerJar, home, err, data, single, ... |
| `orchestrator-go/internal/daemon/supervisor.go` | agent, pid, ws, candidates, Uptime, ... |
| `orchestrator-go/internal/daemon/supervisor_deceased_log_test.go` | cfg, out, err, t, i, ... |
| `orchestrator-go/internal/daemon/supervisor_test.go` | cnt, closure@582, err, tmpDir, closure@440, ... |
| `orchestrator-go/internal/db/civic_registry.go` | IsValidQuadrant, dbPath, c, err, OpenCivicRegistryDBForClan, ... |
| `orchestrator-go/internal/db/civic_registry_test.go` | civicDB, tempRoot, resolver, TestCivicRegistryDB_OpenForClan, expectedPath, ... |
| `orchestrator-go/internal/db/clan_storage_test.go` | err, err, TestClanStorage_InvalidClanID, tempRoot, t, ... |
| `orchestrator-go/internal/db/contracts.go` | err, dbPath, resolver, resolver, OpenContractsDBForClan, ... |
| `orchestrator-go/internal/db/contracts_test.go` | TestContractsDB_OpenForClan, err, t, err, tempRoot, ... |
| `orchestrator-go/internal/db/diplomacy.go` | resolver, dsn, err, schema, d, ... |
| `orchestrator-go/internal/db/diplomacy_test.go` | t, diploDB, t, dbPath, query, ... |
| `orchestrator-go/internal/db/governance.go` | IsValidLeaderType, lType |
| `orchestrator-go/internal/db/landmarks.go` | clanID, err, dbPath, OpenLandmarksDBForClan, resolver, ... |
| `orchestrator-go/internal/db/landmarks_test.go` | tempRoot, err, resolver, expectedPath, lmDB, ... |
| `orchestrator-go/internal/db/reputation.go` | err, clanID, dbPath, OpenReputationDBForClan, resolver, ... |
| `orchestrator-go/internal/db/reputation_test.go` | TestReputationDB_OpenForClan, t, repDB, tempRoot, resolver, ... |
| `orchestrator-go/internal/db/rumors.go` | clanID, resolver, resolver, dbPath, OpenRumorsDBForClan, ... |
| `orchestrator-go/internal/db/rumors_test.go` | rDB, tempRoot, t, TestRumorsDB_OpenForClan, resolver, ... |
| `orchestrator-go/internal/domain/detector.go` | entries, err, ConfigDir, err, procStat, ... |
| `orchestrator-go/internal/domain/detector_test.go` | t, manifestData, TestDetectTopology_AgentsInstalled, tmpDir, err, ... |
| `orchestrator-go/internal/eval/advanced_scenarios.go` | err, cfgAble, err, resolver, population, ... |
| `orchestrator-go/internal/eval/timewarp.go` | sender, InjectChat, text |
| `orchestrator-go/internal/genetics/genetics.go` | childTraits, childSkinPath, imgB, f, imgA, ... |
| `orchestrator-go/internal/genetics/genetics_test.go` | err, err, tmpDir, fi, childSkinPath, ... |
| `orchestrator-go/internal/governor/reproduction.go` | status, Spawner, clanID, stocks, identityPath, ... |
| `orchestrator-go/internal/governor/reproduction_test.go` | civicDB, roleA, ctx, cleanup, closure@213, ... |
| `orchestrator-go/internal/inference/proxy.go` | b, baseURL, ServerRoot |
| `orchestrator-go/internal/launcher/launcher.go` | modJar, err, mcDir, gameDir, p, ... |
| `orchestrator-go/internal/launcher/launcher_test.go` | b, i, t, err, top, ... |
| `orchestrator-go/internal/logging/level.go` | Parse, Minimum, line, ok, String, ... |
| `orchestrator-go/internal/logging/level_test.go` | got, TestOfLineAndMinimum, line, want, t |
| `orchestrator-go/internal/memory/pipeline.go` | actors, raw, err, b, resolveActorsJSON, ... |
| `orchestrator-go/internal/playtest/invariants.go` | NewInvariantSuite |
| `orchestrator-go/internal/playtest/playtest_test.go` | err, blockPos, err, runner, err, ... |
| `orchestrator-go/internal/playtest/report.go` | reportPath, err, err, WriteReportFile, markdown |
| `orchestrator-go/internal/playtest/runner.go` | OutputDir, tracer, NewPlaytestRunner, RunnerConfig, SecondaryLogDir, ... |
| `orchestrator-go/internal/playtest/tracer.go` | line, tick, agentID, secondaryDir, LogSystem1UtilityScores, ... |
| `orchestrator-go/internal/proto/v1/civquest.pb.go` | DroppedLoot, AgentId, GetKillerUuid, GetKillerEntityId, GetCustomName, ... |
| `orchestrator-go/internal/roles/agrarian/recipes.go` | bytes, ExportRecipeGraphJSON, err |
| `orchestrator-go/internal/roles/caravan/caravan_test.go` | partnerCivicPath, err, manager, err, sourceCivicPath, ... |
| `orchestrator-go/internal/roles/tavern/tavern_test.go` | err, t, closure@30, rumorsDB, setupTestDBs, ... |
| `orchestrator-go/internal/server/manager.go` | err, status, logPath, err, ring, ... |
| `orchestrator-go/internal/server/manager_test.go` | r, err, err, manifest, pid, ... |
| `orchestrator-go/internal/studio/server.go` | manifestsDir, Name, exists, Active, agentID, ... |
| `orchestrator-go/internal/studio/server_test.go` | statusBytes, wsAgent, manifestJSON, i, body, ... |
| `orchestrator-go/internal/system1/plan/plan.go` | item, DefaultToolGate |
| `orchestrator-go/internal/system1/plan/tool_progression.go` | gate, item |
| `orchestrator-go/internal/system1/plan_activity.go` | item, item, planToolGate, planSourceBlock, id |
| `orchestrator-go/internal/system1/profession.go` | profession, travelsTheWild |
| `orchestrator-go/internal/system1/replay_test.go` | err, err, checkGolden, path, err, ... |
| `orchestrator-go/internal/system1/runtime_state.go` | SetNavTargetPOIID, poiID |
| `orchestrator-go/internal/system1/survey_explorer.go` | suffix, id, blockID, extractTreeSpecies |
| `orchestrator-go/internal/system1/tool_requirements.go` | req, CraftTargetForRequirement |
| `orchestrator-go/internal/system1/trade_evaluator.go` | hasItemInInventory, inv, it, targetID |
| `orchestrator-go/internal/system1/watchdog/watchdogtest/guard_test.go` | TestEveryPackageThatRunsAgentsFailsOnAFiring, closure@26, runners, runners, p, ... |
| `orchestrator-go/internal/system2/client.go` | ollamaErr, handleHTTPError, err, closure@62, baseURL, ... |
| `orchestrator-go/internal/system2/client_test.go` | closure@170, cases, t, tc, TestClient_CleanJSONMarkdown |
| `orchestrator-go/internal/system2/companion.go` | SetBondedPlayer, uuid, name |
| `orchestrator-go/internal/system2/contemplation.go` | agentName, DefaultContemplationPrompt, clanID, agentName, clanID, ... |
| `orchestrator-go/internal/system2/dialogue.go` | WithDialogueMemory, mem, formatChatBrevityDirective, closure@250, cfg, ... |
| `orchestrator-go/internal/system2/sanitizer.go` | EnvelopeUntrustedChat, output, sender, SanitizeInput, raw, ... |
| `orchestrator-go/internal/viewer/server.go` | err, listener, exists, closure@434, Config, ... |
| `orchestrator-go/internal/viewer/server_test.go` | err, TestViewerServer_StaticFilesAndSPAFallback, t, err, srv, ... |
| `orchestrator-go/internal/xdg/config.go` | ResolveAgentName, err, err, err, data, ... |
| `orchestrator-go/internal/xdg/config_test.go` | overrideContent, tmpDir, t, err, err, ... |
| `orchestrator-go/internal/xdg/paths.go` | dir, dir, err, dir, uuid, ... |
| `orchestrator-go/internal/xdg/paths_test.go` | r, err, rBeta, got, got, ... |
| `orchestrator-go/test/integration/live_server_test.go` | tStr, d, candidate, discoveryTimeout, TestLiveServerEndToEnd, ... |
| `orchestrator-go/test/integration/llm_harness_test.go` | model, r, baseURL, cfg, model, ... |
| `orchestrator-go/test/integration/playtest2_fixes_test.go` | why, t, pendingFix, bead |
| `orchestrator-go/test/integration/playtest_scenarios_test.go` | client, reportPath, err, tStr, err, ... |

## Connected Communities

- **db +17 dirs** (435 cross-edges)
- **system2 +13 dirs** (155 cross-edges)
- **system1 +20 dirs** (123 cross-edges)
- **system1 +14 dirs** (122 cross-edges)
- **system1 +13 dirs** (106 cross-edges)
- **system1 +15 dirs** (81 cross-edges)
- **system1 +8 dirs** (59 cross-edges)
- **agent +11 dirs** (57 cross-edges)
- **blueprints +9 dirs** (44 cross-edges)
- **system1 +7 dirs · After** (32 cross-edges)
- **system1 +5 dirs** (26 cross-edges)
- **system1 +18 dirs** (25 cross-edges)
- **agent +15 dirs** (23 cross-edges)
- **blueprints +14 dirs** (23 cross-edges)
- **system1 +10 dirs · Tick** (13 cross-edges)
- **system1 +3 dirs · ScoreChecks** (9 cross-edges)
- **system1 +2 dirs · TestExpedition_FlankIsReplaceWi…** (8 cross-edges)
- **studio +1 dirs** (5 cross-edges)
- **launcher** (4 cross-edges)
- **system1 · Snapshot** (3 cross-edges)
- **blueprints +1 dirs · TestDirection_RotateClockwise90** (2 cross-edges)
- **genetics +3 dirs** (2 cross-edges)
- **system1 +2 dirs · commitTrunk** (2 cross-edges)
- **. +1 dirs · TestNoNewPrivateTimers** (2 cross-edges)
- **db · TestLandmarksDB_CRUDAndNearestQ…** (2 cross-edges)
- **system1 +10 dirs · int32** (2 cross-edges)
- **roles/caravan · TestFullExpeditionLifecycle_Nav…** (1 cross-edges)
- **db +1 dirs · TestCivicRegistryDB_BedClaimsSc…** (1 cross-edges)
- **system1/htpda +3 dirs** (1 cross-edges)
- **memory +1 dirs · ResilientEmbedder** (1 cross-edges)
- **test/smoke +2 dirs** (1 cross-edges)
- **genetics** (1 cross-edges)
- **. +1 dirs · WriteSchematic** (1 cross-edges)
- **db · TestModels_DefensiveMethods** (1 cross-edges)
- **system2 · TestGovernor_Lifecycle** (1 cross-edges)
- **system1 +1 dirs · advanceStrategy** (1 cross-edges)
- **genetics +1 dirs** (1 cross-edges)
- **memory · TestPipeline_ThreadSafeSettersA…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-403")
explore(operation:"context", task:"understand cmd/cq +34 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
