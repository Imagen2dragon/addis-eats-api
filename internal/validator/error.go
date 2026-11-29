package validator

import "fmt"

// Error carries field-level validation failures across domain and HTTP layers without importing net/http.
type Error struct {
	Fields map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("validation failed on %d field(s)", len(e.Fields))
}
