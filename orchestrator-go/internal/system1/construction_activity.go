package system1

// Blueprint construction as a frame-local activity (ADR-036, bead cq-gpa.6).
//
// One agent builds the recommended blueprint, bottom-up. The Local is the project cursor
// (blueprint, anchor, block index); the work list is derived once in Init and treated as
// read-only. Progress is banked to AgentState (constructionStore) when the frame exits, so a
// dusk/sleep interruption resumes where it stopped and a finished blueprint is not rebuilt.

import (
	"math"
	"strings"
	"sync"

	"github.com/btposey/civquest/orchestrator-go/internal/blueprints"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1/htpda"
)

const activityKindConstruction = "construction"

// constructionActionTicks throttles intent emission (one navigate/dig/place per interval).
const constructionActionTicks = int64(5)

// constructionSiteOffset places the site east of the home origin, clear of the outpost cabin.
const constructionSiteOffset = 8

// ConstructionProgress is the banked project cursor (Store: written by the construction frame
// on exit, read by the next one's args).
type ConstructionProgress struct {
	BlueprintID string
	AX, AY, AZ  int
	Item        int
}

// constructionState is the AgentState slice for construction (progress + finished projects).
type constructionState struct {
	site     siteMemory // lights and openings of the cabin site (shelter_activity.go)
	mu       sync.Mutex
	progress *ConstructionProgress
	built    map[string]bool
}

// constructionStore is the Store write a construction frame emits when it exits.
type constructionStore struct {
	Progress ConstructionProgress
	Done     bool
}

// ConstructionProgressOf returns the banked in-flight project, if any.
func (s *AgentState) ConstructionProgressOf() (ConstructionProgress, bool) {
	if s == nil {
		return ConstructionProgress{}, false
	}
	s.construction.mu.Lock()
	defer s.construction.mu.Unlock()
	if s.construction.progress == nil {
		return ConstructionProgress{}, false
	}
	return *s.construction.progress, true
}

// IsBlueprintBuilt reports whether this agent finished building the blueprint.
func (s *AgentState) IsBlueprintBuilt(id string) bool {
	if s == nil {
		return false
	}
	s.construction.mu.Lock()
	defer s.construction.mu.Unlock()
	return s.construction.built[id]
}

func (s *AgentState) applyConstructionStore(w constructionStore) {
	s.construction.mu.Lock()
	defer s.construction.mu.Unlock()
	if w.Done {
		if s.construction.built == nil {
			s.construction.built = map[string]bool{}
		}
		s.construction.built[w.Progress.BlueprintID] = true
		s.construction.progress = nil
		return
	}
	p := w.Progress
	s.construction.progress = &p
}

// constructionArgs starts (or resumes) a project.
type constructionArgs struct {
	Blueprint *blueprints.Blueprint
	Anchor    [3]int
	Item      int
}

// constructionLocal is the construction frame Local.
type constructionLocal struct {
	BlueprintID string
	Anchor      [3]int
	Work        []*civquestv1.BuildBlockIntent // read-only after Init
	Item        int
	LastAction  int64
	Done        bool
	Breaks      breakRecord // refused_breaks.go
}

func (l constructionLocal) progress() ConstructionProgress {
	return ConstructionProgress{BlueprintID: l.BlueprintID, AX: l.Anchor[0], AY: l.Anchor[1], AZ: l.Anchor[2], Item: l.Item}
}

// current returns the block the cursor points at; ok=false means the project is complete.
func (l constructionLocal) current() (*civquestv1.BuildBlockIntent, bool) {
	if l.Item < len(l.Work) {
		return l.Work[l.Item], true
	}
	return nil, false
}

// centre is the middle of the structure's ground plan.
func (l constructionLocal) centre() (x, z float64) {
	if len(l.Work) == 0 {
		return 0, 0
	}
	low, high := [2]int32{math.MaxInt32, math.MaxInt32}, [2]int32{math.MinInt32, math.MinInt32}
	for _, w := range l.Work {
		p := w.GetTargetVoxel()
		low = [2]int32{min(low[0], p.GetX()), min(low[1], p.GetZ())}
		high = [2]int32{max(high[0], p.GetX()), max(high[1], p.GetZ())}
	}
	return float64(low[0]+high[0]+1) / 2, float64(low[1]+high[1]+1) / 2
}

type constructionActivity struct{ frameBase }

func (a constructionActivity) Propose(w htpda.World) htpda.Bid { return proposeManaged(a, w) }
func (a constructionActivity) Step(w htpda.World, local any, ev htpda.Event) htpda.Step {
	return stepManaged(a, w, local, ev)
}
func (constructionActivity) fallThrough(*fsmWorld) bool { return true }

func (constructionActivity) Init(_ htpda.World, args any) (any, htpda.Lease) {
	a, _ := args.(constructionArgs)
	l := constructionLocal{Anchor: a.Anchor, Item: a.Item}
	if a.Blueprint == nil {
		l.Done = true
		return l, htpda.Lease{}
	}
	l.BlueprintID = a.Blueprint.ID
	vm, err := a.Blueprint.ToVoxelMatrix()
	if err != nil {
		l.Done = true
		return l, htpda.Lease{}
	}
	l.Work = blueprints.BuildOrder(vm, a.Anchor[0], a.Anchor[1], a.Anchor[2])
	return l, htpda.Lease{}
}

// project resolves what to build: the banked in-flight project, else the recommended
// blueprint (not yet built) at a site beside the home origin.
func (constructionActivity) project(lw *fsmWorld) (constructionArgs, bool) {
	ctx := lw.ctx
	if ctx == nil || ctx.State == nil || lw.reg == nil {
		return constructionArgs{}, false
	}
	ev, ok := lw.reg.GetEvaluator("blueprint")
	if !ok {
		return constructionArgs{}, false
	}
	be, ok := ev.(*BlueprintEvaluator)
	if !ok {
		return constructionArgs{}, false
	}
	if p, ok := ctx.State.ConstructionProgressOf(); ok {
		if bp := be.blueprintByID(p.BlueprintID); bp != nil {
			return constructionArgs{Blueprint: bp, Anchor: [3]int{p.AX, p.AY, p.AZ}, Item: p.Item}, true
		}
	}
	if ctx.Facts == nil {
		return constructionArgs{}, false
	}
	rec := ctx.Facts.GetString("blueprint.recommended")
	home := ctx.State.GetHomeOrigin()
	if rec == "" || home == nil || ctx.State.IsBlueprintBuilt(rec) {
		return constructionArgs{}, false
	}
	bp := be.blueprintByID(rec)
	if bp == nil {
		return constructionArgs{}, false
	}
	return constructionArgs{Blueprint: bp, Anchor: [3]int{int(math.Floor(home.X)) + constructionSiteOffset, int(math.Floor(home.Y)), int(math.Floor(home.Z))}}, true
}

func (a constructionActivity) args(lw *fsmWorld) (any, bool) {
	p, ok := a.project(lw)
	if !ok {
		return nil, false
	}
	return p, true
}

// eligible: SETTLEMENT, awake, daytime working routine, no conversation, a project to build.
func (a constructionActivity) eligible(lw *fsmWorld) bool {
	ctx := lw.ctx
	if lw.fsm.currentStage != StageSettlement || ctx == nil || ctx.Frame == nil || ctx.Frame.Status == nil {
		return false
	}
	f := ctx.Frame
	if len(f.IncomingChats) > 0 || f.PendingTrade != nil || f.Status.IsSleeping || ctx.IsDuskOrNight() || hasSurvivalPreemption(f) {
		return false
	}
	switch lw.fsm.currentRoutine {
	case RoutinePrimaryDuty, RoutineSecondaryHobby:
	default:
		return false
	}
	_, ok := a.project(lw)
	return ok
}

func (constructionActivity) ended(local any) bool {
	l, _ := local.(constructionLocal)
	return l.Done
}

func (a constructionActivity) store(local any) htpda.StoreWrite {
	l, _ := local.(constructionLocal)
	return constructionStore{Progress: l.progress(), Done: l.Done && l.BlueprintID != ""}
}

func (a constructionActivity) cancel(local any) htpda.Step {
	return htpda.Step{Op: htpda.OpPop, Store: []htpda.StoreWrite{a.store(local)}}
}

func (a constructionActivity) exit(lw *fsmWorld, local any, intents []*civquestv1.AgentIntent, halt bool) htpda.Step {
	st := popFrame(lw, a.kind, intents, halt)
	st.Store = []htpda.StoreWrite{a.store(local)}
	return st
}

// run is one step: hold while pathing or inside the action throttle, else emit the next
// navigate/dig/place for the cursor's work item.
func (a constructionActivity) run(lw *fsmWorld, local any) htpda.Step {
	l, _ := local.(constructionLocal)
	f := lw.ctx.Frame
	work, ok := l.current()
	if !ok {
		l.Done = true
		return htpda.Step{Op: htpda.OpStay, Next: l}
	}
	if f.Status.NavigationState == civquestv1.NavigationState_NAVIGATION_STATE_PATHING ||
		(l.LastAction > 0 && f.WorldTick >= l.LastAction && f.WorldTick-l.LastAction < constructionActionTicks) {
		return htpda.Step{Op: htpda.OpStay, Next: l}
	}
	cx, cz := l.centre()
	intents, advance := constructionWorkStep(f, cx, cz, work, func(b *civquestv1.VisibleBlock) bool {
		return lw.ctx.State.unbreakable(b, f.WorldTick)
	})
	if advance {
		l.Item++
	}
	if len(intents) > 0 {
		l.LastAction = f.WorldTick
	}
	return htpda.Step{Op: htpda.OpStay, Next: l, Intents: intents}
}

// tick is unused (the frame drives run directly) but required by waterfallActivity.
func (constructionActivity) tick(*fsmWorld) ([]FSMIntent, bool) { return nil, true }

// constructionWorkStep is the pure core of one blueprint block: approach it from outside the
// structure, whose middle is (cx, cz), clear terrain obstructing it, or place it. advance
// reports that the block is done (placed, or skipped for lacking a target or having one that
// will not be cleared) and the caller's cursor moves on.
func constructionWorkStep(frame *civquestv1.TelemetryFrame, cx, cz float64, work *civquestv1.BuildBlockIntent,
	unbreakable func(*civquestv1.VisibleBlock) bool) ([]*civquestv1.AgentIntent, bool) {
	voxel := work.TargetVoxel
	if voxel == nil {
		return nil, true
	}
	pos := frame.Status.Position
	at := &civquestv1.Vec3{X: float64(voxel.X) + 0.5, Y: float64(voxel.Y), Z: float64(voxel.Z) + 0.5}
	if math.Sqrt(math.Pow(at.X-pos.X, 2)+math.Pow(at.Y+0.5-pos.Y, 2)+math.Pow(at.Z-pos.Z, 2)) > 4.0 {
		// Stand outside the structure, so the builder is not walled in.
		at.X += math.Copysign(2, at.X-cx)
		at.Z += math.Copysign(2, at.Z-cz)
		return []*civquestv1.AgentIntent{{Action: &civquestv1.AgentIntent_Navigate{Navigate: &civquestv1.NavigateIntent{
			Target: at, SpeedMultiplier: 1.0, ArrivalTolerance: 2,
		}}}}, false
	}

	wanted := work.BlockStateString
	if b := FindVisibleBlockAt(frame, voxel.X, voxel.Y, voxel.Z); b != nil && b.BlockId != "" &&
		!strings.EqualFold(b.BlockId, "minecraft:air") && !strings.EqualFold(b.BlockId, "air") &&
		blueprints.NormalizeItemID(b.BlockId) != blueprints.NormalizeItemID(wanted) {
		if unbreakable(b) {
			return nil, true
		}
		// Clear the cell first; the cursor stays.
		return []*civquestv1.AgentIntent{{Action: &civquestv1.AgentIntent_InteractBlock{InteractBlock: &civquestv1.InteractBlockIntent{
			Pos: voxel, InteractionType: civquestv1.InteractBlockIntent_HARVEST_BREAK, BlockOrItemId: b.BlockId,
		}}}}, false
	}

	carried := map[string]int{}
	for _, item := range frame.Status.GetInventory() {
		if item != nil && item.Count > 0 && item.ItemId != "" {
			carried[blueprints.NormalizeItemID(item.ItemId)] += int(item.Count)
		}
	}
	return []*civquestv1.AgentIntent{{Action: &civquestv1.AgentIntent_InteractBlock{InteractBlock: &civquestv1.InteractBlockIntent{
		Pos: voxel, InteractionType: civquestv1.InteractBlockIntent_PLACE_BLOCK,
		BlockOrItemId: blueprints.ResolveInSituBlock(wanted, carried, wanted),
	}}}}, true
}

// blueprintByID returns the library blueprint with id (nil when unknown).
func (e *BlueprintEvaluator) blueprintByID(id string) *blueprints.Blueprint {
	for _, bp := range e.getLibraryBlueprints() {
		if bp != nil && bp.ID == id {
			return bp
		}
	}
	return nil
}
