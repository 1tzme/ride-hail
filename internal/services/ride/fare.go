package ride

import "ride-hail/internal/shared/core"

type FareRate struct {
	BaseFare      float64 // Base fare in tenge (₸)
	RatePerKm     float64 // Rate per kilometer
	RatePerMinute float64 // Rate per minute
}

var Rates = map[core.VehicleType]FareRate{
	core.VehicleTypeEconomy: {500, 100, 50},
	core.VehicleTypePremium: {800, 120, 60},
	core.VehicleTypeXL:      {1000, 150, 75},
}

func EstimateFare(vehicleType core.VehicleType, km float64) float64 {
	estimatedDurationMinutes := (km / 30) * 60.0
	return CalculateFare(vehicleType, km, int(estimatedDurationMinutes))
}

func CalculateFare(rideType core.VehicleType, km float64, minutes int) float64 {
	rate := Rates[rideType]
	return rate.BaseFare +
		(km * rate.RatePerKm) +
		(float64(minutes) * rate.RatePerMinute)
}
