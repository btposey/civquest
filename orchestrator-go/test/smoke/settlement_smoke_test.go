package smoke

import (
	"math"
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/eval"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1"
)

// cq-71l.8: s1.skill.armory_militia. An off-watch guard with an armory deficit and materials
// places a crafting table, then crafts a weapon, and clears the maintenance flag.
func TestSmoke_ArmoryCraftsWeapon(t *testing.T) {
	inv := append(survivalKit(),
		&civquestv1.ItemStackProto{ItemId: "minecraft:cobblestone", Count: 6},
		&civquestv1.ItemStackProto{ItemId: "minecraft:stick", Count: 4},
		&civquestv1.ItemStackProto{ItemId: "minecraft:crafting_table", Count: 1},
	)
	sim := newSim(t, "armorer", "GUARD", eval.TimeWarpConfig{InitialTimeOfDay: 1200, InitialInventory: inv})
	st := sim.Runtime().System1State()
	st.SetHomeOrigin(&civquestv1.Vec3{X: 0.5, Y: 64, Z: 0.5})
	consecrate(st)
	st.SetArmoryMaintenanceNeeded(true)

	var placedTable, crafted bool
	var recipe string
	for i := 0; i < 200 && !crafted; i++ {
		if err := sim.Step(4); err != nil {
			t.Fatal(err)
		}
		for _, in := range sim.IntentsThisStep {
			if ib := in.GetInteractBlock(); ib != nil && ib.BlockOrItemId == "minecraft:crafting_table" &&
				ib.InteractionType == civquestv1.InteractBlockIntent_PLACE_BLOCK {
				placedTable = true
			}
			if c := in.GetCraftItem(); c != nil {
				crafted, recipe = true, c.RecipeId
			}
		}
	}
	if !placedTable {
		t.Fatal("armory never placed the crafting table")
	}
	if !crafted || recipe != "minecraft:stone_sword" {
		t.Fatalf("expected a stone_sword craft from cobblestone+stick, got crafted=%v recipe=%q", crafted, recipe)
	}
	if n := sim.InventoryItemCount("minecraft:stone_sword"); n < 1 {
		t.Fatalf("crafted weapon missing from inventory (stone_sword=%d)", n)
	}
	// Materials are exhausted for other categories: the flag must clear so the guard goes back to duty.
	for i := 0; i < 20 && st.IsArmoryMaintenanceNeeded(); i++ {
		_ = sim.Step(4)
	}
	if st.IsArmoryMaintenanceNeeded() {
		t.Fatal("armory maintenance flag never cleared after crafting")
	}
}

// cq-71l.8: s1.evaluator.colonize. An agent flagged as establishing a new settlement enters
// the COLONIZE stage, scouts away, and claims a new site (home origin relocates, outpost added).
func TestSmoke_ColonizePicksNewSite(t *testing.T) {
	sim := newSim(t, "pioneer", "EXPLORER", eval.TimeWarpConfig{InitialTimeOfDay: 1500, InitialInventory: survivalKit()})
	st := sim.Runtime().System1State()
	st.SetEstablishingNewSettlement(true)
	st.SetHomeOrigin(&civquestv1.Vec3{X: 0.5, Y: 64, Z: 0.5})
	home0 := civquestv1.Vec3{X: 0.5, Y: 64, Z: 0.5}

	sawColonize := false
	relocated := false
	for i := 0; i < 3500 && !relocated; i++ {
		if err := sim.Step(4); err != nil {
			t.Fatal(err)
		}
		if sim.CurrentFSMState() == system1.StageColonize {
			sawColonize = true
		}
		if h := st.GetHomeOrigin(); h != nil && math.Hypot(h.X-home0.X, h.Z-home0.Z) > 50 && len(st.GetOutposts()) >= 2 {
			relocated = true
		}
	}
	if !sawColonize {
		t.Fatal("agent never entered the COLONIZE stage")
	}
	if !relocated {
		t.Fatalf("colonize never picked a new site: home=%v outposts=%d", st.GetHomeOrigin(), len(st.GetOutposts()))
	}
}

// cq-71l.8: feat.sapling_replant (ADR-025) lives on branch wip/ladders-replant-carry and is
// tracked as `wip` in the coverage matrix; its smoke test lands with that branch.
