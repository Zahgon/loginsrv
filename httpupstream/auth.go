package httpupstream

import (
	"net/url"
	"time"
)

// Auth is the httpupstream authenticater
type Auth struct {
	upstream   *url.URL
	skipverify bool
	timeout    time.Duration
}

// NewAuth creates an httpupstream authenticater
func NewAuth(upstream *url.URL, timeout time.Duration, skipverify bool) (*Auth, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Authenticate the user
func (a *Auth) Authenticate(username, password string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
