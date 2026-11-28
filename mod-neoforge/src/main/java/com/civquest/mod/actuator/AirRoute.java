package com.civquest.mod.actuator;

import java.util.ArrayList;
import java.util.Collections;
import java.util.HashSet;
import java.util.List;
import java.util.PriorityQueue;
import java.util.Set;

/**
 * The way from an agent's eyes under water to the nearest air (cq-cly): through water and open
 * cells where it can, through blocks that may be broken where it must. The cheapest route is the
 * one with the least breaking, then the shortest. Go's simulator mirrors it.
 */
public final class AirRoute {
    private static final int MAX_CELLS = 4000;
    /** A cell that has to be broken costs as much as this many swum through. */
    private static final int BREAK_COST = 20;
    private static final int[][] STEPS = {{0, 1, 0}, {1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, -1, 0}};

    /** World access abstraction so the search can be unit tested without a Level. */
    public interface World {
        /** Whether a body can be in the cell: nothing to collide with and nothing that burns. */
        boolean open(int x, int y, int z);

        boolean water(int x, int y, int z);

        boolean breakable(int x, int y, int z);
    }

    /**
     * @param cells     the cells to pass through, from the eyes' own to the one of air
     * @param blockedAt the index of the first cell that has to be broken, or -1 when none has
     */
    public record Route(List<LocalPathPlanner.Cell> cells, int blockedAt) {
        /** The first block in the way, or null. */
        public LocalPathPlanner.Cell blocker() {
            return blockedAt < 0 ? null : cells.get(blockedAt);
        }
    }

    private record Node(LocalPathPlanner.Cell cell, Node parent, int cost, int order) { }

    private AirRoute() { }

    /** The route from {@code eyes} to air, or null when there is none within the search. */
    public static Route find(World w, LocalPathPlanner.Cell eyes) {
        PriorityQueue<Node> queue = new PriorityQueue<>(
                (a, b) -> a.cost != b.cost ? Integer.compare(a.cost, b.cost) : Integer.compare(a.order, b.order));
        Set<Long> done = new HashSet<>();
        int order = 0;
        queue.add(new Node(eyes, null, 0, order));
        while (!queue.isEmpty() && done.size() < MAX_CELLS) {
            Node n = queue.poll();
            LocalPathPlanner.Cell c = n.cell;
            if (!done.add(LocalPathPlanner.cellKey(c.x(), c.y(), c.z()))) {
                continue;
            }
            if (w.open(c.x(), c.y(), c.z()) && !w.water(c.x(), c.y(), c.z())) {
                return route(w, n);
            }
            for (int[] s : STEPS) {
                int x = c.x() + s[0];
                int y = c.y() + s[1];
                int z = c.z() + s[2];
                int cost = n.cost + 1;
                if (!w.open(x, y, z)) {
                    if (!w.breakable(x, y, z)) {
                        continue;
                    }
                    cost += BREAK_COST;
                }
                queue.add(new Node(new LocalPathPlanner.Cell(x, y, z), n, cost, ++order));
            }
        }
        return null;
    }

    private static Route route(World w, Node end) {
        List<LocalPathPlanner.Cell> cells = new ArrayList<>();
        for (Node n = end; n != null; n = n.parent) {
            cells.add(n.cell);
        }
        Collections.reverse(cells);
        int blockedAt = -1;
        // The eyes' own cell is where the agent is, whatever the block there.
        for (int i = 1; i < cells.size(); i++) {
            LocalPathPlanner.Cell c = cells.get(i);
            if (!w.open(c.x(), c.y(), c.z())) {
                blockedAt = i;
                break;
            }
        }
        return new Route(cells, blockedAt);
    }
}
