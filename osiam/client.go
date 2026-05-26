package osiam

// Client is a wrapper for the osiam API.
type Client struct {
	Endpoint     string
	ClientID     string
	ClientSecret string
}

// NewClient for the osiam API.
func NewClient(endpoint string, clientID string, clientSecret string) *Client {
	_ = "STUB: not implemented"
	return nil
}

// GetTokenByPassword does an Osiam authorisation by Resource Owner Password Credentials Grant.
// If no scopes are supplied, the default scope is 'me'.
func (c *Client) GetTokenByPassword(username, password string, scopes ...string) (authenticated bool, token *Token, err error) {
	_ = "STUB: not implemented"
	return false, nil, nil
}

// wrong user credentials

// wrong user credentials

func isJSON(contentType string) bool { _ = "STUB: not implemented"; return false }
