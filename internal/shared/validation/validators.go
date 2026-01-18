package validation

import "fmt"

// ValidateCoordinates checks if latitude and longitude are within valid ranges
func ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}
	if lng < -180 || lng > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}
	return nil
}

// ValidateLatitude checks if latitude is valid
func ValidateLatitude(lat float64) error {
	if lat < -90 || lat > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}
	return nil
}

// ValidateLongitude checks if longitude is valid
func ValidateLongitude(lng float64) error {
	if lng < -180 || lng > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}
	return nil
}

// ValidateRequired checks if a string field is not empty
func ValidateRequired(fieldName, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", fieldName)
	}
	return nil
}

// ValidateMaxLength checks if a string doesn't exceed max length
func ValidateMaxLength(fieldName, value string, maxLen int) error {
	if len(value) > maxLen {
		return fmt.Errorf("%s too long (max %d characters)", fieldName, maxLen)
	}
	return nil
}

// ValidatePositive checks if a number is positive
func ValidatePositive(fieldName string, value float64) error {
	if value < 0 {
		return fmt.Errorf("%s cannot be negative", fieldName)
	}
	return nil
}

// ValidatePositiveInt checks if an integer is positive
func ValidatePositiveInt(fieldName string, value int) error {
	if value < 0 {
		return fmt.Errorf("%s cannot be negative", fieldName)
	}
	return nil
}

// ValidateRange checks if a number is within a range
func ValidateRange(fieldName string, value, min, max float64) error {
	if value < min || value > max {
		return fmt.Errorf("%s must be between %.2f and %.2f", fieldName, min, max)
	}
	return nil
}

// ValidateOneOf checks if a value is in allowed list
func ValidateOneOf(fieldName, value string, allowed []string) error {
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return fmt.Errorf("invalid %s: must be one of %v", fieldName, allowed)
}
