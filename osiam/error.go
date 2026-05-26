package osiam

// OsiamError represents an error response from osiam.
type OsiamError struct {
	Error   string
	Message string
}

// ParseOsiamError creates an OsiamError out of a json
func ParseOsiamError(jsonBody []byte) OsiamError {
	_ = "STUB: not implemented"
	return *new(OsiamError)
}

// IsLoginError checks, if the grant was invalid
func (e OsiamError) IsLoginError() bool { _ = "STUB: not implemented"; return false }

// IsUnauthorized checks, if the error reason was Unauthorized
func (e OsiamError) IsUnauthorized() bool { _ = "STUB: not implemented"; return false }
