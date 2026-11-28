---
name: gortex-grpc-v1-14-dirs
description: "Work in the grpc/v1 +14 dirs area — 2021 symbols across 95 files (86% cohesion)"
---

# grpc/v1 +14 dirs

2021 symbols | 95 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentIntentOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentStatus.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentStatusOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AttackIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/CraftItemIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/DeathEventOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/FishingStateOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentBatch.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentBatchOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentReceipt.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentReceiptOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/InteractBlockIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/InteractBlockIntentOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/MotorFacts.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigateIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigateIntentOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigationState.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/PlaceSignpostIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SendChatIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SpawnAgentRequestOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SurveyHorizonIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/TelemetryFrameOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/UseItemIntent.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/UseItemIntentOrBuilder.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/Vec3.java`
- `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/VisibleEntityOrBuilder.java`
- `mod-neoforge/src/main/java/com/civquest/mod/AgentEntity.java`
- `mod-neoforge/src/main/java/com/civquest/mod/AgentEntityManager.java`
- `mod-neoforge/src/main/java/com/civquest/mod/CivQuestBridgeServer.java`
- `mod-neoforge/src/main/java/com/civquest/mod/ClientboundAgentSkinPacket.java`
- `mod-neoforge/src/main/java/com/civquest/mod/Metabolism.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/AgentNavigator.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/AirSwim.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/BlockBreaker.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/Doors.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/IntentActuator.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/LocalPathPlanner.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/AttackHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/Beds.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/BookHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/BuildHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/ChatHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/CraftHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/FishingHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/IntentHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/InteractHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/NavigateHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/SleepHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/SurveyHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/TradeHandler.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Act.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentBody.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentMotorFSM.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentWatchdogFSM.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Body.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Combat.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Dodge.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Flee.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Mine.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Motor.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/MotorStack.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Move.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Outcome.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Place.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Reflex.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Sleep.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Strike.java`
- `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/UseItem.java`
- `mod-neoforge/src/main/java/com/civquest/mod/gametest/AgentGameTest.java`
- `mod-neoforge/src/main/java/com/civquest/mod/sensory/HorizonSurveyScanner.java`
- `mod-neoforge/src/main/java/com/civquest/mod/sensory/SensoryFrustumCollector.java`
- `mod-neoforge/src/main/java/com/civquest/mod/worldgen/CivQuestStructures.java`
- `mod-neoforge/src/test/java/com/civquest/mod/AgentEntityTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/CivQuestModTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/AgentNavigatorTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/BlockBreakerReachTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/BlockBreakerToolTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/FishingShearHandlerTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentActuatorTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentHandlersTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/LadderTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/AgentMotorFSMTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/AgentWatchdogFSMTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorFactsFixtureRecorderTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorStackTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorsTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/grpc/v1/ProtoContractTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHarnessTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHorizonSurveyIntegrationTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripherySeparationAndQueueRegressionTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripherySimulationHarness.java`
- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryTerrainHazardIntegrationTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/sensory/SensoryFrustumCollectorTest.java`
- `mod-neoforge/src/test/java/com/civquest/mod/worldgen/PioneerCampWorldgenTest.java`

## Key Files

| File | Symbols |
|------|---------|
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentIntent.java` | data, getSerializedSize, extensionRegistry, extensionRegistry, hasCaravan, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentIntentOrBuilder.java` | getActionCase, getCraftItem |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentStatus.java` | getNavigationState, setFoodLevel, getNavigationState, value, value, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AgentStatusOrBuilder.java` | getPosition, getNavigationState |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/AttackIntent.java` | setKeepDistanceKite, value, value, setRaiseShield |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/CraftItemIntent.java` | workstationPos_, parseFrom, input, serialVersionUID, DEFAULT_INSTANCE, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/DeathEventOrBuilder.java` | getDeathLocation |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/FishingStateOrBuilder.java` | getBobberPos |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentBatch.java` | parseFrom, data, parseFrom, parseDelimitedFrom, buildPartial, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentBatchOrBuilder.java` | index, getIntentsList, getIntents |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentReceipt.java` | internalGetValueMap, FRAME_ID_FIELD_NUMBER, input, input, hashCode, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/IntentReceiptOrBuilder.java` | getStatus |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/InteractBlockIntent.java` | SHEAR_OR_BOTTLE_BEEHIVE, number, INTERACTION_TYPE_UNSPECIFIED, forNumber, RING_BELL, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/InteractBlockIntentOrBuilder.java` | getInteractionType |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/MotorFacts.java` | setBlockedByEntity, setProgress, getStuckTicks, obj, getProgress, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigateIntent.java` | value, value, setSprint, setAllowPlaceScaffolding, setAllowBreakBlocks, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigateIntentOrBuilder.java` | getTarget |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/NavigationState.java` | number, forNumber, NAVIGATION_STATE_UNSPECIFIED, NAVIGATION_STATE_STUCK, NavigationState, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/PlaceSignpostIntent.java` | value, setLine3, value, setLine4 |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SendChatIntent.java` | value, setTargetChannel |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SpawnAgentRequestOrBuilder.java` | getSpawnCoords |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/SurveyHorizonIntent.java` | value, setNumSectors, setTicksPerSector, value |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/TelemetryFrameOrBuilder.java` | getReceipt |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/UseItemIntent.java` | setInventorySlot, value |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/UseItemIntentOrBuilder.java` | getAimAt |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/Vec3.java` | input, extensionRegistry, input, Z_FIELD_NUMBER, serialVersionUID, ... |
| `mod-neoforge/src/generated/main/java/com/civquest/mod/grpc/v1/VisibleEntityOrBuilder.java` | getPosition |
| `mod-neoforge/src/main/java/com/civquest/mod/AgentEntity.java` | AgentEntity.<init>, lastInventoryFullNoticeTick, pendingChats, curX, z, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/AgentEntityManager.java` | handleIntentBatch, tickCount, clanId, server, AgentEntityFactory, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/CivQuestBridgeServer.java` | getAgentEntityManager |
| `mod-neoforge/src/main/java/com/civquest/mod/ClientboundAgentSkinPacket.java` | type |
| `mod-neoforge/src/main/java/com/civquest/mod/Metabolism.java` | exerting, NORMAL_PER_TICK, TICKS_PER_DAY, EXERTION_FACTOR, Metabolism, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/AgentNavigator.java` | HAZARD_HALF_WIDTH, GOAL_NEAR_CTOR, x, tryStartBaritone, getNavigationState, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/AirSwim.java` | z, STUCK_TICKS, LINE_TOLERANCE, tick, navigator, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/BlockBreaker.java` | getLastStage, pos, target, tick, inv, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/Doors.java` | agent, Doors, state, state, isStandingPanel, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/IntentActuator.java` | isHarvestBreak, isWeaponOrTool, fsm, pump, batch, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/LocalPathPlanner.java` | World |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/AttackHandler.java` | AttackHandler, create, MELEE_REACH, agent, LOGGER, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/Beds.java` | pos, level, isWhole, state |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/BookHandler.java` | BookHandler, LOGGER, INTERACT_REACH_SQ |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/BuildHandler.java` | actuateBuildBlock, create, interact, intent, BuildHandler.<init>, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/ChatHandler.java` | ChatHandler, intent, agent, knownAgents, agent, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/CraftHandler.java` | CraftHandler, CraftHandler.<init>, agent, batch, agent, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/FishingHandler.java` | abandon, agent |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/IntentHandler.java` | create, IntentHandler, intent, agent |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/InteractHandler.java` | level, InteractHandler.<init>, isAlreadyBroken, resolveBlockState, refused, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/NavigateHandler.java` | NavigateHandler |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/SleepHandler.java` | pos, agent, LOGGER, BED_REACH_SQ, SleepHandler, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/SurveyHandler.java` | SurveyHandler |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/intent/TradeHandler.java` | TradeHandler, LOGGER, chat, intent, actuateRespondTrade, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Act.java` | onTick, run, action, body, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentBody.java` | AgentBody.<init>, isUsingItem, agent, stopShieldUse |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentMotorFSM.java` | tick, markSequenceProcessed, reason, pushReflex, log, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/AgentWatchdogFSM.java` | AgentWatchdogFSM.<init>, retreat, agent |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Body.java` | Body, agent |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Combat.java` | body, body, onExit, onTick |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Dodge.java` | body, onTick, body, onExit |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Flee.java` | body, onResume, onTick, retreat, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Mine.java` | newProgress, body, body, onEnter, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Motor.java` | body, onEnter, onResume, body, onExit, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/MotorStack.java` | snapshot, listener, setListener |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Move.java` | onExit, nav, body, onResume, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Outcome.java` | finished, next, facts, next, failed, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Place.java` | onTick, body |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Reflex.java` | Reflex |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Sleep.java` | onExit, onSuspend, body, Sleep.<init>, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/Strike.java` | body, onEnter, body, onExit, onTick, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/actuator/motor/UseItem.java` | body, body, body, onSuspend, body, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/gametest/AgentGameTest.java` | agent, testCombatOrderWalksAtOnce, cell, testMotionWalkDefaultAndStaminaSprint, targetId, ... |
| `mod-neoforge/src/main/java/com/civquest/mod/sensory/HorizonSurveyScanner.java` | state, resolveBlockId |
| `mod-neoforge/src/main/java/com/civquest/mod/sensory/SensoryFrustumCollector.java` | pos, level, getLightLevel |
| `mod-neoforge/src/main/java/com/civquest/mod/worldgen/CivQuestStructures.java` | PIONEER_CAMPFIRE_ID, PIONEER_CAMPFIRE_STRUCTURE, PIONEER_CAMPFIRE_NAME, CivQuestStructures, CivQuestStructures.<init>, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/AgentEntityTest.java` | testAgentExhaustionAndStarvationDamage, testLethalDamageTriggersDeathLifecycle, testDamageReflexPreemptsMiningAndResumesWithZeroAmnesia, DisplayName, starveSource, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/CivQuestModTest.java` | testExecuteTellSuccess, testExecuteTellConsoleSource |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/AgentNavigatorTest.java` | litCampfireIsHazard, testMotionIntegrationJsonlTraceOutput, testClusteredStepUpAllowedForAdjacentPeerButSuppressedWhenStackedOnHead, testJumpSuppressedUnderLowHeadroom, testStuckFactsAbsentWhenProgressing, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/BlockBreakerReachTest.java` | trunkReach, BlockBreakerReachTest, FIXTURE, fixtureAgreesWithGo |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/BlockBreakerToolTest.java` | noDropToolIgnored, BlockBreakerToolTest, correctForDrops, axeOnStoneSelectsEmptySlot, block, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/FishingShearHandlerTest.java` | abandonDropsTheLineAndRearms, setUp |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentActuatorTest.java` | test3x3RecipesFailWithoutCraftingTable, IntentActuator$anon@619, testOutOfBandChatDispatch, testBridgeServiceConnectAgentIntentStream, onCompleted, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentHandlersTest.java` | z, interactHandlerDispatchesByInteractionType, type, interact, x, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/LadderTest.java` | run, start, build, intent, p, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/AgentMotorFSMTest.java` | testProjectileTrajectoryPreemption, testReflexNoticesCarryPreemptedFrameAndPoppedFlag, testCombatDisengagementTimeout, stuckFsm, NO_LEASE, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/AgentWatchdogFSMTest.java` | setUp |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorFactsFixtureRecorderTest.java` | receipt, x, MotorFactsFixtureRecorderTest, recordEnclosedPit, name, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorStackTest.java` | tick |
| `mod-neoforge/src/test/java/com/civquest/mod/actuator/motor/MotorsTest.java` | move, useItemInstantAndFailingStarts, breaker, strikeAttacksOnEnterThenCompletesAfterCombatWindowAndLowersShield, agent, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/grpc/v1/ProtoContractTest.java` | testAgentIntentRoundtrip |
| `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHarnessTest.java` | testIpcStreamActuationLoop, testSensoryLightLevelDetection, IpcActuationLoopValidation, testCraft2x2RecipesSucceedAnywhere, testCraft3x3RecipesSucceedWithCraftingTableWithinReach, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHorizonSurveyIntegrationTest.java` | gameTime, ticks, radius, PeripheryHorizonSurveyIntegrationTest, testElevatedUnreachableLogAtY94FailsCleanlyWithoutFreezingSubsequentValidNavigation, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripherySeparationAndQueueRegressionTest.java` | harness, z, harness, mockLevel, setupMockServerAndCollisionWorld, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripherySimulationHarness.java` | lightWorld, access, removeEntity, recipeManager, clearReceivedFrames, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryTerrainHazardIntegrationTest.java` | z, z, maxZ, y, tolerance, ... |
| `mod-neoforge/src/test/java/com/civquest/mod/sensory/SensoryFrustumCollectorTest.java` | testToVec3Proto, testCollectFramePopulatesReceipt |
| `mod-neoforge/src/test/java/com/civquest/mod/worldgen/PioneerCampWorldgenTest.java` | testWorldgenJsonFilesExist, testStructureRegistryKeys, STRUCTURE_FILE_PATH, PioneerCampWorldgenTest, buildPioneerCampfireStructureTag, ... |

## Entry Points

- `mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHarnessTest.java::ActuationValidation.testCraft3x3RecipesSucceedWithCraftingTableWithinReach`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentActuatorTest.java::IntentActuatorTest.testActuateSendChatDualRadiusAcousticDelivery`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentActuatorTest.java::IntentActuatorTest.testNavigateOnlyBatchCoalescingPreservesNonNavigateBatches`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/IntentActuatorTest.java::IntentActuatorTest.test3x3CraftingAuthenticValidationAndRemainderItems`
- `mod-neoforge/src/test/java/com/civquest/mod/actuator/AgentNavigatorTest.java::AgentNavigatorTest.testHardAABBNonOverlapAndLateralSidestepAroundPlayerAndMob`

## Connected Communities

- **grpc/v1 +7 dirs** (118 cross-edges)
- **grpc/v1 +8 dirs** (63 cross-edges)
- **actuator/motor +1 dirs · push** (21 cross-edges)
- **actuator/motor +1 dirs · AgentWatchdogFSM** (19 cross-edges)
- **civquest/mod +3 dirs · onNext** (16 cross-edges)
- **grpc/v1 +2 dirs · ChatEvent** (12 cross-edges)
- **civquest/mod +3 dirs · isRegistered** (9 cross-edges)
- **mod/actuator +2 dirs · tickNative** (8 cross-edges)
- **civquest/mod +2 dirs** (8 cross-edges)
- **mod/periphery +6 dirs** (8 cross-edges)
- **grpc/v1 +3 dirs · HorizonSector** (7 cross-edges)
- **actuator/motor +2 dirs** (5 cross-edges)
- **actuator/intent +2 dirs** (5 cross-edges)
- **grpc/v1 +1 dirs · UseItemIntent** (4 cross-edges)
- **grpc/v1 +1 dirs · remove** (4 cross-edges)
- **mod/actuator +2 dirs · LocalPathPlanner** (3 cross-edges)
- **grpc/v1 · AttackIntent** (3 cross-edges)
- **civquest/mod · isColumnSafe** (3 cross-edges)
- **grpc/v1 · CreateWrittenBookIntent** (3 cross-edges)
- **grpc/v1 · PlaceSignpostIntent** (2 cross-edges)
- **actuator/intent · isFree** (2 cross-edges)
- **mod/actuator +1 dirs** (2 cross-edges)
- **grpc/v1 +2 dirs · DamageEvent** (1 cross-edges)
- **civquest/mod +1 dirs · CivQuestBridgeServer** (1 cross-edges)
- **mod/actuator · plan** (1 cross-edges)
- **grpc/v1 · Builder · MotorFacts** (1 cross-edges)
- **actuator/intent · actuatePlaceSignpost** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-111")
explore(operation:"context", task:"understand grpc/v1 +14 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"mod-neoforge/src/test/java/com/civquest/mod/periphery/PeripheryHarnessTest.java::ActuationValidation.testCraft3x3RecipesSucceedWithCraftingTableWithinReach"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
