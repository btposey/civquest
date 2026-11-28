package system1

// A level foundation before a cabin's floor (cq-vce). The ground under the footprint and
// before the door is read from the frame's ground survey: a floor height is chosen that needs
// the least work, what stands above it is dug away and every hollow below it is filled from the
// bottom up with dirt or cobblestone, dug close by when none is held. Ground that needs too
// much work, holds something built, or cannot be filled is passed over: nothing is built over
// a hollow. Like the cabin's openings the work is read off the world each step; only the chosen
// height and the bounds on the work are remembered.

import (
	"cmp"
	"math"
	"slices"

	"github.com/btposey/civquest/orchestrator-go/internal/blueprints"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

const (
	// levelMaxDepth is the deepest hollow filled under one column and levelMaxRise the
	// highest ground dug down in one; levelMaxFill and levelMaxDig bound the whole footprint.
	levelMaxDepth = 4
	levelMaxRise  = 3
	levelMaxFill  = 40
	levelMaxDig   = 40
	// levelClear is how many cells from the floor up are emptied over the footprint (the
	// cabin and what overhangs its roof), levelDoorClear before the door.
	levelClear     = int32(7)
	levelDoorClear = int32(3)
	// levelCellTicks is the time one cell is given, levelAsks the intents one site is given
	// and levelPace the ticks between them.
	levelCellTicks = int64(600)
	levelAsks      = 300
	levelPace      = int64(20)
	// levelResumed is a silence long enough that the work was set aside: the cell's time
	// starts over.
	levelResumed = int64(100)
	// cabinHalf is the cabin's reach from its centre; the doorstep is the next row south and
	// the way up to it the one after.
	cabinHalf = int32(2)
	doorstepZ = cabinHalf + 1
	approachZ = cabinHalf + 2
)

// groundJob is the levelling of the site At, whose Y is the floor height chosen.
type groundJob struct {
	At          lightPos3
	Done        bool
	Cell        lightPos3 // the cell being worked, since Since
	Since, Last int64
	Asked       int64 // the tick of the latest ask, which paces the next
	Asks        int
}

func (j groundJob) chosenFor(x, z int32) bool { return j.At.Set && j.At.X == x && j.At.Z == z }

func (j groundJob) doneAt(p *civquestv1.BlockPosProto) bool { return j.Done && j.At == lightSite(p) }

// groundPending reports that no floor or light may be placed yet: materials are held to build
// on a site whose ground has not been made level. A frame without a survey shows no ground to
// judge.
func (l shelterLocal) groundPending(frame *civquestv1.TelemetryFrame, inv bootstrapInventorySummary) bool {
	return frame.GetGroundSurvey() != nil && l.BuildIndex == 0 && l.Pos != nil && !l.Ground.doneAt(l.Pos) &&
		(l.Ground.At.Set || inv.logCount > 0 || inv.planksCount > 0 || inv.buildingBlockCount > 0)
}

// survey reads one GroundSurvey.
type survey struct{ g *civquestv1.GroundSurvey }

func (v survey) column(x, z int32) (int, bool) {
	o := v.g.GetOrigin()
	dx, dz, n := x-o.GetX(), z-o.GetZ(), v.g.GetSize()
	if dx < 0 || dz < 0 || dx >= n || dz >= n {
		return 0, false
	}
	return int(dx + dz*n), true
}

// is reports the cell's bit in one of the survey's lists; outside the box nothing is set.
func (v survey) is(list []uint32, x, y, z int32) bool {
	i, ok := v.column(x, z)
	b := y - v.g.GetOrigin().GetY()
	return ok && i < len(list) && b >= 0 && b < v.g.GetHeight() && list[i]&(1<<uint(b)) != 0
}

// top is the height of the highest terrain cell in a column.
func (v survey) top(x, z int32) (int32, bool) {
	for y := v.g.GetOrigin().GetY() + v.g.GetHeight() - 1; y >= v.g.GetOrigin().GetY(); y-- {
		if v.is(v.g.Terrain, x, y, z) {
			return y, true
		}
	}
	return 0, false
}

// covers reports that the whole site round (x, z) is inside the box.
func (v survey) covers(x, z int32) bool {
	_, a := v.column(x-cabinHalf, z-cabinHalf)
	_, b := v.column(x+cabinHalf, z+approachZ)
	return a && b
}

// groundColumn is one column of a site: the height its ground is to reach (the first empty
// cell) and how many cells from there up must be empty.
type groundColumn struct {
	x, z, level, clear int32
}

// siteColumns are the footprint, the doorstep and the way up to it for a floor at height h. The
// way up may stay a step above or below the floor.
func (v survey) siteColumns(x, z, h int32) ([]groundColumn, bool) {
	var out []groundColumn
	for dz := -cabinHalf; dz <= cabinHalf; dz++ {
		for dx := -cabinHalf; dx <= cabinHalf; dx++ {
			out = append(out, groundColumn{x: x + dx, z: z + dz, level: h, clear: levelClear})
		}
	}
	out = append(out, groundColumn{x: x, z: z + doorstepZ, level: h, clear: levelDoorClear})
	top, ok := v.top(x, z+approachZ)
	if !ok {
		return nil, false
	}
	return append(out, groundColumn{x: x, z: z + approachZ, level: min(max(top+1, h-1), h+1), clear: levelDoorClear}), true
}

type groundCell struct{ x, y, z int32 }

func (c groundCell) pos() *civquestv1.BlockPosProto {
	return &civquestv1.BlockPosProto{X: c.x, Y: c.y, Z: c.z}
}

// groundWork is what is left to do on a site: cells to empty and hollow cells to fill. ok is
// false when the ground cannot be levelled at that height.
type groundWork struct {
	dig, fill []groundCell
}

func (v survey) work(x, z, h int32) (w groundWork, ok bool) {
	cols, ok := v.siteColumns(x, z, h)
	if !ok {
		return w, false
	}
	for _, c := range cols {
		for y := c.level; y < c.level+c.clear; y++ {
			if v.is(v.g.Occupied, c.x, y, c.z) {
				if v.is(v.g.Kept, c.x, y, c.z) {
					return w, false // someone's work, or not to be broken
				}
				w.dig = append(w.dig, groundCell{c.x, y, c.z})
			}
		}
		y := c.level - 1
		for ; y >= v.g.GetOrigin().GetY() && !v.is(v.g.Terrain, c.x, y, c.z); y-- {
			if v.is(v.g.Occupied, c.x, y, c.z) {
				if v.is(v.g.Kept, c.x, y, c.z) {
					return w, false
				}
				w.dig = append(w.dig, groundCell{c.x, y, c.z})
			}
			w.fill = append(w.fill, groundCell{c.x, y, c.z})
		}
		if y < v.g.GetOrigin().GetY() {
			return w, false // no bottom in sight
		}
	}
	return w, true
}

// chooseFloor is the floor height needing the least digging and filling within the limits, the
// lower of two that need the same. A floor is never set in water or beside lava.
func (v survey) chooseFloor(x, z int32) (int32, bool) {
	lo, hi := int32(math.MaxInt32), int32(math.MinInt32)
	var tops [(2*cabinHalf + 1) * (2*cabinHalf + 1)]int32
	n := 0
	for dz := -cabinHalf; dz <= cabinHalf; dz++ {
		for dx := -cabinHalf; dx <= cabinHalf; dx++ {
			top, ok := v.top(x+dx, z+dz)
			if !ok {
				return 0, false
			}
			tops[n], n = top+1, n+1
			lo, hi = min(lo, top+1), max(hi, top+1)
		}
	}
	for dz := -cabinHalf - 1; dz <= approachZ+1; dz++ {
		for dx := -cabinHalf - 1; dx <= cabinHalf+1; dx++ {
			for y := lo - levelMaxDepth - 1; y <= hi+levelClear; y++ {
				if v.is(v.g.Lava, x+dx, y, z+dz) {
					return 0, false
				}
			}
		}
	}
	best, bestCost := int32(0), math.MaxInt
	for h := lo; h <= hi; h++ {
		w, ok := v.work(x, z, h)
		if !ok || len(w.fill) > levelMaxFill || len(w.dig) > levelMaxDig || v.wet(x, z, h) ||
			slices.ContainsFunc(tops[:], func(t int32) bool { return t-h > levelMaxRise }) ||
			slices.ContainsFunc(w.fill, func(c groundCell) bool { return h-c.y > levelMaxDepth }) {
			continue
		}
		if cost := len(w.fill) + len(w.dig); cost < bestCost {
			best, bestCost = h, cost
		}
	}
	return best, bestCost != math.MaxInt
}

// wet reports water standing at or just above a floor at height h.
func (v survey) wet(x, z, h int32) bool {
	for dz := -cabinHalf; dz <= doorstepZ; dz++ {
		for dx := -cabinHalf; dx <= cabinHalf; dx++ {
			for y := h; y < h+3; y++ {
				if v.is(v.g.Water, x+dx, y, z+dz) {
					return true
				}
			}
		}
	}
	return false
}

// isFillItem reports what a hollow is filled with.
func isFillItem(id string) bool {
	switch bareID(id) {
	case "dirt", "cobblestone":
		return true
	}
	return false
}

// heldFill counts the fill held, and names the one to place: dirt before cobblestone.
func heldFill(inventory []*civquestv1.ItemStackProto) (item string, count int) {
	for _, it := range inventory {
		if it == nil || it.Count <= 0 || !isFillItem(it.ItemId) {
			continue
		}
		count += int(it.Count)
		if item == "" || bareID(it.ItemId) == "dirt" {
			item = it.ItemId
		}
	}
	return item, count
}

type groundVerdict uint8

const (
	groundReady   groundVerdict = iota // nothing to wait for: the shelter work goes on
	groundBusy                         // levelling
	groundRefused                      // this site is passed over
)

// levelGround is one step of making the cabin's site level. needFill is the number of fill
// blocks lacked when the site is passed over for want of them.
func (lw *fsmWorld) levelGround(l *shelterLocal) (intents []*civquestv1.AgentIntent, verdict groundVerdict, needFill int) {
	frame, pos := lw.Frame(), lw.pos()
	if frame.GetStatus() == nil || pos == nil {
		return nil, groundReady, 0
	}
	inv := inspectBootstrapInventory(frame.Status.Inventory)
	if l.Pos == nil && l.BuildIndex == 0 && frame.GroundSurvey != nil &&
		(inv.logCount > 0 || inv.planksCount > 0 || inv.buildingBlockCount > 0) {
		c := ladderCell(pos)
		l.Pos = &civquestv1.BlockPosProto{X: int32(c.X), Y: int32(c.Y), Z: int32(c.Z)}
	}
	if !l.groundPending(frame, inv) {
		return nil, groundReady, 0
	}
	v := survey{frame.GroundSurvey}
	x, z := l.Pos.X, l.Pos.Z
	if !l.Ground.chosenFor(x, z) {
		if !v.covers(x, z) {
			l.Ground = groundJob{}
			return nil, groundReady, 0 // too far to judge: the walk to the site comes first
		}
		h, ok := v.chooseFloor(x, z)
		if !ok {
			return nil, groundRefused, 0
		}
		l.Ground = groundJob{At: lightPos3{X: x, Y: h, Z: z, Set: true}}
	}
	l.Pos = &civquestv1.BlockPosProto{X: x, Y: l.Ground.At.Y, Z: z}
	tick := lw.Tick()
	if tick-l.Ground.Last > levelResumed || tick < l.Ground.Last {
		l.Ground.Since = tick
	}
	l.Ground.Last = tick
	pathing := frame.Status.NavigationState == civquestv1.NavigationState_NAVIGATION_STATE_PATHING
	if !v.covers(x, z) {
		// Away for fill: walk back.
		site := &civquestv1.Vec3{X: float64(x) + 0.5, Y: float64(l.Pos.Y), Z: float64(z) + 0.5}
		if !lw.openTo(site) {
			return nil, groundRefused, 0 // no way back to it
		}
		return lw.levelAsk(l, groundCell{x, l.Pos.Y, z}, 0, pathing, walkIntent(lw.agentID(), site))
	}
	w, ok := v.work(x, z, l.Pos.Y)
	if !ok {
		return nil, groundRefused, 0
	}
	from := func(c groundCell) float64 {
		return math.Hypot(float64(c.x)+0.5-pos.X, float64(c.z)+0.5-pos.Z)
	}
	switch {
	case len(w.dig) > 0:
		// From the top down, so nothing is dug from under what is still to go.
		c := slices.MinFunc(w.dig, func(a, b groundCell) int { return cmp.Or(cmp.Compare(b.y, a.y), cmp.Compare(from(a), from(b))) })
		return lw.levelAsk(l, c, len(w.fill), pathing, lw.digGround(v, l, c))
	case len(w.fill) == 0:
		l.Ground.Done = true
		return nil, groundReady, 0
	}
	// From the bottom up.
	c := slices.MinFunc(w.fill, func(a, b groundCell) int { return cmp.Or(cmp.Compare(a.y, b.y), cmp.Compare(from(a), from(b))) })
	item, held := heldFill(frame.Status.Inventory)
	if held == 0 {
		if drop := lw.fillDrop(); drop != nil && lw.openTo(drop.Position) {
			return lw.levelAsk(l, c, len(w.fill), pathing, walkToDrop(lw.agentID(), drop))
		}
		source, ok := v.fillSource(x, z, l.Pos.Y, pos)
		if !ok {
			return nil, groundRefused, len(w.fill)
		}
		intents, verdict, needFill = lw.levelAsk(l, source, len(w.fill), pathing, lw.digGround(v, l, source))
		if verdict == groundRefused {
			needFill = len(w.fill)
		}
		return intents, verdict, needFill
	}
	// A builder standing in the hollow or in the cell steps out first (cq-886).
	feet := ladderCell(pos)
	inHollow := slices.ContainsFunc(w.fill, func(f groundCell) bool {
		return int(f.x) == feet.X && int(f.z) == feet.Z && int(f.y) >= feet.Y
	})
	if inHollow || blueprints.BodyOverlaps(pos, c.pos()) || !withinPlacingReach(pos, c.pos()) {
		stand, ok := v.stand(x, z, l.Pos.Y, c, pos, lw.openTo)
		if !ok {
			return nil, groundRefused, 0
		}
		return lw.levelAsk(l, c, len(w.fill), pathing, walkIntent(lw.agentID(), stand))
	}
	return lw.levelAsk(l, c, len(w.fill), pathing, &civquestv1.AgentIntent{AgentId: lw.agentID(),
		Action: &civquestv1.AgentIntent_InteractBlock{InteractBlock: &civquestv1.InteractBlockIntent{
			Pos: c.pos(), InteractionType: civquestv1.InteractBlockIntent_PLACE_BLOCK, BlockOrItemId: item,
		}}})
}

// fillDrop is dirt or cobblestone lying close by.
func (lw *fsmWorld) fillDrop() *civquestv1.VisibleEntity {
	s := lw.ctx.State
	s.mu.Lock()
	defer s.mu.Unlock()
	return nearbyDrop(s, lw.Frame(), isFillItem)
}

// openTo reports that a walk to at has not been given up. Levelling chooses only such walks,
// and leaves the site when none is left.
func (lw *fsmWorld) openTo(at *civquestv1.Vec3) bool {
	return !lw.ctx.State.givenUp(at.GetX(), at.GetY(), at.GetZ(), lw.Tick())
}

// levelAsk paces and bounds the asks about cell c: a cell that takes too long, or a site that
// takes too many asks, passes the site over.
func (lw *fsmWorld) levelAsk(l *shelterLocal, c groundCell, toFill int, pathing bool, intent *civquestv1.AgentIntent) ([]*civquestv1.AgentIntent, groundVerdict, int) {
	tick := lw.Tick()
	if at := (lightPos3{X: c.x, Y: c.y, Z: c.z, Set: true}); l.Ground.Cell != at {
		l.Ground.Cell, l.Ground.Since = at, tick
	}
	if tick-l.Ground.Since > levelCellTicks || l.Ground.Asks >= levelAsks {
		return nil, groundRefused, 0
	}
	if asked := l.Ground.Asked; pathing || intent == nil || asked != 0 && tick >= asked && tick-asked < levelPace {
		return nil, groundBusy, 0
	}
	l.Ground.Asked = tick
	l.Ground.Asks++
	return []*civquestv1.AgentIntent{intent}, groundBusy, 0
}

// digGround breaks the cell c when it is within reach, else walks to it; nil when the walk
// brought the body over it and it still cannot be reached.
func (lw *fsmWorld) digGround(v survey, l *shelterLocal, c groundCell) *civquestv1.AgentIntent {
	pos := lw.pos()
	now, spent := breakOrWalk(pos, c.pos(), withinPlacingReach(pos, c.pos()))
	if now {
		id := ""
		if b := FindVisibleBlockAt(lw.Frame(), c.x, c.y, c.z); b != nil {
			id = b.BlockId
		}
		return &civquestv1.AgentIntent{AgentId: lw.agentID(), Action: &civquestv1.AgentIntent_InteractBlock{
			InteractBlock: &civquestv1.InteractBlockIntent{Pos: c.pos(), InteractionType: civquestv1.InteractBlockIntent_HARVEST_BREAK, BlockOrItemId: id}}}
	}
	if spent {
		return nil
	}
	if stand, ok := v.stand(l.Pos.X, l.Pos.Z, l.Pos.Y, c, pos, lw.openTo); ok {
		return walkIntent(lw.agentID(), stand)
	}
	if at := (&civquestv1.Vec3{X: float64(c.x) + 0.5, Y: float64(c.y), Z: float64(c.z) + 0.5}); lw.openTo(at) {
		return walkIntent(lw.agentID(), at)
	}
	return nil
}

// fillSource is soil to dig for fill: open to the sky of the box, clear of the site, no deeper
// than a step below the floor, the highest and then the nearest.
func (v survey) fillSource(x, z, h int32, pos *civquestv1.Vec3) (best groundCell, ok bool) {
	o, n := v.g.GetOrigin(), v.g.GetSize()
	bestDist := math.MaxFloat64
	for cz := o.GetZ(); cz < o.GetZ()+n; cz++ {
		for cx := o.GetX(); cx < o.GetX()+n; cx++ {
			if intAbs(int(cx-x)) <= int(cabinHalf)+1 && cz >= z-cabinHalf-1 && cz <= z+approachZ+1 {
				continue
			}
			y, found := v.top(cx, cz)
			if !found || y < h-1 || !v.is(v.g.Soil, cx, y, cz) || v.is(v.g.Kept, cx, y, cz) || v.is(v.g.Occupied, cx, y+1, cz) {
				continue
			}
			d := math.Hypot(float64(cx)+0.5-pos.X, float64(cz)+0.5-pos.Z)
			if !ok || y > best.y || y == best.y && d < bestDist {
				best, bestDist, ok = groundCell{cx, y, cz}, d, true
			}
		}
	}
	return best, ok
}

// stand is where to walk to work on the cell c: the nearest spot round the site, other than the
// one the body is at, that stands near floor height, within reach of the cell, clear of it and
// open to walk to.
func (v survey) stand(x, z, h int32, c groundCell, pos *civquestv1.Vec3, open func(*civquestv1.Vec3) bool) (best *civquestv1.Vec3, ok bool) {
	bestDist := math.MaxFloat64
	for _, dx := range []float64{-cabinStand, 0, cabinStand} {
		for _, dz := range []float64{-cabinStand, 0, cabinStand + 2} {
			at := &civquestv1.Vec3{X: float64(x) + 0.5 + dx, Z: float64(z) + 0.5 + dz}
			top, found := v.top(int32(math.Floor(at.X)), int32(math.Floor(at.Z)))
			if !found || intAbs(int(top+1-h)) > 2 {
				continue
			}
			at.Y = float64(top + 1)
			d := math.Hypot(at.X-pos.X, at.Z-pos.Z)
			if d > 1.2 && d < bestDist && withinPlacingReach(at, c.pos()) && !blueprints.BodyOverlaps(at, c.pos()) && open(at) {
				best, bestDist = at, d
			}
		}
	}
	return best, best != nil
}

func walkIntent(agentID string, at *civquestv1.Vec3) *civquestv1.AgentIntent {
	return &civquestv1.AgentIntent{AgentId: agentID, Action: &civquestv1.AgentIntent_Navigate{Navigate: &civquestv1.NavigateIntent{
		Target: at, SpeedMultiplier: 1.0, ArrivalTolerance: 1,
	}}}
}
