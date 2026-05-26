package login

import (
	"github.com/tarent/loginsrv/model"
)

// SimpleProviderName const with the providers name
const SimpleProviderName = "simple"

func init() {
	RegisterProvider(
		&ProviderDescription{
			Name:     SimpleProviderName,
			HelpText: "Simple login backend opts: user1=password,user2=password,..",
		},
		SimpleBackendFactory)
}

// SimpleBackendFactory returns a new configured SimpleBackend
func SimpleBackendFactory(config map[string]string) (Backend, error) {
	_ = "STUB: not implemented"
	return *new(Backend), nil
}

// SimpleBackend working on a map of username password pairs
type SimpleBackend struct {
	userPassword map[string]string
}

// NewSimpleBackend creates a new SIMPLE Backend and verifies the parameters.
func NewSimpleBackend(userPassword map[string]string) *SimpleBackend {
	_ = "STUB: not implemented"
	return nil
}

// Authenticate the user
func (sb *SimpleBackend) Authenticate(username, password string) (bool, model.UserInfo, error) {
	_ = "STUB: not implemented"
	return false, *new(model.UserInfo), nil
}
