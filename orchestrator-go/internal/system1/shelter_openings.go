package system1

// The finished cabin's doorway and windows (cq-8jf; user: favour protection). The night is spent
// inside (cq-zjv): the agent walks into a cell clear of the doorway, the door is shut (the mod
// shuts what a walk opened once the body is out of it) or blocked, and a rest is declared. An opening that
// cannot be fitted is blocked with a temporary block. What is temporary is read off the world
// against the cabin template, the only record of it: a solid block standing where the template
// draws a fitting. It is replaced when the fitting is held or can be made; the doorway is
// sealed from inside for the night and opened when the night is over. A shelter sealed this way
// is no trap: recovery leaves by the doorway and never through the walls.

import (
	"log"
	"math"
	"strings"

	"github.com/btposey/civquest/orchestrator-go/internal/blueprints"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

type openingStands uint8

const (
	standsUnseen openingStands = iota
	standsOpen
	standsTemporary
	standsFitting
)

const (
	// tendRange is how near the cabin its openings are looked after.
	tendRange = 8.0
	// tendReach is the distance within which a cell of an opening is broken or filled.
	tendReach = 4.5
	// tendPace separates two asks about the openings.
	tendPace = int64(20)
	// tendAsks bounds the asks about one cell before the owner does otherwise.
	tendAsks = 6
	// doorstepOut is how far south of the centre one stands outside the doorway.
	doorstepOut = int32(3)
	// doorwayWalks is how often recovery walks out through an unblocked doorway before it
	// breaks a door that will not let it through.
	doorwayWalks = 3
)

// openingCell is one cell of an opening as one frame shows it.
type openingCell struct {
	At    *civquestv1.BlockPosProto
	Stand openingStands
	Block string
	Ajar  bool // a fitting standing open
}

type openingView struct {
	State string // as the template draws it
	Cells []openingCell
}

func (o openingView) any(s openingStands) bool {
	for _, c := range o.Cells {
		if c.Stand == s {
			return true
		}
	}
	return false
}

// closed reports that nothing gets through the opening: every cell blocked or fitted and shut.
func (o openingView) closed() bool {
	for _, c := range o.Cells {
		if c.Stand != standsTemporary && (c.Stand != standsFitting || c.Ajar) {
			return false
		}
	}
	return len(o.Cells) > 0
}

// collides reports that the body is too near a cell of the opening to hang its fitting.
func (o openingView) collides(pos *civquestv1.Vec3) bool {
	for _, c := range o.Cells {
		if blueprints.IsCollidingWithVoxel(pos, c.At) {
			return true
		}
	}
	return false
}

// lookAtOpenings diffs the frame against the template at site, the doorway first.
func lookAtOpenings(frame *civquestv1.TelemetryFrame, pos *civquestv1.Vec3, site *civquestv1.BlockPosProto) []openingView {
	var out []openingView
	for _, o := range blueprints.CabinOpenings() {
		v := openingView{State: o.State}
		for _, d := range o.Cells {
			c := openingCell{At: &civquestv1.BlockPosProto{X: site.X + d[0], Y: site.Y + d[1], Z: site.Z + d[2]}}
			b := FindVisibleBlockAt(frame, c.At.X, c.At.Y, c.At.Z)
			switch {
			case b != nil && blueprints.FillsOpening(o.State, b.BlockId):
				c.Stand, c.Block = standsFitting, b.BlockId
				c.Ajar = strings.Contains(b.BlockStateString, "open=true")
			case b != nil && isSuffocatingBlock(b.BlockId):
				c.Stand, c.Block = standsTemporary, b.BlockId
			case b != nil || sampledAround(pos, c.At):
				c.Stand = standsOpen
			}
			v.Cells = append(v.Cells, c)
		}
		out = append(out, v)
	}
	return out
}

// sampledAround reports that the mod lists whatever stands at c for an agent at pos, so a cell
// there with nothing listed is empty: one or two cells off along an axis, feet to two up.
func sampledAround(pos *civquestv1.Vec3, c *civquestv1.BlockPosProto) bool {
	f := ladderCell(pos)
	dx, dy, dz := int(c.X)-f.X, int(c.Y)-f.Y, int(c.Z)-f.Z
	return dy >= 0 && dy <= 2 && (dx == 0) != (dz == 0) && intAbs(dx)+intAbs(dz) <= 2
}

// insideCabin reports that pos is in the room of the cabin centred at site.
func insideCabin(pos *civquestv1.Vec3, site *civquestv1.BlockPosProto) bool {
	if pos == nil || site == nil {
		return false
	}
	c := ladderCell(pos)
	return intAbs(c.X-int(site.X)) <= 1 && intAbs(c.Z-int(site.Z)) <= 1 && c.Y >= int(site.Y) && c.Y <= int(site.Y)+2
}

// byCabin reports that pos is near enough the cabin at site for its doorway to be worked on.
func byCabin(pos *civquestv1.Vec3, site *civquestv1.BlockPosProto) bool {
	return math.Hypot(pos.X-float64(site.X)-0.5, pos.Z-float64(site.Z)-0.5) <= tendRange &&
		math.Abs(pos.Y-float64(site.Y)) <= 4
}

// cabinRoom is where to stand for the night, as offsets from the centre in the order sought:
// the middle, then away from the doorway. The cell just inside it is not one of them.
var cabinRoom = [...][2]int32{{0, 0}, {0, -1}, {-1, 0}, {1, 0}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}}

// roomCell is the first cell of cabinRoom that nobody else stands in and nothing fills.
func roomCell(frame *civquestv1.TelemetryFrame, site *civquestv1.BlockPosProto) *civquestv1.Vec3 {
	for _, d := range cabinRoom {
		x, y, z := site.X+d[0], site.Y+1, site.Z+d[1]
		if b := FindVisibleBlockAt(frame, x, y, z); b != nil && isSuffocatingBlock(b.BlockId) {
			continue
		}
		if !playerIn(frame, func(p *civquestv1.Vec3) bool {
			c := ladderCell(p)
			return c.X == int(x) && c.Z == int(z)
		}) {
			return &civquestv1.Vec3{X: float64(x) + 0.5, Y: float64(y), Z: float64(z) + 0.5}
		}
	}
	return cabinCentre(site)
}

// playerIn reports another settler or player in view whose position satisfies at.
func playerIn(frame *civquestv1.TelemetryFrame, at func(*civquestv1.Vec3) bool) bool {
	for _, e := range frame.GetVisibleEntities() {
		if e.GetEntityType() == "minecraft:player" && e.GetPosition() != nil && at(e.GetPosition()) {
			return true
		}
	}
	return false
}

// atDoorway reports someone in the doorway or just outside it, who is not to be walled out.
func atDoorway(frame *civquestv1.TelemetryFrame, site *civquestv1.BlockPosProto) bool {
	return playerIn(frame, func(p *civquestv1.Vec3) bool {
		south := p.Z - float64(site.Z)
		return south > 1.7 && south < 5 && math.Abs(p.X-float64(site.X)-0.5) < 2 && math.Abs(p.Y-float64(site.Y+1)) < 2
	})
}

func cabinCentre(site *civquestv1.BlockPosProto) *civquestv1.Vec3 {
	return &civquestv1.Vec3{X: float64(site.X) + 0.5, Y: float64(site.Y + 1), Z: float64(site.Z) + 0.5}
}

func cabinDoorstep(site *civquestv1.BlockPosProto) *civquestv1.Vec3 {
	return &civquestv1.Vec3{X: float64(site.X) + 0.5, Y: float64(site.Y), Z: float64(site.Z+doorstepOut) + 0.5}
}

// tendMarkTicks is how long a failed cell is remembered: the night, or the day, it failed in.
const tendMarkTicks = int64(12000)

// tendMark is the asks that failed: none is made again until what it depends on has changed,
// the time of day for a block and the timber held for a craft.
type tendMark struct {
	// Cells holds every cell that failed (the doorway's two, the windows and the way in), not
	// just the last, or two refused cells are asked about in turn for ever.
	Cells      [6]lightPos3
	Sheltering bool
	Since      int64 // tick of the first of them
	Timber     int32 // one more than the timber held when a craft failed, 0 none
}

func (m tendMark) has(at *civquestv1.BlockPosProto, sheltering bool, tick int64) bool {
	cell := lightSite(at)
	for _, c := range m.Cells {
		if c == cell && c.Set && m.Sheltering == sheltering && tick-m.Since < tendMarkTicks {
			return true
		}
	}
	return false
}

// add marks a cell, dropping the oldest when full and all of them once they are out of date.
func (m *tendMark) add(at *civquestv1.BlockPosProto, sheltering bool, tick int64) {
	if m.Sheltering != sheltering || m.Cells[0] == (lightPos3{}) || tick-m.Since >= tendMarkTicks {
		m.Cells, m.Sheltering, m.Since = [6]lightPos3{}, sheltering, tick
	}
	if m.has(at, sheltering, tick) {
		return
	}
	copy(m.Cells[1:], m.Cells[:])
	m.Cells[0] = lightSite(at)
}

// cabinTend is the Shelter frame's work on the openings.
type cabinTend struct {
	Cell   lightPos3 // the cell last asked about
	Asks   int
	Walks  int
	Sent   int64
	Walked int64
	Failed tendMark
}

// tendMove is the next thing to do about the openings. At most one of Break, Place, Craft and
// Walk is set; hold keeps the frame with nothing to ask for.
type tendMove struct {
	Break, Place *civquestv1.BlockPosProto
	Block        string
	Craft        string
	Walk         *civquestv1.Vec3
	Door         bool // the cell is the doorway's: leaving depends on it
	Hold         bool
	// Centre is where to stand in the shelter, Mark the cell a failed walk is held against and
	// Rest what a hold declares.
	Centre *civquestv1.Vec3
	Mark   *civquestv1.BlockPosProto
	Rest   string
	// Pitch starts a temporary shelter there and Forget ends one (shelter_bivouac.go).
	// Abandoned goes with Forget: the shelter could not be built.
	Pitch             lightPos3
	Forget, Abandoned bool
}

func (m tendMove) none() bool {
	return m.Break == nil && m.Place == nil && m.Craft == "" && m.Walk == nil && !m.Hold && !m.Pitch.Set && !m.Forget
}

func (lw *fsmWorld) sheltering() bool {
	return skillIsDuskOrNight(lw.skillCtx, lw.ctx.Facts) || lw.fsm.currentRoutine == RoutineSleep
}

// shelterMoveLocked chooses what to do about a temporary shelter, or else about the openings of
// the finished cabin. state.mu held.
func (lw *fsmWorld) shelterMoveLocked(t cabinTend) tendMove {
	s, frame, pos := lw.ctx.State, lw.Frame(), lw.pos()
	if frame == nil || frame.Status == nil || pos == nil {
		return tendMove{}
	}
	sheltering := lw.sheltering()
	if m, ok := lw.bivouacMoveLocked(t, sheltering); ok {
		return m
	}
	site := s.ShelterPos
	if !s.cabinCompleteLocked() || site == nil ||
		!byCabin(pos, site) {
		return tendMove{}
	}
	// With a bed elsewhere the night is not spent here, so the way is not shut.
	keepIn := sheltering && (s.AssignedBed == nil || insideCabin(&civquestv1.Vec3{X: float64(s.AssignedBed.X), Y: float64(s.AssignedBed.Y), Z: float64(s.AssignedBed.Z)}, site))
	inside := insideCabin(pos, site)
	openings := lookAtOpenings(frame, pos, site)
	held := heldItemIDs(frame.Status.Inventory)
	inv := inspectBootstrapInventory(frame.Status.Inventory)
	centre := cabinCentre(site)
	block := ""
	if inv.buildingBlockCount > 0 {
		block = cabinBlock(blueprints.BlockOakPlanks, frame.Status.Inventory, inv.placeableBlockID)
	}
	failed := func(at *civquestv1.BlockPosProto) bool {
		return t.Failed.has(at, sheltering, frame.WorldTick)
	}
	reach := func(at *civquestv1.BlockPosProto) bool { return withinReachOf(pos, at, tendReach) }

	door := openings[0] // the template lists the doorway first
	// settled is inside and clear of the doorway, where the door can shut or be blocked.
	settled := inside && !door.collides(pos)
	for _, o := range openings {
		isDoor := !blueprints.IsWindow(o.State)
		if o.any(standsFitting) {
			continue
		}
		fill, have := blueprints.FittingFill(o.State, held)
		// A temporary block comes out for the fitting; the doorway's also to leave, to let others
		// in, and to get in for the night.
		if have || isDoor && (!keepIn || !inside) {
			for i := len(o.Cells) - 1; i >= 0; i-- {
				if c := o.Cells[i]; c.Stand == standsTemporary && reach(c.At) && (isDoor || !failed(c.At)) {
					return tendMove{Break: c.At, Block: c.Block, Door: isDoor, Centre: centre}
				}
			}
		}
		for _, c := range o.Cells {
			if c.Stand != standsOpen || !reach(c.At) || failed(c.At) || blueprints.IsCollidingWithVoxel(pos, c.At) {
				continue
			}
			switch {
			case have && !o.any(standsTemporary) && !o.any(standsUnseen) && !failed(o.Cells[0].At) && !o.collides(pos):
				return tendMove{Place: o.Cells[0].At, Block: fill, Door: isDoor}
			case !have && block != "" && (!isDoor || keepIn && settled && !atDoorway(frame, site)):
				return tendMove{Place: c.At, Block: block, Door: isDoor}
			}
		}
	}
	hung := door.any(standsFitting)
	switch wayIn := lightCell(centre); {
	case keepIn && !settled && !failed(wayIn):
		// Get in for the night, by way of the doorstep when not in line with the doorway or not
		// seeing it. A doorstep that is not reached is not insisted on.
		to := roomCell(frame, site)
		c := ladderCell(pos)
		aligned := c.X == int(site.X) && c.Z >= int(site.Z)+2
		if !inside && t.Walks < tendAsks/2 && (!aligned || door.any(standsUnseen)) {
			to = cabinDoorstep(site)
		}
		return tendMove{Walk: to, Mark: wayIn}
	case !hung && inside && door.any(standsUnseen) && !failed(wayIn) &&
		(!keepIn || ladderCell(roomCell(frame, site)) == ladderCell(centre)):
		return tendMove{Walk: centre, Mark: wayIn} // look from where the whole doorway shows
	}
	if craft := lw.cabinCraftLocked(openings, held, inv, t, keepIn); craft != "" {
		return tendMove{Craft: craft}
	}
	if !keepIn || !settled {
		return tendMove{}
	}
	// Inside for the night. Only a shut or blocked doorway makes it a rest.
	switch {
	case !door.closed():
		return tendMove{Hold: true}
	case hung:
		return tendMove{Hold: true, Rest: "inside the cabin behind a shut door until morning"}
	}
	return tendMove{Hold: true, Rest: "sheltering in the cabin behind a blocked doorway until morning"}
}

// lightCell is the cell at the point p.
func lightCell(p *civquestv1.Vec3) *civquestv1.BlockPosProto {
	c := ladderCell(p)
	return &civquestv1.BlockPosProto{X: int32(c.X), Y: int32(c.Y), Z: int32(c.Z)}
}

// cabinCraftLocked is the first unfitted opening whose fitting can be made without walking off.
func (lw *fsmWorld) cabinCraftLocked(openings []openingView, held []string, inv bootstrapInventorySummary,
	t cabinTend, keepIn bool) string {
	s, frame, pos := lw.ctx.State, lw.Frame(), lw.pos()
	if t.Failed.Timber != 0 && inv.logCount*4+inv.planksCount < t.Failed.Timber {
		return ""
	}
	for _, o := range openings {
		if o.any(standsFitting) || !o.any(standsOpen) && !o.any(standsTemporary) || keepIn && !insideCabin(pos, s.ShelterPos) {
			continue
		}
		if _, have := blueprints.FittingFill(o.State, held); have {
			continue
		}
		table, distSq := s.fittingTableLocked(frame, pos, s.ShelterPos)
		if table != nil && !isCraftingTableWithinReach(table, distSq, pos) && !hasItemID(held, craftingTableItem) {
			continue
		}
		if !(fittingView{state: o.State}).timberShort(s, frame, pos, s.ShelterPos, inv) && !s.RecipeGraphLocked().IsEmpty() {
			return o.State
		}
	}
	return ""
}

func hasItemID(held []string, id string) bool {
	for _, h := range held {
		if h == id {
			return true
		}
	}
	return false
}

func withinReachOf(pos *civquestv1.Vec3, b *civquestv1.BlockPosProto, reach float64) bool {
	dx, dy, dz := float64(b.X)+0.5-pos.X, float64(b.Y)+0.5-pos.Y, float64(b.Z)+0.5-pos.Z
	return dx*dx+dy*dy+dz*dz <= reach*reach
}

// tendsShelter reports that a temporary shelter or the finished cabin's openings want
// something done now.
func (lw *fsmWorld) tendsShelter() bool {
	if lw.ctx == nil || lw.ctx.State == nil || lw.fsm == nil {
		return false
	}
	s := lw.ctx.State
	s.mu.Lock()
	defer s.mu.Unlock()
	return !lw.shelterMoveLocked(cabinTend{Failed: s.construction.site.Tend}).none()
}

// tendShelter is one step of the Shelter frame on a temporary shelter or a finished cabin; ok
// is false when neither wants anything, and done asks the frame to end so the site is banked.
func (lw *fsmWorld) tendShelter(l *shelterLocal) (intents []*civquestv1.AgentIntent, done, ok bool) {
	s := lw.ctx.State
	s.mu.Lock()
	defer s.mu.Unlock()
	m := lw.shelterMoveLocked(l.Tend)
	switch {
	case m.none():
		return nil, false, false
	case m.Pitch.Set:
		l.Bivouac, l.Tend = m.Pitch, cabinTend{Failed: l.Tend.Failed}
		return nil, true, true
	case m.Forget:
		if m.Abandoned {
			l.Unpitched = l.Bivouac
		}
		l.Bivouac, l.Tend = lightPos3{}, cabinTend{}
		return nil, true, true
	}
	frame, tick, t := lw.Frame(), lw.Tick(), &l.Tend
	navState := frame.Status.GetNavigationState()
	pathing := navState == civquestv1.NavigationState_NAVIGATION_STATE_PATHING
	send := func(in *civquestv1.AgentIntent) []*civquestv1.AgentIntent {
		if in == nil {
			return nil
		}
		return []*civquestv1.AgentIntent{in}
	}
	if m.Walk == nil {
		t.Walks = 0 // only walks that lead nowhere are counted against the bound
	}
	switch {
	case m.Hold:
		if !pathing && !frame.Status.GetIsInWater() {
			l.Rest = m.Rest
		}
	case m.Craft != "":
		if t.Cell != (lightPos3{}) || l.Fit.Index != -1 {
			t.Cell, l.Fit = lightPos3{}, fittingJob{Index: -1, Since: tick}
		}
		in, spent := l.workFitting(s, lw.agentID(), m.Craft, frame, lw.pos(), navState)
		if spent || tick-l.Fit.Since >= fittingWait {
			inv := inspectBootstrapInventory(frame.Status.Inventory)
			t.Failed.Timber = inv.logCount*4 + inv.planksCount + 1
			l.Fit = fittingJob{}
		}
		return send(in), false, true
	case m.Walk != nil:
		if pathing || t.Walked != 0 && tick >= t.Walked && tick-t.Walked < fittingWalk {
			break
		}
		t.Walked = tick
		t.Walks++
		if t.Walks >= tendAsks {
			// No way in or to a view of the doorway was found: leave it until the day turns.
			t.Failed.add(m.Mark, lw.sheltering(), tick)
			lw.noteGivenUp("no way into the shelter", m.Mark)
		}
		return send(stepInto(lw.agentID(), m.Walk)), false, true
	default:
		if t.Sent != 0 && tick >= t.Sent && tick-t.Sent < tendPace {
			break
		}
		at, kind := m.Break, civquestv1.InteractBlockIntent_HARVEST_BREAK
		if at == nil {
			at, kind = m.Place, civquestv1.InteractBlockIntent_PLACE_BLOCK
		}
		if t.Cell != lightSite(at) {
			t.Cell, t.Asks = lightSite(at), 0
		}
		t.Sent = tick
		if t.Asks++; t.Asks >= tendAsks {
			t.Asks = 0
			if m.Door && m.Break != nil {
				// Never given up, or the agent is shut in: ask again from the middle of the room.
				return send(stepInto(lw.agentID(), m.Centre)), false, true
			}
			t.Failed.add(at, lw.sheltering(), tick)
			lw.noteGivenUp("shelter cell refused", at)
		}
		return send(&civquestv1.AgentIntent{AgentId: lw.agentID(), Action: &civquestv1.AgentIntent_InteractBlock{
			InteractBlock: &civquestv1.InteractBlockIntent{Pos: at, InteractionType: kind, BlockOrItemId: m.Block},
		}}), false, true
	}
	return nil, false, true
}

// noteGivenUp says an ask about a shelter was given up, in the log and the play test records;
// no rest stands in for it.
func (lw *fsmWorld) noteGivenUp(what string, at *civquestv1.BlockPosProto) {
	log.Printf("[civquest-agent] %s %s at (%d,%d,%d) after %d asks", lw.agentID(), what, at.X, at.Y, at.Z, tendAsks)
	if lw.fsm.eventSink != nil {
		p := lw.pos()
		lw.fsm.eventSink(lw.Tick(), EventUnreachable, what, map[string]any{
			"target": []int32{at.X, at.Y, at.Z}, "position": []float64{p.GetX(), p.GetY(), p.GetZ()}})
	}
}

// stepInto walks into exactly the cell at to.
func stepInto(agentID string, to *civquestv1.Vec3) *civquestv1.AgentIntent {
	return recoverStep(agentID, int32(math.Floor(to.X)), int32(math.Floor(to.Y)), int32(math.Floor(to.Z)))
}

func (s *AgentState) cabinCompleteLocked() bool { return s.CabinBuilt >= blueprints.CabinTotalBlocks }

func (s *AgentState) bivouac() lightPos3 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.construction.site.Bivouac
}

// sheltered reports that pos is in a shelter of the agent's own.
func (s *AgentState) sheltered(pos *civquestv1.Vec3) bool {
	return insideCabin(pos, s.ownCabin()) || inBivouac(pos, s.bivouac())
}

// ownCabin is the site of the agent's finished cabin, or nil.
func (s *AgentState) ownCabin() *civquestv1.BlockPosProto {
	if s.GetCabinBuilt() < blueprints.CabinTotalBlocks {
		return nil
	}
	return s.GetShelterPos()
}

// doorwayStep is recovery in or into the agent's own cabin, which is no trap: the temporary
// blocks of the doorway are broken, and from inside the way out is walked. handled is false when
// the doorway is not what stands in the way, and ordinary recovery may go on.
func (loc *recoverLocal) doorwayStep(lw *fsmWorld, f *civquestv1.TelemetryFrame, pos *civquestv1.Vec3) (in *civquestv1.AgentIntent, handled bool) {
	if loc.Cause == CauseCongestion {
		return nil, false
	}
	breakCell := func(at *civquestv1.BlockPosProto, id string) *civquestv1.AgentIntent {
		return recoverBreak(lw.agentID(), &civquestv1.VisibleBlock{Pos: at, BlockId: id})
	}
	if b := lw.ctx.State.bivouac(); inBivouac(pos, b) {
		for i := bivouacBlocks - 1; i >= bivouacDoor; i-- {
			at := bivouacCell(b, i)
			if v := FindVisibleBlockAt(f, at.X, at.Y, at.Z); v != nil && isSuffocatingBlock(v.BlockId) {
				return breakCell(at, v.BlockId), true
			}
		}
		return nil, false
	}
	site := lw.ctx.State.ownCabin()
	if site == nil {
		return nil, false
	}
	inside := insideCabin(pos, site)
	bound := loc.HasTarget && insideCabin(&civquestv1.Vec3{X: loc.Target[0], Y: loc.Target[1], Z: loc.Target[2]}, site)
	if !inside && !bound {
		return nil, false
	}
	door := lookAtOpenings(f, pos, site)[0]
	for i := len(door.Cells) - 1; i >= 0; i-- {
		if c := door.Cells[i]; c.Stand == standsTemporary && withinReachOf(pos, c.At, tendReach) {
			return breakCell(c.At, c.Block), true
		}
	}
	if !inside {
		return nil, false
	}
	walk := func(to *civquestv1.Vec3) (*civquestv1.AgentIntent, bool) {
		loc.Attempts++
		return stepInto(lw.agentID(), to), true
	}
	switch {
	case door.any(standsUnseen) || door.any(standsTemporary):
		return walk(cabinCentre(site))
	case loc.Attempts < doorwayWalks:
		return walk(cabinDoorstep(site))
	case door.any(standsFitting) && withinReachOf(pos, door.Cells[0].At, tendReach):
		return breakCell(door.Cells[0].At, door.Cells[0].Block), true
	}
	return nil, false
}

func intAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
