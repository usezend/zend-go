package zend

// Error is the typed error returned by every SDK method on failure. It
// implements the error interface; use errors.As to read the fields.
type Error struct {
	// Message is a human-readable description, from the server or the SDK.
	Message string
	// Name categorizes the failure: "api_error", "timeout", "application_error",
	// or a server-provided value such as "validation_error".
	Name string
	// StatusCode is the HTTP status code, or 0 when the error is not from an
	// HTTP response (transport failures, timeouts).
	StatusCode int
	// Code is the provider error code, when available.
	Code string
}

func (e *Error) Error() string { return e.Message }

// Bool returns a pointer to v, for optional *bool request fields.
func Bool(v bool) *bool { return &v }

// String returns a pointer to v, for optional *string request fields.
func String(v string) *string { return &v }

// Int returns a pointer to v, for optional *int request fields.
func Int(v int) *int { return &v }
