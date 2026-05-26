package osiam

import (
	"github.com/tarent/loginsrv/model"
)

// Backend is the osiam authentication backend.
type Backend struct {
	client *Client
}

// NewBackend creates a new OSIAM Backend and verifies the parameters.
func NewBackend(endpoint, clientID, clientSecret string) (*Backend, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Authenticate the user
func (b *Backend) Authenticate(username, password string) (bool, model.UserInfo, error) {
	_ = "STUB: not implemented"
	return false, *new(model.UserInfo), nil
}
