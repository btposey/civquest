package system1

import (
	"github.com/btposey/civquest/orchestrator-go/internal/blueprints"
	civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"
	"github.com/btposey/civquest/orchestrator-go/internal/xdg"
)

// ComputeCircadianRoutine calculates the Tier 2 circadian routine deterministically without heap allocations.
func ComputeCircadianRoutine(
	timeOfDay int64,
	weather civquestv1.Weather,
	agentCfg *xdg.AgentIdentityConfig,
	state StateView,
) Routine {
	tod := ((timeOfDay % 24000) + 24000) % 24000

	if weather == civquestv1.Weather_WEATHER_THUNDER {
		return RoutineSleep
	}

	// Late Day Social Time at Tavern (11000 <= tod < 13000):
	// Both 1st shift and 3rd shift evaluate to RoutineTavernSocial!
	// (If companion active, RoutineCamp).
	if tod >= 11000 && tod < 13000 {
		if state != nil && state.IsCompanionActive() {
			return RoutineCamp
		}
		return RoutineTavernSocial
	}

	shift := agentCfg.EffectiveShift()

	if shift == xdg.ShiftThird {
		// 3rd Shift (Night Watch):
		// [13000, 23500): RoutineCivicPatrol ("night watch and perimeter patrol during monster emergence")
		if tod >= 13000 && tod < 23500 {
			if state != nil && state.IsCompanionActive() {
				return RoutineCamp
			}
			return RoutineCivicPatrol
		}
		// [23500, 1000): RoutineDawnPrep ("dawn watch debrief and morning handover to 1st shift")
		if tod >= 23500 || tod < 1000 {
			return RoutineDawnPrep
		}
		// [1000, 2000): Post-dawn off-watch waking hour after dawn handover
		if tod >= 1000 && tod < 2000 {
			if state != nil && state.IsArmoryMaintenanceNeeded() {
				return RoutineArmoryMaintenance
			}
			if state != nil && !state.IsArmoryMaintenanceNeeded() {
				return RoutineSecondaryHobby
			}
			return RoutineDawnPrep
		}
		// [2000, 10000): RoutineSleep ("daytime sleep during safe daylight hours")
		if tod >= 2000 && tod < 10000 {
			if state != nil && state.IsCompanionActive() {
				return RoutineCamp
			}
			return RoutineSleep
		}
		// [10000, 11000): Pre-tavern afternoon waking hour
		if state != nil && state.IsArmoryMaintenanceNeeded() {
			return RoutineArmoryMaintenance
		}
		return RoutineSecondaryHobby
	}

	// 1st Shift (Day Shift):
	// [23500, 1000): RoutineDawnPrep ("dawn awakening and morning routine")
	if tod >= 23500 || tod < 1000 {
		return RoutineDawnPrep
	}

	// [1000, 8000): RoutinePrimaryDuty (or RoutineCivicPatrol if patrol active, or RoutineSecondaryHobby if blocked)
	if tod >= 1000 && tod < 8000 {
		if state != nil && state.IsCivicPatrolActive() {
			return RoutineCivicPatrol
		}
		if state != nil && state.IsPrimaryDutyBlocked() {
			return RoutineSecondaryHobby
		}
		return RoutinePrimaryDuty
	}

	// [8000, 11000): RoutineSecondaryHobby ("gathering and practicing secondary hobby")
	if tod >= 8000 && tod < 11000 {
		return RoutineSecondaryHobby
	}

	// [13000, 23500): RoutineSleep ("sleeping through the night in assigned bed")
	if state != nil && state.IsCompanionActive() {
		return RoutineCamp
	}
	return RoutineSleep
}

// isStateShelterOrBedSatisfied returns true if state records a completed cabin shelter or assigned bed.
func isStateShelterOrBedSatisfied(state StateView) bool {
	if state == nil {
		return false
	}
	if state.GetAssignedBed() != nil {
		return true
	}
	return state.GetCabinBuilt() >= blueprints.CabinTotalBlocks
}

// gateBootstrapCircadianRoutine suppresses passive evening social and sleep idling while in BOOTSTRAP
// until basic shelter or an assigned bed has been secured (ADR-032 §4).
func gateBootstrapCircadianRoutine(stage Stage, routine Routine, state StateView, shelterOrBedSatisfied bool) Routine {
	if stage != StageBootstrap || shelterOrBedSatisfied {
		return routine
	}
	if state != nil && state.IsCompanionActive() {
		return routine
	}
	if routine == RoutineTavernSocial || routine == RoutineSleep {
		return RoutinePrimaryDuty
	}
	return routine
}
