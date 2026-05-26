package login

// Provider is a factory method for creation of login backends.
type Provider func(config map[string]string) (Backend, error)

var provider = map[string]Provider{}
var providerDescription = map[string]*ProviderDescription{}

// RegisterProvider registers a factory method by the provider name.
func RegisterProvider(desc *ProviderDescription, factoryMethod Provider) {
	_ = "STUB: not implemented"
	return
}

// GetProvider returns a registered provider by its name.
// The bool return parameter indicated, if there was such a provider.
func GetProvider(providerName string) (Provider, bool) {
	_ = "STUB: not implemented"
	return *new(Provider), false
}

// GetProviderDescription returns the metainfo for a provider
func GetProviderDescription(providerName string) (*ProviderDescription, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// ProviderList returns the names of all registered provider
func ProviderList() []string { _ = "STUB: not implemented"; return nil }
