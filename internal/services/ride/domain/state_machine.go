package domain

import (
	"fmt"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

// RideStateMachine defines valid state transitions for rides
type RideStateMachine struct{}

// ValidTransitions defines the allowed state transitions
// Each key is the current state, and the value is a slice of allowed next states
var ValidTransitions = map[core.RideStatus][]core.RideStatus{
	core.RideStatusRequested: {
		core.RideStatusMatched,
		core.RideStatusCancelled,
	},
	core.RideStatusMatched: {
		core.RideStatusEnRoute,
		core.RideStatusCancelled,
	},
	core.RideStatusEnRoute: {
		core.RideStatusArrived,
		core.RideStatusCancelled,
	},
	core.RideStatusArrived: {
		core.RideStatusInProgress,
		core.RideStatusCancelled,
	},
	core.RideStatusInProgress: {
		core.RideStatusCompleted,
		core.RideStatusCancelled,
	},
	core.RideStatusCompleted: {
		// Terminal state - no transitions allowed
	},
	core.RideStatusCancelled: {
		// Terminal state - no transitions allowed
	},
}

// CanTransition checks if a state transition is valid
func (sm *RideStateMachine) CanTransition(from, to core.RideStatus) bool {
	allowedStates, exists := ValidTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedStates {
		if allowed == to {
			return true
		}
	}

	return false
}

// ValidateTransition validates a state transition and returns an error if invalid
func (sm *RideStateMachine) ValidateTransition(from, to core.RideStatus) error {
	if from == to {
		// Same state is allowed (idempotent)
		return nil
	}

	if !sm.CanTransition(from, to) {
		return fmt.Errorf("invalid state transition: cannot transition from %s to %s", from, to)
	}

	return nil
}

// ValidateTransitionWithDriver validates state transition and driver assignment
func (sm *RideStateMachine) ValidateTransitionWithDriver(from, to core.RideStatus, driverID *uuid.UUID) error {
	// First validate the transition itself
	if err := sm.ValidateTransition(from, to); err != nil {
		return err
	}

	// States that require a driver to be assigned
	requiresDriver := map[core.RideStatus]bool{
		core.RideStatusMatched:    true,
		core.RideStatusEnRoute:    true,
		core.RideStatusArrived:    true,
		core.RideStatusInProgress: true,
	}

	// If transitioning to a state that requires a driver, validate driver is assigned
	if requiresDriver[to] && (driverID == nil || driverID.IsZero()) {
		return fmt.Errorf("cannot transition to %s without a driver assigned", to)
	}

	return nil
}

// GetValidNextStates returns all valid states that can be transitioned to from the current state
func (sm *RideStateMachine) GetValidNextStates(current core.RideStatus) []core.RideStatus {
	return ValidTransitions[current]
}

// IsTerminalState checks if a state is terminal (no transitions allowed)
func (sm *RideStateMachine) IsTerminalState(state core.RideStatus) bool {
	allowedStates := ValidTransitions[state]
	return len(allowedStates) == 0
}

// ParseRideStatus safely parses a string to RideStatus
func ParseRideStatus(status string) (core.RideStatus, error) {
	switch status {
	case core.RideStatusRequested.String():
		return core.RideStatusRequested, nil
	case core.RideStatusMatched.String():
		return core.RideStatusMatched, nil
	case core.RideStatusEnRoute.String():
		return core.RideStatusEnRoute, nil
	case core.RideStatusArrived.String():
		return core.RideStatusArrived, nil
	case core.RideStatusInProgress.String():
		return core.RideStatusInProgress, nil
	case core.RideStatusCompleted.String():
		return core.RideStatusCompleted, nil
	case core.RideStatusCancelled.String():
		return core.RideStatusCancelled, nil
	default:
		return 0, fmt.Errorf("invalid ride status: %s", status)
	}
}
