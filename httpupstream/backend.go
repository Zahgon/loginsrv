package httpupstream

import (
	"net/url"
	"time"

	"github.com/tarent/loginsrv/login"
	"github.com/tarent/loginsrv/model"
)

// ProviderName const
const ProviderName = "httpupstream"

const defaultTimeout = time.Minute

func init() {
	login.RegisterProvider(
		&login.ProviderDescription{
			Name:     ProviderName,
			HelpText: "Httpupstream login backend opts: upstream=...,skipverify=...,timeout=...",
		},
		BackendFactory)
}

// BackendFactory creates a httpupstream backend
func BackendFactory(config map[string]string) (login.Backend, error) {
	_ = "STUB: not implemented"
	return *new(login.Backend), nil
}

// Backend is a httpupstream based authentication backend.
type Backend struct {
	auth *Auth
}

// NewBackend creates a new Backend and verifies the parameters.
func NewBackend(upstream *url.URL, timeout time.Duration, skipverify bool) (*Backend, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Authenticate the user
func (sb *Backend) Authenticate(username, password string) (bool, model.UserInfo, error) {
	_ = "STUB: not implemented"
	return false, *new(model.UserInfo), nil
}
