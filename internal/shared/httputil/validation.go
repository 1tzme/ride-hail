package httputil

import "net/http"

// Validator interface for request validation
type Validator interface {
	Validate() error
}

// DecodeAndValidate reads JSON and validates in one step
func DecodeAndValidate(r *http.Request, v Validator) error {
	if err := DecodeJSONBody(r, v); err != nil {
		return err
	}
	return v.Validate()
}

// DecodeValidateAndRespond handles the common pattern of decode, validate, and error response
// Returns true if successful, false if error (and writes error response)
func DecodeValidateAndRespond(w http.ResponseWriter, r *http.Request, v Validator) bool {
	if err := DecodeJSONBody(r, v); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return false
	}
	if err := v.Validate(); err != nil {
		WriteValidationError(w, err)
		return false
	}
	return true
}
