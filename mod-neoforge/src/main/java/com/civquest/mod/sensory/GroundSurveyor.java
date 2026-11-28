package com.civquest.mod.sensory;

import com.civquest.mod.actuator.BlockBreaker;
import com.civquest.mod.grpc.v1.BlockPosProto;
import com.civquest.mod.grpc.v1.GroundSurvey;
import net.minecraft.core.BlockPos;
import net.minecraft.tags.BlockTags;
import net.minecraft.tags.FluidTags;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.Blocks;
import net.minecraft.world.level.block.LeavesBlock;
import net.minecraft.world.level.block.state.BlockState;

/**
 * Reports the ground round and under an agent, column by column, so that the orchestrator can
 * level a site before building on it (cq-vce). Go's simulator mirrors it.
 */
public final class GroundSurveyor {
    /** Columns reported each side of the agent's own. */
    public static final int REACH = 8;
    /** Cells below the feet, and cells per column (a mask is 32 bits). */
    public static final int DOWN = 8;
    public static final int HEIGHT = 20;

    private static final int TRUNK_BELOW = 16;
    private static final int TRUNK_ABOVE = 24;

    private GroundSurveyor() {
    }

    public static GroundSurvey survey(Level level, BlockPos feet) {
        int size = 2 * REACH + 1;
        BlockPos origin = feet.offset(-REACH, -DOWN, -REACH);
        GroundSurvey.Builder out = GroundSurvey.newBuilder()
                .setOrigin(BlockPosProto.newBuilder().setX(origin.getX()).setY(origin.getY()).setZ(origin.getZ()))
                .setSize(size)
                .setHeight(HEIGHT);
        BlockPos.MutableBlockPos pos = new BlockPos.MutableBlockPos();
        for (int dz = 0; dz < size; dz++) {
            for (int dx = 0; dx < size; dx++) {
                int terrain = 0;
                int occupied = 0;
                int kept = 0;
                int water = 0;
                int lava = 0;
                int soil = 0;
                pos.set(origin.getX() + dx, origin.getY(), origin.getZ() + dz);
                boolean loaded = level.hasChunkAt(pos);
                for (int dy = 0; loaded && dy < HEIGHT; dy++) {
                    pos.setY(origin.getY() + dy);
                    BlockState state = level.getBlockState(pos);
                    if (state.isAir()) {
                        continue;
                    }
                    int bit = 1 << dy;
                    if (state.getFluidState().is(FluidTags.WATER)) {
                        water |= bit;
                    } else if (state.getFluidState().is(FluidTags.LAVA)) {
                        lava |= bit;
                    }
                    if (isTerrain(level, pos, state)) {
                        terrain |= bit;
                    }
                    if (!state.canBeReplaced()) {
                        occupied |= bit;
                        if (!isNatural(level, pos, state) || !BlockBreaker.isBreakable(level, pos)) {
                            kept |= bit;
                        }
                    }
                    if (state.is(Blocks.DIRT) || state.is(Blocks.GRASS_BLOCK)) {
                        soil |= bit;
                    }
                }
                out.addTerrain(terrain).addOccupied(occupied).addKept(kept).addWater(water).addLava(lava).addSoil(soil);
            }
        }
        return out.build();
    }

    /** Solid ground to stand on: a tree is not ground. */
    private static boolean isTerrain(Level level, BlockPos pos, BlockState state) {
        return state.getFluidState().isEmpty() && !state.is(BlockTags.LEAVES) && !state.is(BlockTags.LOGS)
                && !state.getCollisionShape(level, pos).isEmpty();
    }

    /** What the world grew, which may be cleared from a site. Everything else is someone's. */
    static boolean isNatural(Level level, BlockPos pos, BlockState state) {
        if (state.is(BlockTags.LEAVES)) {
            return isGrownLeaves(state);
        }
        if (state.is(BlockTags.LOGS)) {
            return isTreeTrunk(level, pos);
        }
        return state.is(BlockTags.DIRT) || state.is(BlockTags.BASE_STONE_OVERWORLD) || state.is(BlockTags.SAND)
                || state.is(BlockTags.FLOWERS) || state.is(BlockTags.SAPLINGS) || SensoryFrustumCollector.isOre(state)
                || SensoryFrustumCollector.isWildFood(state) || state.is(Blocks.GRAVEL) || state.is(Blocks.CLAY)
                || state.is(Blocks.SANDSTONE) || state.is(Blocks.RED_SANDSTONE) || state.is(Blocks.SNOW)
                || state.is(Blocks.SNOW_BLOCK) || state.is(Blocks.ICE) || state.is(Blocks.PACKED_ICE)
                || state.is(Blocks.CACTUS) || state.is(Blocks.SUGAR_CANE);
    }

    private static boolean isGrownLeaves(BlockState state) {
        return state.hasProperty(LeavesBlock.PERSISTENT) && !state.getValue(LeavesBlock.PERSISTENT);
    }

    /** A log in a column that stands on earth and ends among leaves nobody placed. */
    private static boolean isTreeTrunk(Level level, BlockPos pos) {
        BlockPos base = pos.immutable();
        for (int i = 0; i < TRUNK_BELOW && level.getBlockState(base.below()).is(BlockTags.LOGS); i++) {
            base = base.below();
        }
        if (!level.getBlockState(base.below()).is(BlockTags.DIRT)) {
            return false;
        }
        BlockPos top = pos.immutable();
        for (int i = 0; i < TRUNK_ABOVE && level.getBlockState(top.above()).is(BlockTags.LOGS); i++) {
            top = top.above();
        }
        for (BlockPos near : BlockPos.betweenClosed(top.offset(-1, -1, -1), top.offset(1, 1, 1))) {
            BlockState state = level.getBlockState(near);
            if (state.is(BlockTags.LEAVES) && isGrownLeaves(state)) {
                return true;
            }
        }
        return false;
    }
}
