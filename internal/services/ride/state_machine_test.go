package ride

import (
	"testing"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

func TestRideStateMachine_ValidTransitions(t *testing.T) {
	sm := &RideStateMachine{}

	tests := []struct {
		name     string
		from     core.RideStatus
		to       core.RideStatus
		expected bool
	}{
		// Valid forward transitions
		{"REQUESTED to MATCHED", core.RideStatusRequested, core.RideStatusMatched, true},
		{"REQUESTED to CANCELLED", core.RideStatusRequested, core.RideStatusCancelled, true},
		{"MATCHED to EN_ROUTE", core.RideStatusMatched, core.RideStatusEnRoute, true},
		{"MATCHED to CANCELLED", core.RideStatusMatched, core.RideStatusCancelled, true},
		{"EN_ROUTE to ARRIVED", core.RideStatusEnRoute, core.RideStatusArrived, true},
		{"EN_ROUTE to CANCELLED", core.RideStatusEnRoute, core.RideStatusCancelled, true},
		{"ARRIVED to IN_PROGRESS", core.RideStatusArrived, core.RideStatusInProgress, true},
		{"ARRIVED to CANCELLED", core.RideStatusArrived, core.RideStatusCancelled, true},
		{"IN_PROGRESS to COMPLETED", core.RideStatusInProgress, core.RideStatusCompleted, true},
		{"IN_PROGRESS to CANCELLED", core.RideStatusInProgress, core.RideStatusCancelled, true},

		// Invalid transitions (skipping states)
		{"REQUESTED to IN_PROGRESS", core.RideStatusRequested, core.RideStatusInProgress, false},
		{"REQUESTED to COMPLETED", core.RideStatusRequested, core.RideStatusCompleted, false},
		{"REQUESTED to EN_ROUTE", core.RideStatusRequested, core.RideStatusEnRoute, false},
		{"MATCHED to IN_PROGRESS", core.RideStatusMatched, core.RideStatusInProgress, false},
		{"MATCHED to COMPLETED", core.RideStatusMatched, core.RideStatusCompleted, false},
		{"MATCHED to ARRIVED", core.RideStatusMatched, core.RideStatusArrived, false},

		// Invalid backward transitions
		{"MATCHED to REQUESTED", core.RideStatusMatched, core.RideStatusRequested, false},
		{"EN_ROUTE to MATCHED", core.RideStatusEnRoute, core.RideStatusMatched, false},
		{"EN_ROUTE to REQUESTED", core.RideStatusEnRoute, core.RideStatusRequested, false},
		{"ARRIVED to EN_ROUTE", core.RideStatusArrived, core.RideStatusEnRoute, false},
		{"IN_PROGRESS to ARRIVED", core.RideStatusInProgress, core.RideStatusArrived, false},
		{"IN_PROGRESS to MATCHED", core.RideStatusInProgress, core.RideStatusMatched, false},

		// Terminal states (no transitions allowed)
		{"COMPLETED to CANCELLED", core.RideStatusCompleted, core.RideStatusCancelled, false},
		{"COMPLETED to REQUESTED", core.RideStatusCompleted, core.RideStatusRequested, false},
		{"CANCELLED to MATCHED", core.RideStatusCancelled, core.RideStatusMatched, false},
		{"CANCELLED to REQUESTED", core.RideStatusCancelled, core.RideStatusRequested, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sm.CanTransition(tt.from, tt.to)
			if result != tt.expected {
				t.Errorf("CanTransition(%s, %s) = %v, want %v",
					tt.from, tt.to, result, tt.expected)
			}
		})
	}
}

func TestRideStateMachine_ValidateTransition(t *testing.T) {
	sm := &RideStateMachine{}

	t.Run("Valid transition returns no error", func(t *testing.T) {
		err := sm.ValidateTransition(core.RideStatusRequested, core.RideStatusMatched)
		if err != nil {
			t.Errorf("Expected no error for valid transition, got: %v", err)
		}
	})

	t.Run("Invalid transition returns error", func(t *testing.T) {
		err := sm.ValidateTransition(core.RideStatusRequested, core.RideStatusCompleted)
		if err == nil {
			t.Error("Expected error for invalid transition, got nil")
		}
	})

	t.Run("Same state transition is idempotent", func(t *testing.T) {
		err := sm.ValidateTransition(core.RideStatusMatched, core.RideStatusMatched)
		if err != nil {
			t.Errorf("Expected no error for idempotent transition, got: %v", err)
		}
	})
}

func TestRideStateMachine_ValidateTransitionWithDriver(t *testing.T) {
	sm := &RideStateMachine{}
	driverID := uuid.New()
	nilDriver := (*uuid.UUID)(nil)
	zeroDriver := uuid.UUID{}

	tests := []struct {
		name      string
		from      core.RideStatus
		to        core.RideStatus
		driverID  *uuid.UUID
		wantError bool
	}{
		{
			name:      "MATCHED requires driver",
			from:      core.RideStatusRequested,
			to:        core.RideStatusMatched,
			driverID:  &driverID,
			wantError: false,
		},
		{
			name:      "MATCHED without driver fails",
			from:      core.RideStatusRequested,
			to:        core.RideStatusMatched,
			driverID:  nilDriver,
			wantError: true,
		},
		{
			name:      "MATCHED with zero driver fails",
			from:      core.RideStatusRequested,
			to:        core.RideStatusMatched,
			driverID:  &zeroDriver,
			wantError: true,
		},
		{
			name:      "EN_ROUTE requires driver",
			from:      core.RideStatusMatched,
			to:        core.RideStatusEnRoute,
			driverID:  &driverID,
			wantError: false,
		},
		{
			name:      "EN_ROUTE without driver fails",
			from:      core.RideStatusMatched,
			to:        core.RideStatusEnRoute,
			driverID:  nilDriver,
			wantError: true,
		},
		{
			name:      "CANCELLED doesn't require driver",
			from:      core.RideStatusRequested,
			to:        core.RideStatusCancelled,
			driverID:  nilDriver,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sm.ValidateTransitionWithDriver(tt.from, tt.to, tt.driverID)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateTransitionWithDriver() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestRideStateMachine_GetValidNextStates(t *testing.T) {
	sm := &RideStateMachine{}

	tests := []struct {
		current  core.RideStatus
		expected []core.RideStatus
	}{
		{
			current:  core.RideStatusRequested,
			expected: []core.RideStatus{core.RideStatusMatched, core.RideStatusCancelled},
		},
		{
			current:  core.RideStatusMatched,
			expected: []core.RideStatus{core.RideStatusEnRoute, core.RideStatusCancelled},
		},
		{
			current:  core.RideStatusEnRoute,
			expected: []core.RideStatus{core.RideStatusArrived, core.RideStatusCancelled},
		},
		{
			current:  core.RideStatusArrived,
			expected: []core.RideStatus{core.RideStatusInProgress, core.RideStatusCancelled},
		},
		{
			current:  core.RideStatusInProgress,
			expected: []core.RideStatus{core.RideStatusCompleted, core.RideStatusCancelled},
		},
		{
			current:  core.RideStatusCompleted,
			expected: []core.RideStatus{},
		},
		{
			current:  core.RideStatusCancelled,
			expected: []core.RideStatus{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.current.String(), func(t *testing.T) {
			result := sm.GetValidNextStates(tt.current)
			if len(result) != len(tt.expected) {
				t.Errorf("GetValidNextStates(%s) returned %d states, want %d",
					tt.current, len(result), len(tt.expected))
				return
			}

			for i, state := range result {
				if state != tt.expected[i] {
					t.Errorf("GetValidNextStates(%s)[%d] = %s, want %s",
						tt.current, i, state, tt.expected[i])
				}
			}
		})
	}
}

func TestRideStateMachine_IsTerminalState(t *testing.T) {
	sm := &RideStateMachine{}

	tests := []struct {
		state    core.RideStatus
		expected bool
	}{
		{core.RideStatusRequested, false},
		{core.RideStatusMatched, false},
		{core.RideStatusEnRoute, false},
		{core.RideStatusArrived, false},
		{core.RideStatusInProgress, false},
		{core.RideStatusCompleted, true},
		{core.RideStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.state.String(), func(t *testing.T) {
			result := sm.IsTerminalState(tt.state)
			if result != tt.expected {
				t.Errorf("IsTerminalState(%s) = %v, want %v",
					tt.state, result, tt.expected)
			}
		})
	}
}

func TestParseRideStatus(t *testing.T) {
	tests := []struct {
		input    string
		expected core.RideStatus
		wantErr  bool
	}{
		{"REQUESTED", core.RideStatusRequested, false},
		{"MATCHED", core.RideStatusMatched, false},
		{"EN_ROUTE", core.RideStatusEnRoute, false},
		{"ARRIVED", core.RideStatusArrived, false},
		{"IN_PROGRESS", core.RideStatusInProgress, false},
		{"COMPLETED", core.RideStatusCompleted, false},
		{"CANCELLED", core.RideStatusCancelled, false},
		{"INVALID", 0, true},
		{"", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseRideStatus(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRideStatus(%s) error = %v, wantErr %v",
					tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("ParseRideStatus(%s) = %v, want %v",
					tt.input, result, tt.expected)
			}
		})
	}
}
