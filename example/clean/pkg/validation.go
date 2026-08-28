package calculator

import "errors"

// Validate performs basic validation for CalculateRequest.
func (x *CalculateRequest) Validate() error {
	if x == nil {
		return errors.New("request is required")
	}
	// TODO: add field-level validation.
	return nil
}
