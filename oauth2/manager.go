package oauth2

import (
	"net/http"

	"github.com/tarent/loginsrv/model"
)

// Manager has the responsibility to handle the user user requests in an oauth flow.
// It has to pick the right configuration and start the oauth redirecting.
type Manager struct {
	configs      map[string]Config
	startFlow    func(cfg Config, w http.ResponseWriter) error
	authenticate func(cfg Config, r *http.Request) (TokenInfo, error)
}

// NewManager creates a new Manager
func NewManager() *Manager { _ = "STUB: not implemented"; return nil }

// Handle is managing the oauth flow.
// Dependent on the code parameter of the url, the oauth flow is started or
// the call is interpreted as the redirect callback and the token exchange is done.
// Return parameters:
//
//	startedFlow - true, if this was the initial call to start the oauth flow
//	authenticated - if the authentication was successful or not
//	userInfo - the user info from the provider in case of a successful authentication
//	err - an error
func (manager *Manager) Handle(w http.ResponseWriter, r *http.Request) (
	startedFlow bool,
	authenticated bool,
	userInfo model.UserInfo,
	err error) {
	_ = "STUB: not implemented"
	return false, false, *new(model.UserInfo), nil
}

// GetConfigFromRequest returns the oauth configuration matching the current path.
// The configuration name is taken from the last path segment.
func (manager *Manager) GetConfigFromRequest(r *http.Request) (Config, error) {
	_ = "STUB: not implemented"
	return *new(Config), nil
}

func (manager *Manager) getConfigNameFromPath(path string) string {
	_ = "STUB: not implemented"
	return ""
}

// AddConfig for a provider
func (manager *Manager) AddConfig(providerName string, opts map[string]string) error {
	_ = "STUB: not implemented"
	return nil
}

// GetConfigs of the manager
func (manager *Manager) GetConfigs() map[string]Config { _ = "STUB: not implemented"; return nil }

func redirectURIFromRequest(r *http.Request) string { _ = "STUB: not implemented"; return "" }
