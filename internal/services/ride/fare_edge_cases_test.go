package ride

import (
	"math"
	"testing"
)

// TestCalculateFare_ZeroDurationNonZeroDistance tests distance > 0 but duration = 0
func TestCalculateFare_ZeroDurationNonZeroDistance(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 10 km, 0 minutes - should charge base fare + distance
	// Expected: 500 + (10 * 100) + (0 * 50) = 1500
	fare, err := fc.CalculateFare("ECONOMY", 10.0, 0.0, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}
	if fare != 1500.0 {
		t.Errorf("Expected fare 1500, got %.2f", fare)
	}
	t.Logf("✓ PASS: Zero duration with distance > 0 correctly calculated: %.2f", fare)
}

// TestCalculateFare_ZeroDistanceZeroDuration tests both distance and duration = 0
func TestCalculateFare_ZeroDistanceZeroDuration(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 0 km, 0 minutes - should only charge base fare
	// Expected: 500 + 0 + 0 = 500
	fare, err := fc.CalculateFare("ECONOMY", 0.0, 0.0, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}
	if fare != 500.0 {
		t.Errorf("Expected fare 500 (base fare only), got %.2f", fare)
	}
	t.Logf("✓ PASS: Zero distance and duration returns base fare: %.2f", fare)
}

// TestCalculateFare_NegativeDistance tests rejection or handling of negative distance
func TestCalculateFare_NegativeDistance(t *testing.T) {
	fc := NewFareCalculator()

	// Test: -10 km, 20 minutes
	// Current implementation doesn't validate, but should it?
	fare, err := fc.CalculateFare("ECONOMY", -10.0, 20.0, 1.0)
	if err != nil {
		t.Logf("✓ PASS: Negative distance correctly rejected: %v", err)
		return
	}

	// If no error, check if it produces invalid fare
	// Expected: 500 + (-10 * 100) + (20 * 50) = 500 - 1000 + 1000 = 500
	t.Logf("⚠️  WARNING: Negative distance not rejected. Calculated fare: %.2f", fare)
	
	// This is likely a bug - negative distances should be rejected or treated as zero
	if fare < 500.0 {
		t.Errorf("❌ FAIL: Negative distance produced fare below base fare: %.2f", fare)
	}
}

// TestCalculateFare_NegativeDuration tests rejection or handling of negative duration
func TestCalculateFare_NegativeDuration(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 10 km, -20 minutes
	fare, err := fc.CalculateFare("ECONOMY", 10.0, -20.0, 1.0)
	if err != nil {
		t.Logf("✓ PASS: Negative duration correctly rejected: %v", err)
		return
	}

	// If no error, check if it produces invalid fare
	// Expected: 500 + (10 * 100) + (-20 * 50) = 500 + 1000 - 1000 = 500
	t.Logf("⚠️  WARNING: Negative duration not rejected. Calculated fare: %.2f", fare)
	
	if fare < 500.0 {
		t.Errorf("❌ FAIL: Negative duration produced fare below base fare: %.2f", fare)
	}
}

// TestCalculateFare_NegativeSurge tests negative surge multiplier handling
func TestCalculateFare_NegativeSurge(t *testing.T) {
	fc := NewFareCalculator()

	// Test: Normal ride with negative surge (-1.5x)
	// Current implementation treats surge < 1.0 as 1.0
	fare, err := fc.CalculateFare("ECONOMY", 10.0, 20.0, -1.5)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	// Should be treated as 1.0 surge (no surge)
	expectedFare := 2500.0 // base calculation without surge
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f (surge treated as 1.0), got %.2f", expectedFare, fare)
	} else {
		t.Logf("✓ PASS: Negative surge correctly treated as 1.0: %.2f", fare)
	}
}

// TestCalculateFare_ExtremelyLargeDistance tests potential overflow with large distance
func TestCalculateFare_ExtremelyLargeDistance(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 1 million km (unrealistic but tests overflow)
	fare, err := fc.CalculateFare("ECONOMY", 1000000.0, 10.0, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	// Expected: 500 + (1000000 * 100) + (10 * 50) = 100,000,500 + 500 = 100,001,000
	expectedFare := 100001000.0
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f, got %.2f", expectedFare, fare)
	}

	// Check if fare is still valid (not Inf or NaN)
	if math.IsInf(fare, 0) {
		t.Errorf("❌ FAIL: Fare is infinity - overflow detected")
	}
	if math.IsNaN(fare) {
		t.Errorf("❌ FAIL: Fare is NaN - calculation error")
	}
	
	if fare == expectedFare {
		t.Logf("✓ PASS: Large distance handled correctly: %.2f", fare)
	}
}

// TestCalculateFare_ExtremelyLargeDuration tests potential overflow with large duration
func TestCalculateFare_ExtremelyLargeDuration(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 10 km, 1 million minutes (~694 days)
	fare, err := fc.CalculateFare("ECONOMY", 10.0, 1000000.0, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	// Expected: 500 + (10 * 100) + (1000000 * 50) = 500 + 1000 + 50,000,000 = 50,001,500
	expectedFare := 50001500.0
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f, got %.2f", expectedFare, fare)
	}

	// Check for overflow
	if math.IsInf(fare, 0) || math.IsNaN(fare) {
		t.Errorf("❌ FAIL: Fare overflow detected (Inf or NaN)")
	} else {
		t.Logf("✓ PASS: Large duration handled correctly: %.2f", fare)
	}
}

// TestCalculateFare_ExtremeSurgeMultiplier tests extremely high surge
func TestCalculateFare_ExtremeSurgeMultiplier(t *testing.T) {
	fc := NewFareCalculator()

	// Test: 10 km, 20 minutes, 1000x surge (disaster scenario)
	// Base: 2500, With surge: 2,500,000
	fare, err := fc.CalculateFare("ECONOMY", 10.0, 20.0, 1000.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	expectedFare := 2500000.0
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f, got %.2f", expectedFare, fare)
	}

	if math.IsInf(fare, 0) || math.IsNaN(fare) {
		t.Errorf("❌ FAIL: Extreme surge caused overflow")
	} else {
		t.Logf("✓ PASS: Extreme surge handled correctly: %.2f", fare)
	}
}

// TestCalculateFare_FinalFareLessThanBaseFare tests if fare can be less than base
func TestCalculateFare_FinalFareLessThanBaseFare(t *testing.T) {
	fc := NewFareCalculator()

	// With current implementation, surge < 1.0 is treated as 1.0
	// So final fare should never be less than base fare for valid inputs
	
	// Test with zero distance and duration
	fare, err := fc.CalculateFare("ECONOMY", 0.0, 0.0, 0.5) // surge 0.5 treated as 1.0
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	baseFare := 500.0
	if fare < baseFare {
		t.Errorf("❌ FAIL: Final fare (%.2f) is less than base fare (%.2f)", fare, baseFare)
	} else if fare == baseFare {
		t.Logf("✓ PASS: Minimum fare equals base fare: %.2f", fare)
	} else {
		t.Logf("✓ PASS: Fare (%.2f) >= base fare (%.2f)", fare, baseFare)
	}
}

// TestCalculateFare_RoundingAccumulation tests rounding error accumulation
func TestCalculateFare_RoundingAccumulation(t *testing.T) {
	fc := NewFareCalculator()

	tests := []struct {
		name     string
		distance float64
		duration float64
		surge    float64
		expected float64
		note     string
	}{
		{
			name:     "Small fractional values",
			distance: 0.333,
			duration: 0.666,
			surge:    1.0,
			// 500 + (0.333 * 100) + (0.666 * 50) = 500 + 33.3 + 33.3 = 566.6 → 570
			expected: 570.0,
			note:     "Rounds 566.6 to 570",
		},
		{
			name:     "Repeating decimal",
			distance: 1.0 / 3.0, // 0.333...
			duration: 2.0 / 3.0, // 0.666...
			surge:    1.0,
			// 500 + (0.3333... * 100) + (0.6666... * 50) = 500 + 33.333... + 33.333... = 566.666... → 570
			expected: 570.0,
			note:     "Repeating decimals handled",
		},
		{
			name:     "Multiple precision digits",
			distance: 12.345678,
			duration: 23.456789,
			surge:    1.234567,
			// 500 + (12.345678 * 100) + (23.456789 * 50) = 500 + 1234.5678 + 1172.8395 = 2907.4073
			// With surge: 2907.4073 * 1.234567 = 3589.444...
			// Round to nearest 10: 3590
			expected: 3590.0,
			note:     "High precision handled",
		},
		{
			name:     "Rounding boundary at 5",
			distance: 1.0,
			duration: 2.45,
			surge:    1.0,
			// 500 + 100 + 122.5 = 722.5 → 720
			expected: 720.0,
			note:     "722.5 rounds to 720 (banker's rounding or floor)",
		},
		{
			name:     "Rounding boundary above 5",
			distance: 1.0,
			duration: 2.52,
			surge:    1.0,
			// 500 + 100 + 126 = 726 → 730
			expected: 730.0,
			note:     "726 rounds to 730",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fare, err := fc.CalculateFare("ECONOMY", tt.distance, tt.duration, tt.surge)
			if err != nil {
				t.Fatalf("CalculateFare failed: %v", err)
			}

			if fare != tt.expected {
				t.Errorf("Expected fare %.2f, got %.2f (%s)", tt.expected, fare, tt.note)
			} else {
				t.Logf("✓ PASS: %s - fare %.2f", tt.note, fare)
			}
		})
	}
}

// TestEstimateFare_ZeroDistance tests estimation with zero distance
func TestEstimateFare_ZeroDistance(t *testing.T) {
	fc := NewFareCalculator()

	// Zero distance should result in zero estimated duration
	// Expected: 500 + 0 + 0 = 500
	fare, err := fc.EstimateFare("ECONOMY", 0.0, 1.0)
	if err != nil {
		t.Fatalf("EstimateFare failed: %v", err)
	}

	if fare != 500.0 {
		t.Errorf("Expected estimated fare 500 (base only), got %.2f", fare)
	} else {
		t.Logf("✓ PASS: Zero distance estimate returns base fare: %.2f", fare)
	}
}

// TestEstimateFare_NegativeDistance tests estimation with negative distance
func TestEstimateFare_NegativeDistance(t *testing.T) {
	fc := NewFareCalculator()

	fare, err := fc.EstimateFare("ECONOMY", -10.0, 1.0)
	if err != nil {
		t.Logf("✓ PASS: Negative distance correctly rejected: %v", err)
		return
	}

	// If not rejected, should produce some fare
	t.Logf("⚠️  WARNING: Negative distance not rejected in EstimateFare. Fare: %.2f", fare)
	
	// With negative distance, estimated duration would be negative too
	// This should ideally be validated
}

// TestCalculateFare_MaxFloat64Values tests behavior at float64 limits
func TestCalculateFare_MaxFloat64Values(t *testing.T) {
	fc := NewFareCalculator()

	// Test with very large but valid float64 values
	hugeDistance := 1e10 // 10 billion km
	fare, err := fc.CalculateFare("ECONOMY", hugeDistance, 10.0, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	// Check for overflow
	if math.IsInf(fare, 0) {
		t.Error("❌ FAIL: Fare is infinity - overflow at float64 limits")
	} else if math.IsNaN(fare) {
		t.Error("❌ FAIL: Fare is NaN - calculation error")
	} else {
		t.Logf("✓ PASS: Extreme float64 values handled: %.2e", fare)
	}
}

// TestCalculateFare_VerySmallValues tests precision with tiny values
func TestCalculateFare_VerySmallValues(t *testing.T) {
	fc := NewFareCalculator()

	// Test with very small distances and durations
	fare, err := fc.CalculateFare("ECONOMY", 0.001, 0.001, 1.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	// Expected: 500 + (0.001 * 100) + (0.001 * 50) = 500.15 → 500
	expectedFare := 500.0
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f, got %.2f", expectedFare, fare)
	} else {
		t.Logf("✓ PASS: Very small values handled correctly: %.2f", fare)
	}
}

// TestCalculateFare_AllVehicleTypesEdgeCases tests edge cases for all vehicle types
func TestCalculateFare_AllVehicleTypesEdgeCases(t *testing.T) {
	fc := NewFareCalculator()

	vehicleTypes := []string{"ECONOMY", "PREMIUM", "XL"}
	
	for _, vt := range vehicleTypes {
		t.Run(vt+" zero values", func(t *testing.T) {
			fare, err := fc.CalculateFare(vt, 0.0, 0.0, 1.0)
			if err != nil {
				t.Fatalf("CalculateFare failed for %s: %v", vt, err)
			}
			
			// Should equal base fare for this vehicle type
			rate, _ := fc.GetRate(vt)
			if fare != rate.BaseFare {
				t.Errorf("Expected base fare %.2f for %s, got %.2f", rate.BaseFare, vt, fare)
			} else {
				t.Logf("✓ PASS: %s base fare with zero values: %.2f", vt, fare)
			}
		})
	}
}

// TestCalculateFare_SurgeZero tests surge = 0 handling
func TestCalculateFare_SurgeZero(t *testing.T) {
	fc := NewFareCalculator()

	// Surge = 0 should be treated as 1.0
	fare, err := fc.CalculateFare("ECONOMY", 10.0, 20.0, 0.0)
	if err != nil {
		t.Fatalf("CalculateFare failed: %v", err)
	}

	expectedFare := 2500.0 // No surge applied
	if fare != expectedFare {
		t.Errorf("Expected fare %.2f (surge=0 treated as 1.0), got %.2f", expectedFare, fare)
	} else {
		t.Logf("✓ PASS: Surge=0 correctly treated as 1.0: %.2f", fare)
	}
}
