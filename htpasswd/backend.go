package htpasswd

import (
	"github.com/tarent/loginsrv/login"
	"github.com/tarent/loginsrv/model"
)

// ProviderName const
const ProviderName = "htpasswd"

func init() {
	login.RegisterProvider(
		&login.ProviderDescription{
			Name:     ProviderName,
			HelpText: "Htpasswd login backend opts: files=/path/to/pwdfile,/path/to/additionalfile",
		},
		BackendFactory)
}

// BackendFactory creates a htpasswd backend
func BackendFactory(config map[string]string) (login.Backend, error) {
	_ = "STUB: not implemented"
	return *new(login.Backend), nil
}

// Backend is a htpasswd based authentication backend.
type Backend struct {
	auth *Auth
}

// NewBackend creates a new Backend and verifies the parameters.
func NewBackend(filenames []string) (*Backend, error) { _ = "STUB: not implemented"; return nil, nil }

// Authenticate the user
func (sb *Backend) Authenticate(username, password string) (bool, model.UserInfo, error) {
	_ = "STUB: not implemented"
	return false, *new(model.UserInfo), nil
}
