package system1

import (
	"testing"

	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
)

func holdCtx(tick int64, opts ...fo) *FSMContext {
	f := rf(tick, 3000, opts...)
	return &FSMContext{AgentID: "hold", State: NewAgentState(), Frame: f}
}

func TestEmergencyResolved_Drowning(t *testing.T) {
	var el emergencyLocal
	el.observe(holdCtx(100, withWater(true, true, 100)), 100) // 33% air, submerged
	if !el.Drowning {
		t.Fatal("submerged with 33% air must latch drowning (no damage edge needed)")
	}
	for _, tc := range []struct {
		name string
		opts []fo
		want bool
	}{
		{"still submerged", []fo{withWater(true, true, 290)}, false},
		{"surface swimming, air full, land known", []fo{withWater(true, false, 300), withBlocks(blk(6, 64, 0, "minecraft:sand"))}, false},
		{"surface swimming, air full, no land known", []fo{withWater(true, false, 300)}, true},
		{"surface swimming, air 60%, no land known", []fo{withWater(true, false, 180)}, false},
		{"dry but air 60%", []fo{withWater(false, false, 180)}, false},
		{"dry, air 80%", []fo{withWater(false, false, 240)}, true},
	} {
		e := el
		ctx := holdCtx(200, tc.opts...)
		e.observe(ctx, 200)
		if got := e.resolved(ctx, 200); got != tc.want {
			t.Errorf("%s: resolved=%v want %v", tc.name, got, tc.want)
		}
	}
}

// A head in air with land in view: the walk ashore is tried for shoreTicks, then the
// emergency ends whether or not it got there (cq-cly).
func TestEmergencyResolved_WayAshoreIsBounded(t *testing.T) {
	land := withBlocks(blk(6, 64, 0, "minecraft:sand"))
	el := emergencyLocal{Drowning: true}
	if in := el.drownIntent(holdCtx(100, land, withWater(true, false, 300)), 100); in.GetNavigate().GetTarget() == nil {
		t.Fatalf("no walk ashore: %v", in)
	}
	for tick, want := range map[int64]bool{99 + shoreTicks: false, 100 + shoreTicks: true} {
		c := holdCtx(tick, land, withWater(true, false, 300))
		e := el
		e.observe(c, tick)
		if got := e.resolved(c, tick); got != want {
			t.Errorf("tick %d: resolved=%v want %v", tick, got, want)
		}
	}
}

// The block in the way of the air is broken from within reach, and left when its break has been
// given up: the swim is asked for instead (cq-cly).
func TestDrownIntent_BreaksTheBlockInTheWay(t *testing.T) {
	blocked := func(at *civquestv1.BlockPosProto) fo {
		return func(f *civquestv1.TelemetryFrame) { f.Status.AirBlocker = at }
	}
	near := &civquestv1.BlockPosProto{X: 0, Y: 66, Z: 0}
	el := emergencyLocal{Drowning: true}
	ctx := holdCtx(100, withWater(true, true, 100), blocked(near))
	if in := el.drownIntent(ctx, 100); in.GetInteractBlock().GetInteractionType() != civquestv1.InteractBlockIntent_HARVEST_BREAK {
		t.Fatalf("in reach: %v, want it broken", in)
	}
	if in := el.drownIntent(ctx, 104); in != nil {
		t.Errorf("asked again at once: %v", in)
	}
	refused := withBlocks(&civquestv1.VisibleBlock{Pos: near, BlockId: "minecraft:stone", BreakRefused: true})
	for name, c := range map[string]*FSMContext{
		"refused":      holdCtx(200, withWater(true, true, 100), blocked(near), refused),
		"out of reach": holdCtx(200, withWater(true, true, 100), blocked(&civquestv1.BlockPosProto{X: 0, Y: 80, Z: 0})),
	} {
		e := emergencyLocal{Drowning: true}
		if in := e.drownIntent(c, 200); !in.GetNavigate().GetToAir() {
			t.Errorf("%s: %v, want the swim to air", name, in)
		}
	}
}

func TestEmergencyResolved_FireAndMobWindows(t *testing.T) {
	var el emergencyLocal
	el.observe(holdCtx(100, withBurning(true)), 100)
	ctx := holdCtx(105, withBurning(true))
	el.observe(ctx, 105)
	if el.resolved(ctx, 105) {
		t.Fatal("burning must not resolve")
	}
	ctx = holdCtx(110)
	el.observe(ctx, 110)
	if !el.resolved(ctx, 110) {
		t.Fatal("not burning and no mob must resolve")
	}

	el = emergencyLocal{}
	mob := withEntities(zombieAt(5, 3, 0, 3))
	ctx = holdCtx(100, mob)
	el.observe(ctx, 100)
	for tick, want := range map[int64]bool{105: false, 109: false, 110: true} {
		c := holdCtx(tick)
		e := el
		e.observe(c, tick)
		if got := e.resolved(c, tick); got != want {
			t.Errorf("tick %d: resolved=%v want %v (settle %d)", tick, got, want, emergencySettleHostileTicks)
		}
	}
	el.LastDamageTick = 105
	c := holdCtx(112)
	el.observe(c, 112)
	if el.resolved(c, 112) {
		t.Fatal("damage 7 ticks ago must keep the hold")
	}
}

func TestEngagement_HeldVerdictEscalatesOnceAndDirectiveOverrides(t *testing.T) {
	var e engagement
	in := engagementInput{Tick: 100, Target: 7, HasThreat: true, DefaultFlee: false, HP: 20, MaxHP: 20}
	if e.resolve(in) || e.ID != "7@100" {
		t.Fatalf("expected fight, id 7@100: %+v", e)
	}
	in.Tick, in.DefaultFlee, in.HP = 110, true, 9 // confidence collapsed: raw panic would flip
	if e.resolve(in) {
		t.Fatal("verdict must be held through a default flip")
	}
	in.Tick, in.HP = 120, 3
	if !e.resolve(in) || !e.Escalated {
		t.Fatal("HP floor must escalate to flee once")
	}
	in.Tick, in.DefaultFlee, in.HP = 130, false, 18
	if !e.resolve(in) {
		t.Fatal("flee must never revert to fight inside the engagement")
	}

	// Midbrain override arrives mid-engagement; absent a directive the default stands.
	e = engagement{}
	in = engagementInput{Tick: 100, Target: 7, HasThreat: true, DefaultFlee: true, HP: 20, MaxHP: 20}
	if !e.resolve(in) {
		t.Fatal("default flee expected")
	}
	in.Tick, in.DirectiveAct, in.DirectiveAt = 105, DirectiveActionEngageThreat, 103
	if e.resolve(in) {
		t.Fatal("ENGAGE_THREAT issued during the engagement must override to fight")
	}
	in.Tick = 110
	if e.resolve(in) {
		t.Fatal("applied override is held, not re-applied/flipped back")
	}
	// A directive issued before the engagement started is not about it.
	e = engagement{}
	in = engagementInput{Tick: 200, Target: 8, HasThreat: true, DefaultFlee: true, HP: 20, MaxHP: 20, DirectiveAct: DirectiveActionEngageThreat, DirectiveAt: 150}
	if !e.resolve(in) {
		t.Fatal("stale directive must not override")
	}
	// Engagement ends after the idle window and the next one decides afresh.
	e.resolve(engagementInput{Tick: 200 + engagementIdleTicks + 1, DefaultFlee: false, HP: 20, MaxHP: 20}) // quiet past the idle window
	in = engagementInput{Tick: 250, Target: 9, HasThreat: true, DefaultFlee: false, HP: 20, MaxHP: 20}
	if e.resolve(in) || e.ID != "9@250" {
		t.Fatalf("expected a fresh fight engagement: %+v", e)
	}
}
