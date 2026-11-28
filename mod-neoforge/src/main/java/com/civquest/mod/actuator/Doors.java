package com.civquest.mod.actuator;

import com.civquest.mod.AgentEntity;
import net.minecraft.core.BlockPos;
import net.minecraft.world.phys.AABB;
import net.minecraft.world.phys.Vec3;

/** The doors, gates and hatches a walker opens on its way and shuts behind it. */
final class Doors {
    private final java.util.Map<BlockPos, Long> openedDoors = new java.util.HashMap<>();

    /** Whether a walker can open {@code state} and go through it. */
    public static boolean isPassableDoor(net.minecraft.world.level.block.state.BlockState state) {
        if (state == null) {
            return false;
        }
        try {
            if (state.is(net.minecraft.tags.BlockTags.MOB_INTERACTABLE_DOORS)
                    || state.is(net.minecraft.tags.BlockTags.WOODEN_DOORS)
                    || state.is(net.minecraft.tags.BlockTags.WOODEN_TRAPDOORS)
                    || state.is(net.minecraft.tags.BlockTags.FENCE_GATES)) {
                return true;
            }
            if (state.is(net.minecraft.world.level.block.Blocks.IRON_DOOR)
                    || state.is(net.minecraft.world.level.block.Blocks.IRON_TRAPDOOR)) {
                return false;
            }
            net.minecraft.world.level.block.Block b = state.getBlock();
            return b instanceof net.minecraft.world.level.block.DoorBlock
                    || b instanceof net.minecraft.world.level.block.FenceGateBlock
                    || b instanceof net.minecraft.world.level.block.TrapDoorBlock;
        } catch (Throwable ignored) {}
        return false;
    }

    /**
     * Shuts behind the agent the doors, gates and hatches it opened. Run every tick, walking or not: a
     * walk that ended just inside a door left it open all night (cq-390.8). While walking, one is shut
     * once the agent is past it (or after 100 ticks); at rest, as soon as it is not standing in it.
     */
    void closeBehind(AgentEntity agent, boolean walking, long navTick) {
        net.minecraft.world.level.Level level = agent != null ? agent.level() : null;
        if (level == null || openedDoors.isEmpty()) {
            return;
        }
        java.util.Iterator<java.util.Map.Entry<BlockPos, Long>> it = openedDoors.entrySet().iterator();
        while (it.hasNext()) {
            var entry = it.next();
            BlockPos pos = entry.getKey();
            if (agent.getBoundingBox() != null && agent.getBoundingBox().intersects(new AABB(pos))) {
                continue; // in the doorway
            }
            if (walking && agent.distanceToSqr(pos.getX() + 0.5, pos.getY() + 0.5, pos.getZ() + 0.5) <= 4.84
                    && navTick - entry.getValue() <= 100) {
                continue;
            }
            net.minecraft.world.level.block.state.BlockState state = level.getBlockState(pos);
            var open = net.minecraft.world.level.block.state.properties.BlockStateProperties.OPEN;
            if (isPassableDoor(state) && state.hasProperty(open) && state.getValue(open)) {
                if (state.getBlock() instanceof net.minecraft.world.level.block.DoorBlock door) {
                    door.setOpen(agent, level, state, pos, false);
                } else {
                    level.setBlockAndUpdate(pos, state.setValue(open, false));
                    level.gameEvent(agent, net.minecraft.world.level.gameevent.GameEvent.BLOCK_CLOSE, pos);
                }
            }
            it.remove();
        }
    }

    /** A trapdoor standing open that the agent did not open: a panel, such as a window's, and no way through. */
    boolean isStandingPanel(net.minecraft.world.level.block.state.BlockState state, BlockPos pos) {
        return state.getBlock() instanceof net.minecraft.world.level.block.TrapDoorBlock
                && state.getValue(net.minecraft.world.level.block.TrapDoorBlock.OPEN) && !openedDoors.containsKey(pos);
    }

    void openAhead(net.minecraft.world.level.Level level, AgentEntity agent, float headYaw, Vec3 currentPos, long navTick) {
        if (level == null || agent == null) {
            return;
        }

        // Open any closed passable doors directly ahead of the agent (within 1.5 blocks)
        double rad = Math.toRadians(headYaw);
        double fx = -Math.sin(rad);
        double fz = Math.cos(rad);
        for (double dist = 0.5; dist <= 1.5; dist += 0.5) {
            double px = currentPos.x + fx * dist;
            double pz = currentPos.z + fz * dist;
            for (int dy = 0; dy <= 1; dy++) {
                BlockPos checkPos = BlockPos.containing(px, currentPos.y + dy, pz);
                try {
                    net.minecraft.world.level.block.state.BlockState state = level.getBlockState(checkPos);
                    if (isPassableDoor(state)) {
                        boolean isOpen = state.hasProperty(net.minecraft.world.level.block.state.properties.BlockStateProperties.OPEN)
                                && state.getValue(net.minecraft.world.level.block.state.properties.BlockStateProperties.OPEN);
                        if (!isOpen) {
                            if (state.getBlock() instanceof net.minecraft.world.level.block.DoorBlock door) {
                                door.setOpen(agent, level, state, checkPos, true);
                            } else if (state.getBlock() instanceof net.minecraft.world.level.block.FenceGateBlock) {
                                level.setBlockAndUpdate(checkPos, state.setValue(net.minecraft.world.level.block.state.properties.BlockStateProperties.OPEN, true));
                                level.gameEvent(agent, net.minecraft.world.level.gameevent.GameEvent.BLOCK_OPEN, checkPos);
                            } else if (state.getBlock() instanceof net.minecraft.world.level.block.TrapDoorBlock) {
                                level.setBlockAndUpdate(checkPos, state.setValue(net.minecraft.world.level.block.state.properties.BlockStateProperties.OPEN, true));
                                level.gameEvent(agent, net.minecraft.world.level.gameevent.GameEvent.BLOCK_OPEN, checkPos);
                            }
                            openedDoors.put(checkPos.immutable(), navTick);
                        }
                    }
                } catch (Throwable ignored) {}
            }
        }
    }
}
