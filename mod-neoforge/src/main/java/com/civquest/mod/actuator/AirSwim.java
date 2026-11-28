package com.civquest.mod.actuator;

import com.civquest.mod.AgentEntity;
import net.minecraft.core.BlockPos;
import net.minecraft.world.entity.MoverType;
import net.minecraft.world.phys.Vec3;

/**
 * One swim from under water to the nearest air by {@link AirRoute} (cq-cly). It arrives once the
 * eyes are out of the water, and is stuck where no open way leads there.
 */
final class AirSwim {
    /** Upward, downward and level speed, in blocks per tick. */
    private static final double SPEED = 0.2;
    /** How far off the line between two cells the eyes may be before they are brought onto it. */
    private static final double LINE_TOLERANCE = 0.15;
    /** Ticks without movement after which the swim is stuck. */
    private static final int STUCK_TICKS = 20;

    enum State { SWIMMING, ARRIVED, STUCK }

    private final AgentNavigator navigator;
    private final AgentEntity agent;
    private Vec3 last;
    private int still;

    AirSwim(AgentNavigator navigator, AgentEntity agent) {
        this.navigator = navigator;
        this.agent = agent;
        this.last = agent.position();
    }

    /** The way from the agent's eyes to air, or null when there is none. */
    static AirRoute.Route route(AgentNavigator navigator, AgentEntity agent) {
        net.minecraft.world.level.Level level = agent.level();
        if (level == null) {
            return null;
        }
        BlockPos eyes = BlockPos.containing(agent.getX(), agent.getEyeY(), agent.getZ());
        return AirRoute.find(new AirRoute.World() {
            @Override
            public boolean open(int x, int y, int z) {
                BlockPos p = new BlockPos(x, y, z);
                return level.hasChunkAt(p) && !level.isOutsideBuildHeight(p) && !navigator.isBlockSolid(level, p)
                        && !AgentNavigator.isBlockHazard(level, p);
            }

            @Override
            public boolean water(int x, int y, int z) {
                return AgentNavigator.isBlockWater(level, new BlockPos(x, y, z));
            }

            @Override
            public boolean breakable(int x, int y, int z) {
                return BlockBreaker.isBreakable(level, new BlockPos(x, y, z));
            }
        }, new LocalPathPlanner.Cell(eyes.getX(), eyes.getY(), eyes.getZ()));
    }

    State tick() {
        if (!agent.isEyeInFluid(net.minecraft.tags.FluidTags.WATER)) {
            return State.ARRIVED;
        }
        AirRoute.Route route = route(navigator, agent);
        if (route == null || route.cells().size() < 2 || route.blockedAt() == 1) {
            return State.STUCK;
        }
        // Swimming, the body is under a block high and passes where standing it could not.
        agent.setSprinting(true);
        agent.setSwimming(true);
        LocalPathPlanner.Cell here = route.cells().get(0);
        LocalPathPlanner.Cell next = route.cells().get(1);
        Vec3 eyes = new Vec3(agent.getX(), agent.getEyeY(), agent.getZ());
        // First onto the line to the next cell, so that the body clears its edges, then along it.
        double offX = next.x() != here.x() ? 0.0 : here.x() + 0.5 - eyes.x;
        double offY = next.y() != here.y() ? 0.0 : here.y() + 0.5 - eyes.y;
        double offZ = next.z() != here.z() ? 0.0 : here.z() + 0.5 - eyes.z;
        Vec3 step = new Vec3(offX, offY, offZ);
        if (Math.max(Math.abs(offX), Math.max(Math.abs(offY), Math.abs(offZ))) <= LINE_TOLERANCE) {
            step = new Vec3(next.x() + 0.5, next.y() + 0.5, next.z() + 0.5).subtract(eyes);
        }
        if (step.length() > SPEED) {
            step = step.normalize().scale(SPEED);
        }
        agent.setDeltaMovement(step);
        agent.hasImpulse = true;
        agent.move(MoverType.SELF, step);
        Vec3 now = agent.position();
        still = now.distanceToSqr(last) < 0.0001 ? still + 1 : 0;
        last = now;
        return still >= STUCK_TICKS ? State.STUCK : State.SWIMMING;
    }
}
