package oauth2

import (
	"github.com/tarent/loginsrv/model"
)

// Provider is the description of an oauth provider adapter
type Provider struct {
	// The name to access the provider in the configuration
	Name string

	// The oauth authentication url to redirect to
	AuthURL string

	// The url for token exchange
	TokenURL string

	// Default Scopes is a space separated list of oauth scopes to use for this provider.
	// This list can be overwritten by configuration.
	DefaultScopes string

	// GetUserInfo is a provider specific Implementation
	// for fetching the user information.
	// Possible keys in the returned map are:
	// username, email, name
	GetUserInfo func(token TokenInfo) (u model.UserInfo, rawUserJson string, err error)
}

var provider = map[string]Provider{}

// RegisterProvider an Oauth provider
func RegisterProvider(p Provider) { _ = "STUB: not implemented"; return }

// UnRegisterProvider removes a provider
func UnRegisterProvider(name string) { _ = "STUB: not implemented"; return }

// GetProvider returns a provider
func GetProvider(providerName string) (Provider, bool) {
	_ = "STUB: not implemented"
	return *new(Provider), false
}

// ProviderList returns the names of all registered provider
func ProviderList() []string { _ = "STUB: not implemented"; return nil }
