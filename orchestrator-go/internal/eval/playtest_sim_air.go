package eval

// The mod's way to air (actuator/AirRoute and the navigator's swim to air, cq-cly), over the
// synthetic world.

import (
	"container/heap"
	"math"
	"strings"

	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

const (
	simAirSearchCells = 4000
	simAirBreakCost   = 20
	simSwimPerTick    = 0.15
)

type simAirNode struct {
	k      BlockPosKey
	cost   int
	parent *simAirNode
}

type simAirQueue []*simAirNode

func (q simAirQueue) Len() int           { return len(q) }
func (q simAirQueue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q simAirQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *simAirQueue) Push(x any)        { *q = append(*q, x.(*simAirNode)) }
func (q *simAirQueue) Pop() any          { old := *q; n := old[len(old)-1]; *q = old[:len(old)-1]; return n }
func (s *PlaytestSim) eyeCell() BlockPosKey {
	return cellOf(s.Pos.X, s.Pos.Y+simEyeHeight, s.Pos.Z)
}

// airRoute is the cheapest way from the eyes to a cell of air: the cells to pass through, the
// first of them the eyes' own. A cell to be broken costs far more than one to swim through.
func (s *PlaytestSim) airRoute() []BlockPosKey {
	start := s.eyeCell()
	q := &simAirQueue{{k: start}}
	done := map[BlockPosKey]bool{}
	for q.Len() > 0 && len(done) < simAirSearchCells {
		n := heap.Pop(q).(*simAirNode)
		if done[n.k] {
			continue
		}
		done[n.k] = true
		if id := s.World.Blocks[n.k]; !isSimSolid(id) && !isSimWater(id) && !strings.Contains(id, "lava") {
			var path []BlockPosKey
			for ; n != nil; n = n.parent {
				path = append([]BlockPosKey{n.k}, path...)
			}
			return path
		}
		for _, d := range [...][3]int32{{0, 1, 0}, {1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, -1, 0}} {
			k := BlockPosKey{X: n.k.X + d[0], Y: n.k.Y + d[1], Z: n.k.Z + d[2]}
			id := s.World.Blocks[k]
			cost := n.cost + 1
			if strings.Contains(id, "lava") {
				continue
			}
			if isSimSolid(id) {
				if s.breakRefusedAt(k) || strings.Contains(id, "bedrock") {
					continue
				}
				cost += simAirBreakCost
			}
			heap.Push(q, &simAirNode{k: k, cost: cost, parent: n})
		}
	}
	return nil
}

// airBlocker is what telemetry reports: the first block in the way of the nearest air.
func (s *PlaytestSim) airBlocker() *civquestv1.BlockPosProto {
	if !s.Submerged() {
		return nil
	}
	for _, k := range s.airRoute() {
		if isSimSolid(s.World.Blocks[k]) {
			return &civquestv1.BlockPosProto{X: k.X, Y: k.Y, Z: k.Z}
		}
	}
	return nil
}

// swimToAir advances a swim to air: it arrives once the eyes are out of the water and stops
// where the way is shut.
func (s *PlaytestSim) swimToAir(dt int64) {
	if !s.Submerged() {
		s.toAir, s.navState = false, civquestv1.NavigationState_NAVIGATION_STATE_ARRIVED
		return
	}
	path := s.airRoute()
	if len(path) < 2 || isSimSolid(s.World.Blocks[path[1]]) {
		s.toAir, s.navState = false, civquestv1.NavigationState_NAVIGATION_STATE_STUCK
		return
	}
	s.navState = civquestv1.NavigationState_NAVIGATION_STATE_PATHING
	eye := SimVec{X: s.Pos.X, Y: s.Pos.Y + simEyeHeight, Z: s.Pos.Z}
	left := simSwimPerTick * float64(dt)
	for _, k := range path[1:] {
		if isSimSolid(s.World.Blocks[k]) {
			break
		}
		dx, dy, dz := float64(k.X)+0.5-eye.X, float64(k.Y)+0.5-eye.Y, float64(k.Z)+0.5-eye.Z
		d := math.Sqrt(dx*dx + dy*dy + dz*dz)
		if d > left {
			eye.X, eye.Y, eye.Z = eye.X+dx/d*left, eye.Y+dy/d*left, eye.Z+dz/d*left
			break
		}
		eye = SimVec{X: eye.X + dx, Y: eye.Y + dy, Z: eye.Z + dz}
		left -= d
	}
	s.Pos = SimVec{X: eye.X, Y: eye.Y - simEyeHeight, Z: eye.Z}
}
