package integration

// cq-886: the temporary shelter asked to place blocks into cells its builder's own body
// overlapped, for minutes, without moving.

import (
	"testing"

	"github.com/btposey/civquest/orchestrator-go/internal/db"
	"github.com/btposey/civquest/orchestrator-go/internal/eval"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1"
	"github.com/btposey/civquest/orchestrator-go/internal/system1/watchdog"
	"github.com/btposey/civquest/orchestrator-go/internal/system1/watchdog/watchdogtest"

	"path/filepath"
)

// farBuilder is an agent at night 140 blocks from its settlement, standing at start.
func farBuilder(t *testing.T, start eval.SimVec, setup func(*eval.SyntheticStartingWorld)) *eval.PlaytestSim {
	t.Helper()
	reg, err := db.OpenCivicRegistryDB(filepath.Join(t.TempDir(), "civic.db"), "clan")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reg.Close() })
	w := eval.NewBlankWorld()
	w.FillGround(110, -30, 170, 30, "")
	if setup != nil {
		setup(w)
	}
	return eval.NewPlaytestSim(eval.PlaytestSimConfig{
		Profession: "EXPLORER", Stage: system1.StageBootstrap, World: w, TimeOfDay: 14000, Start: start,
		Inventory: append(simKit(), &civquestv1.ItemStackProto{ItemId: "minecraft:cobblestone", Count: 40}),
		Setup: func(st *system1.AgentState) {
			st.SetBedRegistry(reg)
			st.SetCollectiveSettlementSite(0.5, 64, 0.5)
		},
	})
}

func TestBivouac_BuiltByABuilderStandingAtItsCellsEdge(t *testing.T) {
	// The corner of the cell: the body is in the cells east, south and between.
	s := farBuilder(t, eval.SimVec{X: 140.95, Y: 64, Z: 0.9}, nil)
	if !s.RunUntil(func(s *eval.PlaytestSim) bool { return len(s.Placed) == 9 }, 2*simTicksPerMinute) {
		t.Fatalf("shelter not built: %d placed, %d refused for the builder's own body, pos %+v\n%s",
			len(s.Placed), s.BodyRefusals(), s.Pos, traceTail(s, len(s.Steps)-30, len(s.Steps)))
	}
	if n := s.BodyRefusals(); n != 0 {
		t.Errorf("asked %d times to place where it stood", n)
	}
}

func TestBivouac_ThatCannotBeBuiltIsLeft(t *testing.T) {
	// A flower that gives way to nothing stands in the east wall's cell, as the sim sees it:
	// listed, not solid, and occupying the cell.
	cell := eval.BlockPosKey{X: 141, Y: 64, Z: 0}
	s := farBuilder(t, eval.SimVec{X: 140.5, Y: 64, Z: 0.5}, func(w *eval.SyntheticStartingWorld) {
		w.Blocks[cell] = "minecraft:torch"
	})
	watchdogtest.Expect(t, s.FSM, watchdog.NoProgress, "exploration",
		"cq-3cr: the shelter is left and it stands silent all night")
	asks := func() int {
		n := 0
		for _, in := range s.Intents() {
			if ib := in.GetInteractBlock(); ib != nil && ib.InteractionType == civquestv1.InteractBlockIntent_PLACE_BLOCK &&
				ib.Pos.X == cell.X && ib.Pos.Y == cell.Y && ib.Pos.Z == cell.Z {
				n++
			}
		}
		return n
	}
	s.Run(3 * simTicksPerMinute)
	if n := asks(); n == 0 || n > 6 {
		t.Errorf("asked %d times for the cell that refuses, want a bounded few\n%s", n, traceTail(s, len(s.Steps)-30, len(s.Steps)))
	}
	if len(s.Placed) >= 9 {
		t.Errorf("placed %d", len(s.Placed))
	}
	for _, st := range s.Steps[len(s.Steps)/2:] {
		if st.Top == "shelter" {
			t.Fatalf("still on the shelter that cannot be built at tick %d\n%s", st.Tick, traceTail(s, len(s.Steps)-30, len(s.Steps)))
		}
	}
}
