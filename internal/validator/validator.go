package validator

import (
	"regexp"
	"slices"
)

// Validator collects field-level validation failures.
type Validator struct {
	Errors map[string]string
}

// New initializes a Validator with an allocated error map.
func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid reports whether zero validation errors were recorded.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// AddError records the first error message for field.
func (v *Validator) AddError(field, message string) {
	if _, exists := v.Errors[field]; !exists {
		v.Errors[field] = message
	}
}

// Check records field/message if ok is false.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.AddError(field, message)
	}
}

// Matches reports whether value matches rx.
func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

// In reports whether value appears in list.
func In(value string, list ...string) bool {
	return slices.Contains(list, value)
}

// Unique reports whether all elements in values are distinct.
func Unique(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, val := range values {
		if _, exists := seen[val]; exists {
			return false
		}
		seen[val] = struct{}{}
	}
	return true
}
