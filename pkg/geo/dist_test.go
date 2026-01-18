package geo

import (
	"math"
	"testing"
)

func TestDistance(t *testing.T) {
	tests := []struct {
		name     string
		lat1     float64
		lng1     float64
		lat2     float64
		lng2     float64
		expected float64
		delta    float64
	}{
		{
			name:     "Almaty Central Park to Kok-Tobe Hill",
			lat1:     43.238949,
			lng1:     76.889709,
			lat2:     43.222015,
			lng2:     76.851511,
			expected: 3.6, // Approximately 3.6 km
			delta:    0.5, // Allow 500m margin
		},
		{
			name:     "Same location",
			lat1:     43.238949,
			lng1:     76.889709,
			lat2:     43.238949,
			lng2:     76.889709,
			expected: 0.0,
			delta:    0.001,
		},
		{
			name:     "Short distance (100m)",
			lat1:     43.238949,
			lng1:     76.889709,
			lat2:     43.239849,
			lng2:     76.890509,
			expected: 0.1,
			delta:    0.05,
		},
		{
			name:     "Long distance (Almaty to London)",
			lat1:     43.238949,
			lng1:     76.889709,
			lat2:     51.5074,
			lng2:     -0.1278,
			expected: 5600.0, // Approximately 5600 km
			delta:    100.0,
		},
		{
			name:     "Across equator",
			lat1:     10.0,
			lng1:     0.0,
			lat2:     -10.0,
			lng2:     0.0,
			expected: 2222.0, // Approximately 2222 km
			delta:    50.0,
		},
		{
			name:     "Across international date line",
			lat1:     0.0,
			lng1:     179.0,
			lat2:     0.0,
			lng2:     -179.0,
			expected: 222.0, // Approximately 222 km
			delta:    50.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distance := Distance(tt.lat1, tt.lng1, tt.lat2, tt.lng2)

			if math.Abs(distance-tt.expected) > tt.delta {
				t.Errorf("Distance() = %.2f km, expected %.2f ± %.2f km",
					distance, tt.expected, tt.delta)
			}
		})
	}
}

func TestDistance_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		lat1 float64
		lng1 float64
		lat2 float64
		lng2 float64
	}{
		{
			name: "North Pole to South Pole",
			lat1: 90.0,
			lng1: 0.0,
			lat2: -90.0,
			lng2: 0.0,
		},
		{
			name: "Maximum longitude difference",
			lat1: 0.0,
			lng1: -180.0,
			lat2: 0.0,
			lng2: 180.0,
		},
		{
			name: "Minimum valid coordinates",
			lat1: -90.0,
			lng1: -180.0,
			lat2: -89.9,
			lng2: -179.9,
		},
		{
			name: "Maximum valid coordinates",
			lat1: 90.0,
			lng1: 180.0,
			lat2: 89.9,
			lng2: 179.9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distance := Distance(tt.lat1, tt.lng1, tt.lat2, tt.lng2)

			// Just verify it doesn't panic and returns a non-negative distance
			if distance < 0 {
				t.Errorf("Distance() returned negative distance: %.2f", distance)
			}

			if math.IsNaN(distance) || math.IsInf(distance, 0) {
				t.Errorf("Distance() returned invalid value: %.2f", distance)
			}
		})
	}
}

func TestDistance_Symmetry(t *testing.T) {
	// Distance from A to B should equal distance from B to A
	lat1, lng1 := 43.238949, 76.889709
	lat2, lng2 := 43.222015, 76.851511

	distAB := Distance(lat1, lng1, lat2, lng2)
	distBA := Distance(lat2, lng2, lat1, lng1)

	if math.Abs(distAB-distBA) > 0.001 {
		t.Errorf("Distance not symmetric: A->B = %.6f, B->A = %.6f", distAB, distBA)
	}
}

func BenchmarkDistance(b *testing.B) {
	lat1, lng1 := 43.238949, 76.889709
	lat2, lng2 := 43.222015, 76.851511

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Distance(lat1, lng1, lat2, lng2)
	}
}
