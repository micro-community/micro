package errors

import "encoding/json"

// Error implements error by JSON encoding the structured error.
func (e *Error) Error() string {
	b, _ := json.Marshal(e)
	return string(b)
}

// Is compares status codes and any nonempty Reason/Domain on the target.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && e != nil && other != nil && e.Code != 0 && e.Code == other.Code &&
		(other.Reason == "" || e.Reason == other.Reason) && (other.Domain == "" || e.Domain == other.Domain)
}

// Append adds structured errors to the multi-error.
func (e *MultiError) Append(err ...*Error) {
	e.Errors = append(e.Errors, err...)
}

// HasErrors reports whether the multi-error contains any errors.
func (e *MultiError) HasErrors() bool { return len(e.Errors) > 0 }

// Error implements error by JSON encoding all structured errors.
func (e *MultiError) Error() string {
	b, _ := json.Marshal(e)
	return string(b)
}
