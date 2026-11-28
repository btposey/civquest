package com.civquest.mod.sensory;

import com.civquest.mod.CivQuestMod;
import com.civquest.mod.AgentEntity;
import com.civquest.mod.actuator.BlockBreaker;
import com.civquest.mod.grpc.v1.AgentStatus;
import com.civquest.mod.grpc.v1.BlockPosProto;
import com.civquest.mod.grpc.v1.BoundingBoxProto;
import com.civquest.mod.grpc.v1.DamageEvent;
import com.civquest.mod.grpc.v1.DamageSourceType;
import com.civquest.mod.grpc.v1.DeathEvent;
import com.civquest.mod.grpc.v1.FarmlandSurveyEvent;
import com.civquest.mod.grpc.v1.IntentReceipt;
import com.civquest.mod.grpc.v1.ItemStackProto;
import com.civquest.mod.grpc.v1.NavigationState;
import com.civquest.mod.grpc.v1.TelemetryFrame;
import com.civquest.mod.grpc.v1.VisibleBlock;
import com.civquest.mod.grpc.v1.VisibleEntity;
import com.civquest.mod.grpc.v1.Weather;
import net.minecraft.core.BlockPos;
import net.minecraft.core.component.DataComponents;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.core.registries.Registries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.tags.DamageTypeTags;
import net.minecraft.tags.TagKey;
import net.minecraft.world.damagesource.DamageSource;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.entity.Mob;
import net.minecraft.world.entity.TamableAnimal;
import net.minecraft.world.entity.monster.Creeper;
import net.minecraft.world.entity.monster.Enemy;
import net.minecraft.world.entity.monster.Monster;
import net.minecraft.world.entity.player.Inventory;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.entity.projectile.Projectile;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.ClipContext;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.BedBlock;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.Blocks;
import net.minecraft.world.level.block.CampfireBlock;
import net.minecraft.world.level.block.ChestBlock;
import net.minecraft.world.level.block.CraftingTableBlock;
import net.minecraft.world.level.block.CropBlock;
import net.minecraft.world.level.block.DoorBlock;
import net.minecraft.world.level.block.FarmBlock;
import net.minecraft.world.level.block.FurnaceBlock;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.level.block.state.properties.BlockStateProperties;
import net.minecraft.world.level.block.state.properties.Property;
import net.minecraft.world.phys.AABB;
import net.minecraft.world.phys.BlockHitResult;
import net.minecraft.world.phys.HitResult;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.stream.Collectors;

/**
 * Collects sensory frustum frames (5 Hz / 4 ticks) and zero-latency event telemetry
 * for {@link AgentEntity} instances.
 */
public class SensoryFrustumCollector {
    private static final Logger LOGGER = LoggerFactory.getLogger(SensoryFrustumCollector.class);

    public static final double ENTITY_SCAN_RADIUS = 24.0;
    public static final double ENTITY_LOS_BYPASS_DISTANCE = 2.0;
    public static final int BLOCK_SCAN_RADIUS = 16;
    public static final int MAX_INTERESTING_BLOCKS = 128;
    public static final int MAX_LOG_BLOCKS = 24;
    /** Cap on surface-water cells surfaced for fishing (cq-390.4); water is otherwise not "interesting". */
    public static final int MAX_WATER_BLOCKS = 24;

    /** Exposed resources an explorer can see and take (cq-6l3.15): nearest first, each capped. */
    public static final int MAX_ORE_BLOCKS = 16;
    public static final int MAX_STONE_BLOCKS = 12;
    public static final int MAX_WILD_FOOD_BLOCKS = 12;
    public static final int MAX_CAVE_ENTRANCES = 3;
    /** Block id reported for the ceiling block at the mouth of a cave. */
    public static final String CAVE_ENTRANCE_ID = "civquest:cave_entrance";
    private static final int STONE_SCAN_REACH = 12;
    private static final int STONE_SCAN_UP = 4;
    private static final int CAVE_SCAN_HEIGHT = 6;
    private static final int CAVE_OPENING_REACH = 4;
    private static final int CAVE_DEPTH = 3;

    public static final TagKey<Block> INTERESTING_BLOCKS =
            TagKey.create(Registries.BLOCK, ResourceLocation.fromNamespaceAndPath(CivQuestMod.MOD_ID, "interesting_blocks"));

    public TelemetryFrame collectFrame(AgentEntity agent) {
        return collectFrame(agent, null, null);
    }

    public TelemetryFrame collectFrame(AgentEntity agent, DamageEvent damageEvent) {
        return collectFrame(agent, damageEvent, null);
    }

    public TelemetryFrame collectFrame(AgentEntity agent, DeathEvent deathEvent) {
        return collectFrame(agent, null, deathEvent);
    }

    /**
     * Constructs a comprehensive {@link TelemetryFrame} for the given agent.
     *
     * @param agent     the agent entity to scan and snapshot
     * @param damageEvent non-null if triggered by an immediate damage event
     * @param deathEvent  non-null if triggered by a terminal death event
     * @return constructed telemetry frame ready for streaming
     */
    public TelemetryFrame collectFrame(AgentEntity agent, DamageEvent damageEvent, DeathEvent deathEvent) {
        if (agent == null) {
            return TelemetryFrame.getDefaultInstance();
        }

        TelemetryFrame.Builder frameBuilder = TelemetryFrame.newBuilder();
        Level level = agent.level();

        // 1. World ticks and time
        long worldTick = level != null ? level.getGameTime() : 0L;
        long timeOfDay = level != null ? ((level.getDayTime() % 24000L) + 24000L) % 24000L : 0L;
        frameBuilder.setWorldTick(worldTick);
        frameBuilder.setTimeOfDay(timeOfDay);

        // 2. Weather
        frameBuilder.setWeather(determineWeather(level));

        // 3. Biome ID
        frameBuilder.setBiomeId(resolveBiomeId(level, agent.blockPosition()));

        // 4. Agent Status
        AgentStatus.Builder statusBuilder = AgentStatus.newBuilder()
                .setAgentId(agent.getAgentId() != null ? agent.getAgentId() : "")
                .setEntityId(agent.getId())
                .setPosition(toVec3Proto(agent.getX(), agent.getY(), agent.getZ()))
                .setYaw(agent.getYRot())
                .setPitch(agent.getXRot())
                .setHealth(agent.getHealth())
                .setMaxHealth(agent.getMaxHealth())
                .setIsSleeping(agent.isSleeping())
                .setIsInWater(agent.isInWater())
                .setIsOnFire(agent.isOnFire())
                .setSubmerged(agent.isUnderWater())
                .setAirSupply(agent.getAirSupply())
                .setMaxAirSupply(agent.getMaxAirSupply())
                .setNavigationState(agent.getNavigator() != null
                        ? agent.getNavigator().getReportedNavigationState()
                        : NavigationState.NAVIGATION_STATE_IDLE)
                .setStamina((float) agent.getStamina())
                .setNavigationEnclosed(agent.getNavigator() != null && agent.getNavigator().isEnclosed());

        if (agent.isUnderWater() && agent.getNavigator() != null) {
            var route = agent.getNavigator().airRoute();
            var blocker = route != null ? route.blocker() : null;
            if (blocker != null) {
                statusBuilder.setAirBlocker(BlockPosProto.newBuilder()
                        .setX(blocker.x()).setY(blocker.y()).setZ(blocker.z()));
            }
        }

        if (agent.getFoodData() != null) {
            statusBuilder.setFoodLevel(agent.getFoodData().getFoodLevel());
            statusBuilder.setSaturation(agent.getFoodData().getSaturationLevel());
        } else {
            statusBuilder.setFoodLevel(20);
            statusBuilder.setSaturation(5.0f);
        }

        Inventory inventory = agent.getInventory();
        if (inventory != null) {
            for (int slot = 0; slot < inventory.getContainerSize(); slot++) {
                ItemStack stack = inventory.getItem(slot);
                if (stack != null && !stack.isEmpty()) {
                    statusBuilder.addInventory(serializeItemStack(stack, slot));
                }
            }
        }

        addDiagnostics(agent, level, statusBuilder);

        // 5. Visible Entities within R = 24.0 blocks
        if (deathEvent == null && level != null) {
            AABB searchBox = agent.getBoundingBox().inflate(ENTITY_SCAN_RADIUS);
            List<Entity> nearbyEntities = level.getEntities(agent, searchBox,
                    e -> e != null && e.isAlive() && !e.isRemoved() && !e.isSpectator() && e != agent);
            net.minecraft.world.phys.Vec3 agentEye = agent.getEyePosition();

            for (Entity entity : nearbyEntities) {
                double dist = agent.distanceTo(entity);
                if (dist > ENTITY_SCAN_RADIUS) {
                    continue;
                }

                if (entity instanceof Mob mob && mob.getLeashHolder() == agent) {
                    statusBuilder.addLeashedEntityIds(mob.getId());
                }

                boolean visible = true;
                if (dist > ENTITY_LOS_BYPASS_DISTANCE) {
                    net.minecraft.world.phys.Vec3 entityEye = entity.getEyePosition();
                    ClipContext clipContext = new ClipContext(
                            agentEye,
                            entityEye,
                            ClipContext.Block.VISUAL,
                            ClipContext.Fluid.NONE,
                            agent
                    );
                    BlockHitResult hitResult = level.clip(clipContext);
                    if (hitResult.getType() == HitResult.Type.BLOCK) {
                        visible = false;
                    }
                }

                if (visible) {
                    VisibleEntity.Builder veBuilder = VisibleEntity.newBuilder()
                            .setEntityId(entity.getId())
                            .setUuid(entity.getUUID().toString())
                            .setEntityType(BuiltInRegistries.ENTITY_TYPE.getKey(entity.getType()).toString())
                            .setDisplayName(entity.getName().getString())
                            .setPosition(toVec3Proto(entity.getX(), entity.getY(), entity.getZ()))
                            .setDistance((float) dist)
                            .setHealth(entity instanceof LivingEntity living ? living.getHealth() : 0.0f)
                            .setIsHostile(isHostileEntity(entity))
                            .setIsTamed(isTamedEntity(entity))
                            .setHeldItemId(getHeldItemId(entity))
                            .setFuseTicks(getCreeperFuseTicks(entity))
                            .setIsBaby(entity instanceof LivingEntity le && le.isBaby())
                            .setIsSheared(entity instanceof net.minecraft.world.entity.animal.Sheep sheep && sheep.isSheared());

                    frameBuilder.addVisibleEntities(veBuilder.build());
                }
            }
        }

        // 6. Interesting Blocks & Farmland Survey within R = 16 blocks
        if (deathEvent == null && level != null) {
            collectInterestingBlocks(agent, level, frameBuilder);
            frameBuilder.setGroundSurvey(GroundSurveyor.survey(level, agent.blockPosition()));
        }

        // 7. Events
        if (damageEvent != null) {
            frameBuilder.setLastDamageTaken(damageEvent);
        }
        if (deathEvent != null) {
            frameBuilder.setDeathEvent(deathEvent);
        }

        // 8. Pending incoming chat events, trade requests, and afferent reflex notices (ADR-015)
        List<com.civquest.mod.grpc.v1.ChatEvent> chats = agent.pollIncomingChats();
        if (chats != null && !chats.isEmpty()) {
            frameBuilder.addAllIncomingChats(chats);
        }
        com.civquest.mod.grpc.v1.TradeRequest pendingTrade = agent.pollPendingTrade();
        if (pendingTrade != null) {
            frameBuilder.setPendingTrade(pendingTrade);
        }
        List<com.civquest.mod.grpc.v1.ReflexNotice> reflexNotices = agent.pollReflexNotices();
        if (reflexNotices != null && !reflexNotices.isEmpty()) {
            frameBuilder.addAllReflexNotices(reflexNotices);
        }
        com.civquest.mod.grpc.v1.HorizonSurveyReport horizonSurvey = agent.pollHorizonSurveyReport();
        if (horizonSurvey != null) {
            frameBuilder.setHorizonSurvey(horizonSurvey);
        }

        // 9. MotorPDA IntentReceipt & sequence acknowledgment (Phase 2 3-Tier PDA Continuum)
        IntentReceipt receipt = null;
        if (agent.getIntentActuator() != null) {
            receipt = agent.getIntentActuator().getCurrentReceipt(agent);
        } else if (agent.getMotorFSM() != null) {
            receipt = agent.getMotorFSM().getCurrentReceipt();
        }
        if (receipt != null) {
            frameBuilder.setReceipt(receipt);
        }
        if (agent.getMotorFSM() != null && agent.getMotorFSM().getLastProcessedSequenceId() > 0) {
            frameBuilder.setLastProcessedSequenceId(agent.getMotorFSM().getLastProcessedSequenceId());
        }

        if (com.civquest.mod.actuator.intent.FishingHandler.isCast(agent)) {
            net.minecraft.world.entity.projectile.FishingHook hook = agent.fishing;
            statusBuilder.setFishing(com.civquest.mod.grpc.v1.FishingState.newBuilder()
                    .setCast(true)
                    // A floating bobber rides the surface and isInWater() can flicker: also accept a water cell.
                    .setInWater(hook.isInWater() || (level != null
                            && level.getFluidState(hook.blockPosition()).is(net.minecraft.tags.FluidTags.WATER)))
                    .setBite(com.civquest.mod.actuator.intent.FishingHandler.isBiting(agent))
                    .setBobberPos(toVec3Proto(hook.getX(), hook.getY(), hook.getZ()))
                    .build());
        }

        frameBuilder.setStatus(statusBuilder.build());
        return frameBuilder.build();
    }

    public static Weather determineWeather(Level level) {
        if (level == null) {
            return Weather.WEATHER_CLEAR;
        }
        if (level.isThundering()) {
            return Weather.WEATHER_THUNDER;
        }
        if (level.isRaining()) {
            return Weather.WEATHER_RAIN;
        }
        return Weather.WEATHER_CLEAR;
    }

    public static String resolveBiomeId(Level level, BlockPos pos) {
        if (level == null || pos == null) {
            return "unknown";
        }
        try {
            return level.getBiome(pos)
                    .unwrapKey()
                    .map(k -> k.location().toString())
                    .orElse("unknown");
        } catch (Throwable t) {
            return "unknown";
        }
    }

    /**
     * Determines the raw ambient light level at the specified position (0-15).
     */
    public static int getLightLevel(Level level, BlockPos pos) {
        if (level == null || pos == null) {
            return 0;
        }
        try {
            return level.getMaxLocalRawBrightness(pos);
        } catch (Throwable t) {
            return 0;
        }
    }

    public static boolean isHostileEntity(Entity entity) {
        if (entity == null) {
            return false;
        }
        return entity instanceof Enemy;
    }

    public static boolean isTamedEntity(Entity entity) {
        if (entity instanceof TamableAnimal tamable) {
            return tamable.isTame();
        }
        return false;
    }

    public static String getHeldItemId(Entity entity) {
        if (entity instanceof LivingEntity living) {
            ItemStack held = living.getMainHandItem();
            if (held != null && !held.isEmpty()) {
                return BuiltInRegistries.ITEM.getKey(held.getItem()).toString();
            }
        }
        return "";
    }

    public static int getCreeperFuseTicks(Entity entity) {
        if (!(entity instanceof Creeper creeper)) {
            return 0;
        }
        if (creeper.isIgnited()) {
            return 30;
        }
        float swelling = creeper.getSwelling(0.0f);
        if (swelling > 0.0f || creeper.getSwellDir() != 0) {
            return Math.round(swelling * 30.0f);
        }
        return 0;
    }

    /**
     * Collects visible interesting blocks within R = 16 and performs farmland survey.
     * Explicitly samples blocks at and directly below agent's feet (feetPos = agent.blockPosition(),
     * belowFeet = feetPos.below()) to ensure underfoot terrain (grass_block, dirt, dirt_path) is always
     * delivered in interesting_blocks for paving and locomotion reflexes.
     */
    public void collectInterestingBlocks(AgentEntity agent, Level level, TelemetryFrame.Builder frameBuilder) {
        if (agent == null || level == null) {
            return;
        }

        Set<BlockPos> addedPositions = new HashSet<>();
        BlockPos center = agent.blockPosition();
        BlockPos feetPos = center;
        BlockPos belowFeet = feetPos.below();

        // Explicitly sample blocks around agent for immediate pit/trench navigation, unsticking, and staircase carving
        List<BlockPos> immediateSamples = new ArrayList<>();
        immediateSamples.add(feetPos);
        immediateSamples.add(belowFeet);
        immediateSamples.add(feetPos.above(2)); // Overhead jump clearance
        // A body on a ladder, all but up to the next rung, hangs and steps off a cell higher (cq-htv.1)
        immediateSamples.add(feetPos.above(3));
        // The agent's own column below: the wall a ladder would hang on after a descent (cq-htv.4)
        for (int depth = 1; depth <= 4; depth++) {
            immediateSamples.add(feetPos.below(depth));
        }
        for (net.minecraft.core.Direction dir : net.minecraft.core.Direction.Plane.HORIZONTAL) {
            // Distance 1: feet, eye, and headroom
            immediateSamples.add(feetPos.relative(dir));
            immediateSamples.add(feetPos.above().relative(dir));
            immediateSamples.add(feetPos.above(2).relative(dir));
            // Distance 2: step-up ledge, eye, and headroom for continuing staircase
            immediateSamples.add(feetPos.relative(dir, 2));
            immediateSamples.add(feetPos.above().relative(dir, 2));
            immediateSamples.add(feetPos.above(2).relative(dir, 2));
            immediateSamples.add(feetPos.above(3).relative(dir));
            // Ground below the neighbouring column (void-edge / deep-drop reflex, cq-71l.13)
            for (int depth = 1; depth <= 4; depth++) {
                immediateSamples.add(feetPos.relative(dir).below(depth));
            }
        }
        for (BlockPos footPos : immediateSamples) {
            if (level.hasChunkAt(footPos) && !addedPositions.contains(footPos)) {
                BlockState state = level.getBlockState(footPos);
                if (!state.isAir()) {
                    String blockId = BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString();
                    String stateString = formatBlockProperties(state);
                    frameBuilder.addInterestingBlocks(VisibleBlock.newBuilder()
                            .setPos(toBlockPosProto(footPos))
                            .setBlockId(blockId)
                            .setBlockStateString(stateString)
                            .build());
                    addedPositions.add(footPos.immutable());
                }
            }
        }

        int radius = BLOCK_SCAN_RADIUS;
        int radiusSq = radius * radius;
        BlockPos.MutableBlockPos mpos = new BlockPos.MutableBlockPos();

        int totalFarmlandBlocks = 0;
        int matureCropCount = 0;
        Map<String, Integer> matureCropFrequency = new HashMap<>();
        int farmMinX = Integer.MAX_VALUE, farmMinY = Integer.MAX_VALUE, farmMinZ = Integer.MAX_VALUE;
        int farmMaxX = Integer.MIN_VALUE, farmMaxY = Integer.MIN_VALUE, farmMaxZ = Integer.MIN_VALUE;

        int minBuildHeight = level.getMinBuildHeight();
        int maxBuildHeight = level.getMaxBuildHeight();

        int lastChunkX = Integer.MIN_VALUE;
        int lastChunkZ = Integer.MIN_VALUE;
        boolean lastChunkLoaded = false;

        List<BlockPos> logCandidates = new ArrayList<>();
        List<VisibleBlock> nonLogCandidates = new ArrayList<>();
        List<BlockPos> waterCandidates = new ArrayList<>();
        List<BlockPos> oreCandidates = new ArrayList<>();
        List<BlockPos> stoneCandidates = new ArrayList<>();
        List<BlockPos> wildFoodCandidates = new ArrayList<>();
        List<BlockPos> caveCandidates = new ArrayList<>();

        for (int dy = -radius; dy <= radius; dy++) {
            int y = center.getY() + dy;
            if (y < minBuildHeight || y >= maxBuildHeight) {
                continue;
            }
            int remRadiusSq = radiusSq - dy * dy;
            if (remRadiusSq < 0) continue;
            int maxDx = (int) Math.sqrt(remRadiusSq);
            for (int dx = -maxDx; dx <= maxDx; dx++) {
                int remZSq = remRadiusSq - dx * dx;
                if (remZSq < 0) continue;
                int maxDz = (int) Math.sqrt(remZSq);
                for (int dz = -maxDz; dz <= maxDz; dz++) {
                    mpos.set(center.getX() + dx, y, center.getZ() + dz);
                    int curChunkX = mpos.getX() >> 4;
                    int curChunkZ = mpos.getZ() >> 4;
                    if (curChunkX != lastChunkX || curChunkZ != lastChunkZ) {
                        lastChunkX = curChunkX;
                        lastChunkZ = curChunkZ;
                        lastChunkLoaded = level.hasChunkAt(mpos);
                    }
                    if (!lastChunkLoaded) {
                        continue;
                    }

                    BlockState state = level.getBlockState(mpos);
                    if (state.isAir()) {
                        continue;
                    }

                    if (isSurfaceWater(level, state, mpos)) {
                        waterCandidates.add(mpos.immutable());
                    }

                    if (isOre(state)) {
                        if (hasOpenFace(level, mpos)) {
                            oreCandidates.add(mpos.immutable());
                        }
                    } else if (isWildFood(state)) {
                        wildFoodCandidates.add(mpos.immutable());
                    } else if (isNaturalStone(state)) {
                        if (dy >= 0 && dy <= STONE_SCAN_UP && Math.abs(dx) <= STONE_SCAN_REACH
                                && Math.abs(dz) <= STONE_SCAN_REACH && hasOpenFace(level, mpos)
                                && (state.is(Blocks.STONE) || state.is(Blocks.DEEPSLATE))) {
                            stoneCandidates.add(mpos.immutable());
                        }
                        if (Math.abs(dy) <= CAVE_SCAN_HEIGHT && isCaveEntrance(level, mpos)) {
                            caveCandidates.add(mpos.immutable());
                        }
                    }

                    if (isInterestingBlock(state)) {
                        if (isLogBlock(state)) {
                            if (!addedPositions.contains(mpos)) {
                                logCandidates.add(mpos.immutable());
                            }
                        } else if (nonLogCandidates.size() < MAX_INTERESTING_BLOCKS && !addedPositions.contains(mpos)) {
                            String blockId = BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString();
                            String stateString = formatBlockProperties(state);
                            nonLogCandidates.add(VisibleBlock.newBuilder()
                                    .setPos(toBlockPosProto(mpos))
                                    .setBlockId(blockId)
                                    .setBlockStateString(stateString)
                                    .build());
                            addedPositions.add(mpos.immutable());
                        }
                    }

                    if (isFarmland(state)) {
                        totalFarmlandBlocks++;
                        farmMinX = Math.min(farmMinX, mpos.getX());
                        farmMinY = Math.min(farmMinY, mpos.getY());
                        farmMinZ = Math.min(farmMinZ, mpos.getZ());
                        farmMaxX = Math.max(farmMaxX, mpos.getX());
                        farmMaxY = Math.max(farmMaxY, mpos.getY());
                        farmMaxZ = Math.max(farmMaxZ, mpos.getZ());
                    }

                    if (isCrop(state)) {
                        if (isMatureCrop(state)) {
                            matureCropCount++;
                            String cropId = BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString();
                            matureCropFrequency.merge(cropId, 1, Integer::sum);
                            farmMinX = Math.min(farmMinX, mpos.getX());
                            farmMinY = Math.min(farmMinY, mpos.getY());
                            farmMinZ = Math.min(farmMinZ, mpos.getZ());
                            farmMaxX = Math.max(farmMaxX, mpos.getX());
                            farmMaxY = Math.max(farmMaxY, mpos.getY());
                            farmMaxZ = Math.max(farmMaxZ, mpos.getZ());
                        }
                    }
                }
            }
        }

        // Reserve up to MAX_LOG_BLOCKS slots for the closest logs before filling remaining capacity with non-log blocks.
        if (!logCandidates.isEmpty() && frameBuilder.getInterestingBlocksCount() < MAX_INTERESTING_BLOCKS) {
            logCandidates.sort((a, b) -> Double.compare(a.distSqr(center), b.distSqr(center)));
            int logsAdded = 0;
            for (BlockPos logPos : logCandidates) {
                if (logsAdded >= MAX_LOG_BLOCKS || frameBuilder.getInterestingBlocksCount() >= MAX_INTERESTING_BLOCKS) {
                    break;
                }
                if (addedPositions.contains(logPos)) {
                    continue;
                }
                BlockState state = level.getBlockState(logPos);
                if (!state.isAir()) {
                    String blockId = BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString();
                    String stateString = formatBlockProperties(state);
                    frameBuilder.addInterestingBlocks(VisibleBlock.newBuilder()
                            .setPos(toBlockPosProto(logPos))
                            .setBlockId(blockId)
                            .setBlockStateString(stateString)
                            .build());
                    addedPositions.add(logPos);
                    logsAdded++;
                }
            }
        }

        // Surface water (source block with open water-free space above) so fishing can find a pond: the
        // nearest MAX_WATER_BLOCKS cells, ahead of the generic non-log candidates.
        if (!waterCandidates.isEmpty()) {
            waterCandidates.sort((a, b) -> Double.compare(a.distSqr(center), b.distSqr(center)));
            int waterAdded = 0;
            for (BlockPos wp : waterCandidates) {
                if (waterAdded >= MAX_WATER_BLOCKS || frameBuilder.getInterestingBlocksCount() >= MAX_INTERESTING_BLOCKS) {
                    break;
                }
                if (addedPositions.contains(wp)) {
                    continue;
                }
                frameBuilder.addInterestingBlocks(VisibleBlock.newBuilder()
                        .setPos(toBlockPosProto(wp))
                        .setBlockId("minecraft:water")
                        .setBlockStateString("level=0")
                        .build());
                addedPositions.add(wp);
                waterAdded++;
            }
        }

        // Cave mouths go first so the ceiling block keeps the cave id rather than its stone one.
        addCaveEntrances(frameBuilder, center, caveCandidates, addedPositions);
        addNearest(level, frameBuilder, center, oreCandidates, MAX_ORE_BLOCKS, addedPositions);
        addNearest(level, frameBuilder, center, wildFoodCandidates, MAX_WILD_FOOD_BLOCKS, addedPositions);
        addNearest(level, frameBuilder, center, stoneCandidates, MAX_STONE_BLOCKS, addedPositions);

        for (VisibleBlock nonLog : nonLogCandidates) {
            if (frameBuilder.getInterestingBlocksCount() >= MAX_INTERESTING_BLOCKS) {
                break;
            }
            frameBuilder.addInterestingBlocks(nonLog);
        }

        markRefusedBreaks(level, frameBuilder);

        if ((totalFarmlandBlocks > 0 || matureCropCount > 0) && farmMinX <= farmMaxX) {
            String primaryCropId = matureCropCount > 0 ? matureCropFrequency.entrySet().stream()
                    .max(Map.Entry.comparingByValue())
                    .map(Map.Entry::getKey)
                    .orElse("") : "";

            FarmlandSurveyEvent survey = FarmlandSurveyEvent.newBuilder()
                    .setBounds(BoundingBoxProto.newBuilder()
                            .setMin(BlockPosProto.newBuilder().setX(farmMinX).setY(farmMinY).setZ(farmMinZ).build())
                            .setMax(BlockPosProto.newBuilder().setX(farmMaxX).setY(farmMaxY).setZ(farmMaxZ).build())
                            .build())
                    .setPrimaryCropId(primaryCropId)
                    .setMatureCropCount(matureCropCount)
                    .setTotalFarmlandBlocks(totalFarmlandBlocks)
                    .setInferredOwnerUuid("")
                    .build();
            frameBuilder.setFarmlandSurvey(survey);
        }
    }

    /**
     * Says which of the collected blocks the breaker would refuse from anywhere (cq-6nz), by the
     * breaker's own rule, so the orchestrator does not ask for them.
     */
    private static void markRefusedBreaks(Level level, TelemetryFrame.Builder frameBuilder) {
        for (int i = 0; i < frameBuilder.getInterestingBlocksCount(); i++) {
            VisibleBlock block = frameBuilder.getInterestingBlocks(i);
            BlockPos pos = new BlockPos(block.getPos().getX(), block.getPos().getY(), block.getPos().getZ());
            if (!BlockBreaker.isBreakable(level, pos)) {
                frameBuilder.setInterestingBlocks(i, block.toBuilder().setBreakRefused(true).build());
            }
        }
    }

    private void addNearest(Level level, TelemetryFrame.Builder frameBuilder, BlockPos center, List<BlockPos> candidates,
                            int cap, Set<BlockPos> addedPositions) {
        candidates.sort((a, b) -> Double.compare(a.distSqr(center), b.distSqr(center)));
        int added = 0;
        for (BlockPos pos : candidates) {
            if (added >= cap || frameBuilder.getInterestingBlocksCount() >= MAX_INTERESTING_BLOCKS) {
                return;
            }
            if (!addedPositions.add(pos)) {
                continue;
            }
            BlockState state = level.getBlockState(pos);
            frameBuilder.addInterestingBlocks(VisibleBlock.newBuilder()
                    .setPos(toBlockPosProto(pos))
                    .setBlockId(BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString())
                    .setBlockStateString(formatBlockProperties(state))
                    .build());
            added++;
        }
    }

    /** Reports the nearest cave mouths, one per mouth: candidates within 8 blocks of one taken are dropped. */
    private void addCaveEntrances(TelemetryFrame.Builder frameBuilder, BlockPos center, List<BlockPos> candidates,
                                  Set<BlockPos> addedPositions) {
        candidates.sort((a, b) -> Double.compare(a.distSqr(center), b.distSqr(center)));
        List<BlockPos> taken = new ArrayList<>();
        for (BlockPos pos : candidates) {
            if (taken.size() >= MAX_CAVE_ENTRANCES || frameBuilder.getInterestingBlocksCount() >= MAX_INTERESTING_BLOCKS) {
                return;
            }
            if (taken.stream().anyMatch(t -> t.distSqr(pos) < 64.0) || !addedPositions.add(pos)) {
                continue;
            }
            taken.add(pos);
            frameBuilder.addInterestingBlocks(VisibleBlock.newBuilder()
                    .setPos(toBlockPosProto(pos))
                    .setBlockId(CAVE_ENTRANCE_ID)
                    .build());
        }
    }

    public static boolean isOre(BlockState state) {
        return state.is(net.neoforged.neoforge.common.Tags.Blocks.ORES) || state.is(Blocks.AMETHYST_CLUSTER);
    }

    public static boolean isWildFood(BlockState state) {
        return state.is(Blocks.SWEET_BERRY_BUSH) || state.is(Blocks.BROWN_MUSHROOM) || state.is(Blocks.RED_MUSHROOM);
    }

    private static boolean isNaturalStone(BlockState state) {
        return state.is(net.minecraft.tags.BlockTags.BASE_STONE_OVERWORLD);
    }

    private static boolean hasOpenFace(Level level, BlockPos pos) {
        for (net.minecraft.core.Direction dir : net.minecraft.core.Direction.values()) {
            BlockPos side = pos.relative(dir);
            if (level.hasChunkAt(side) && level.getBlockState(side).isAir()) {
                return true;
            }
        }
        return false;
    }

    private static boolean isAirAt(Level level, BlockPos pos) {
        return level.hasChunkAt(pos) && level.getBlockState(pos).isAir();
    }

    /** Whether something solid stands above pos (leaves do not count). */
    private static boolean isCovered(Level level, BlockPos pos) {
        return level.getHeight(net.minecraft.world.level.levelgen.Heightmap.Types.MOTION_BLOCKING_NO_LEAVES,
                pos.getX(), pos.getZ()) > pos.getY() + 1;
    }

    /**
     * Whether {@code ceiling} roofs the mouth of a cave: head-high air under it, open to the sky within
     * a few blocks one way, and running on under cover the other way. An overhang has no depth.
     */
    public static boolean isCaveEntrance(Level level, BlockPos ceiling) {
        BlockPos head = ceiling.below();
        if (!isAirAt(level, head) || !isAirAt(level, head.below()) || !isCovered(level, head)) {
            return false;
        }
        for (net.minecraft.core.Direction dir : net.minecraft.core.Direction.Plane.HORIZONTAL) {
            boolean opens = false;
            for (int k = 1; k <= CAVE_OPENING_REACH && !opens; k++) {
                BlockPos out = head.relative(dir, k);
                if (!isAirAt(level, out)) {
                    break;
                }
                opens = !isCovered(level, out);
            }
            if (!opens) {
                continue;
            }
            boolean deep = true;
            for (int k = 1; k <= CAVE_DEPTH && deep; k++) {
                BlockPos in = head.relative(dir.getOpposite(), k);
                deep = isAirAt(level, in) && isCovered(level, in);
            }
            if (deep) {
                return true;
            }
        }
        return false;
    }

    public static boolean isLogBlock(BlockState state) {
        if (state == null || state.isAir()) {
            return false;
        }
        try {
            if (state.is(net.minecraft.tags.BlockTags.LOGS)) {
                return true;
            }
        } catch (Throwable ignored) {
        }
        if (state.is(Blocks.OAK_LOG)
                || state.is(Blocks.SPRUCE_LOG)
                || state.is(Blocks.BIRCH_LOG)
                || state.is(Blocks.JUNGLE_LOG)
                || state.is(Blocks.ACACIA_LOG)
                || state.is(Blocks.DARK_OAK_LOG)
                || state.is(Blocks.CHERRY_LOG)
                || state.is(Blocks.MANGROVE_LOG)) {
            return true;
        }
        Block block = state.getBlock();
        if (block instanceof net.minecraft.world.level.block.RotatedPillarBlock) {
            try {
                String key = BuiltInRegistries.BLOCK.getKey(block).toString().toLowerCase();
                if (key.endsWith("_log") || key.endsWith("_wood") || key.endsWith("_stem")) {
                    return true;
                }
            } catch (Throwable ignored) {
            }
        }
        return false;
    }

    /** A still-water source block whose cell above holds no fluid: a fishable surface cell. */
    public static boolean isSurfaceWater(Level level, BlockState state, BlockPos pos) {
        if (state == null || !state.is(Blocks.WATER)) {
            return false;
        }
        if (state.getValue(net.minecraft.world.level.block.LiquidBlock.LEVEL) != 0) {
            return false;
        }
        return level.getBlockState(pos.above()).getFluidState().isEmpty();
    }

    public static boolean isInterestingBlock(BlockState state) {
        if (state == null || state.isAir()) {
            return false;
        }
        try {
            if (state.is(INTERESTING_BLOCKS)) {
                return true;
            }
        } catch (Throwable ignored) {
            // In unit test environments where registry tags are uninitialized
        }

        if (isLogBlock(state)) {
            return true;
        }

        Block block = state.getBlock();
        return block instanceof FarmBlock
                || block instanceof CropBlock
                || block instanceof BedBlock
                || block instanceof DoorBlock
                || block instanceof ChestBlock
                || block instanceof FurnaceBlock
                || block instanceof CampfireBlock
                || block instanceof CraftingTableBlock
                || state.is(Blocks.CRAFTING_TABLE)
                || state.is(Blocks.FURNACE)
                || state.is(Blocks.BLAST_FURNACE)
                || state.is(Blocks.SMOKER)
                || state.is(Blocks.CAMPFIRE)
                || state.is(Blocks.SOUL_CAMPFIRE)
                || state.is(Blocks.TORCH)
                || state.is(Blocks.WALL_TORCH)
                || state.is(Blocks.LANTERN)
                || state.is(Blocks.SOUL_LANTERN)
                || state.is(Blocks.CHEST)
                || state.is(Blocks.TRAPPED_CHEST)
                || state.is(Blocks.BARREL)
                || state.is(Blocks.FARMLAND)
                || state.is(Blocks.COMPOSTER)
                || state.is(Blocks.BEEHIVE)
                || state.is(Blocks.BEE_NEST)
                || state.is(Blocks.LECTERN)
                || state.is(Blocks.BELL);
    }

    public static boolean isFarmland(BlockState state) {
        if (state == null) {
            return false;
        }
        return state.getBlock() instanceof FarmBlock || state.is(Blocks.FARMLAND);
    }

    public static boolean isCrop(BlockState state) {
        if (state == null) {
            return false;
        }
        return state.getBlock() instanceof CropBlock
                || state.is(Blocks.WHEAT)
                || state.is(Blocks.CARROTS)
                || state.is(Blocks.POTATOES)
                || state.is(Blocks.BEETROOTS);
    }

    public static boolean isMatureCrop(BlockState state) {
        if (state == null) {
            return false;
        }
        if (state.getBlock() instanceof CropBlock crop) {
            return crop.isMaxAge(state);
        }
        if (state.hasProperty(BlockStateProperties.AGE_7)) {
            return state.getValue(BlockStateProperties.AGE_7) >= 7;
        }
        if (state.hasProperty(BlockStateProperties.AGE_3)) {
            return state.getValue(BlockStateProperties.AGE_3) >= 3;
        }
        return false;
    }

    public static String formatBlockProperties(BlockState state) {
        if (state == null || state.getValues().isEmpty()) {
            return "";
        }
        return state.getValues().entrySet().stream()
                .map(entry -> entry.getKey().getName() + "=" + getPropertyValueName(entry.getKey(), entry.getValue()))
                .sorted()
                .collect(Collectors.joining(","));
    }

    @SuppressWarnings("unchecked")
    private static <T extends Comparable<T>> String getPropertyValueName(Property<T> property, Comparable<?> value) {
        return property.getName((T) value);
    }

    public static ItemStackProto serializeItemStack(ItemStack stack, int slot) {
        if (stack == null || stack.isEmpty()) {
            return ItemStackProto.getDefaultInstance();
        }
        String itemId = BuiltInRegistries.ITEM.getKey(stack.getItem()).toString();
        int count = stack.getCount();
        int durability = stack.isDamageableItem() ? (stack.getMaxDamage() - stack.getDamageValue()) : 0;
        int maxDurability = stack.getMaxDamage();
        String customName = stack.get(DataComponents.CUSTOM_NAME) != null
                ? stack.get(DataComponents.CUSTOM_NAME).getString()
                : "";

        return ItemStackProto.newBuilder()
                .setItemId(itemId)
                .setCount(count)
                .setSlot(slot)
                .setDurability(durability)
                .setMaxDurability(maxDurability)
                .setCustomName(customName)
                .build();
    }

    /** What the body is standing in and wearing: logged by the orchestrator for diagnosis (cq-49c). */
    private static void addDiagnostics(AgentEntity agent, Level level, AgentStatus.Builder status) {
        status.setFrozenTicks(agent.getTicksFrozen());
        if (level != null && agent.blockPosition() != null) {
            BlockPos feet = agent.blockPosition();
            status.setFeetBlock(blockId(level, feet))
                    .setHeadBlock(blockId(level, BlockPos.containing(agent.getX(), agent.getEyeY(), agent.getZ())))
                    .setGroundBlock(blockId(level, feet.below()));
        }
        for (net.minecraft.world.entity.EquipmentSlot slot : net.minecraft.world.entity.EquipmentSlot.values()) {
            ItemStack worn = agent.getItemBySlot(slot);
            if (worn != null && !worn.isEmpty()) {
                status.addEquipment(serializeItemStack(worn, slot.ordinal()));
            }
        }
    }

    private static String blockId(Level level, BlockPos pos) {
        if (!level.hasChunkAt(pos)) {
            return "";
        }
        var state = level.getBlockState(pos);
        return state == null || state.getBlock() == null ? "" : BuiltInRegistries.BLOCK.getKey(state.getBlock()).toString();
    }

    public static DamageSourceType mapDamageSourceType(DamageSource source) {
        if (source == null) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_UNSPECIFIED;
        }
        if (source.is(DamageTypeTags.IS_PROJECTILE) || source.getDirectEntity() instanceof Projectile) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_ARROW;
        }
        if (source.is(DamageTypeTags.IS_EXPLOSION)) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_EXPLOSION;
        }
        if (source.is(DamageTypeTags.IS_FALL)) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_FALL;
        }
        if (source.is(DamageTypeTags.IS_FIRE)) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_LAVA;
        }
        if (source.is(DamageTypeTags.IS_DROWNING)) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_DROWN;
        }
        Entity attacker = source.getEntity();
        if (attacker instanceof Player) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_PLAYER;
        }
        if (attacker instanceof Mob || attacker instanceof Monster) {
            return DamageSourceType.DAMAGE_SOURCE_TYPE_MOB;
        }
        return DamageSourceType.DAMAGE_SOURCE_TYPE_UNSPECIFIED;
    }

    public static DamageEvent buildDamageEvent(DamageSource source, float damageAmount) {
        DamageEvent.Builder builder = DamageEvent.newBuilder()
                .setSourceType(mapDamageSourceType(source))
                .setDamageAmount(damageAmount);
        if (source != null) {
            if (source.getMsgId() != null) {
                builder.setDamageType(source.getMsgId());
            }
            Entity attacker = source.getEntity();
            if (attacker == null) {
                attacker = source.getDirectEntity();
            }
            if (attacker != null) {
                builder.setAttackerEntityId(attacker.getId());
                builder.setAttackerUuid(attacker.getUUID().toString());
                builder.setAttackerName(attacker.getName().getString());
            }
        }
        return builder.build();
    }

    public static DeathEvent buildDeathEvent(AgentEntity agent, DamageSource cause) {
        if (agent == null) {
            return DeathEvent.getDefaultInstance();
        }
        DeathEvent.Builder deathBuilder = DeathEvent.newBuilder()
                .setAgentId(agent.getAgentId() != null ? agent.getAgentId() : "")
                .setWorldTick(agent.level() != null ? agent.level().getGameTime() : 0L)
                .setDeathLocation(toVec3Proto(agent.getX(), agent.getY(), agent.getZ()))
                .setDamageSource(cause != null && cause.getMsgId() != null ? cause.getMsgId() : "generic");

        if (cause != null) {
            Entity killer = cause.getEntity();
            if (killer == null) {
                killer = cause.getDirectEntity();
            }
            if (killer != null) {
                deathBuilder.setKillerEntityId(killer.getId());
                deathBuilder.setKillerUuid(killer.getUUID().toString());
                deathBuilder.setKillerDisplayName(killer.getName().getString());
                if (killer instanceof Player && !deathBuilder.getDamageSource().contains("player")) {
                    deathBuilder.setDamageSource("player." + deathBuilder.getDamageSource());
                }
            }
        }

        Inventory inventory = agent.getInventory();
        if (inventory != null) {
            for (int i = 0; i < inventory.getContainerSize(); i++) {
                ItemStack stack = inventory.getItem(i);
                if (stack != null && !stack.isEmpty()) {
                    deathBuilder.addDroppedLoot(serializeItemStack(stack, i));
                }
            }
        }

        return deathBuilder.build();
    }

    public static com.civquest.mod.grpc.v1.Vec3 toVec3Proto(net.minecraft.world.phys.Vec3 vec) {
        if (vec == null) {
            return com.civquest.mod.grpc.v1.Vec3.getDefaultInstance();
        }
        return com.civquest.mod.grpc.v1.Vec3.newBuilder()
                .setX(vec.x)
                .setY(vec.y)
                .setZ(vec.z)
                .build();
    }

    public static com.civquest.mod.grpc.v1.Vec3 toVec3Proto(double x, double y, double z) {
        return com.civquest.mod.grpc.v1.Vec3.newBuilder()
                .setX(x)
                .setY(y)
                .setZ(z)
                .build();
    }

    public static BlockPosProto toBlockPosProto(BlockPos pos) {
        if (pos == null) {
            return BlockPosProto.getDefaultInstance();
        }
        return BlockPosProto.newBuilder()
                .setX(pos.getX())
                .setY(pos.getY())
                .setZ(pos.getZ())
                .build();
    }
}
