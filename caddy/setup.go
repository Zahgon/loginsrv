package caddy

import (
	"github.com/caddyserver/caddy"
	"github.com/tarent/loginsrv/login"

	// Import all backends, packaged with the caddy plugin
	_ "github.com/tarent/loginsrv/htpasswd"
	_ "github.com/tarent/loginsrv/httpupstream"
	_ "github.com/tarent/loginsrv/oauth2"
	_ "github.com/tarent/loginsrv/osiam"
)

func init() {
	caddy.RegisterPlugin("login", caddy.Plugin{
		ServerType: "http",
		Action:     setup,
	})
}

// setup configures a new loginsrv instance.
func setup(c *caddy.Controller) error { _ = "STUB: not implemented"; return nil }

func parseConfig(c *caddy.Controller) (*login.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// caddy prefers '_' in parameter names,
// so we map them to the '-' from the command line flags
// the replacement supports both, for backwards compatibility

// populate the secret to caddy.jwt,
// but do not change a environment variable, which somebody has set it.
