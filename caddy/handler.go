package caddy

import (
	"net/http"

	"github.com/caddyserver/caddy/caddyhttp/httpserver"
	"github.com/tarent/loginsrv/login"
)

// CaddyHandler is the loginsrv handler wrapper for caddy
type CaddyHandler struct {
	next         httpserver.Handler
	config       *login.Config
	loginHandler *login.Handler
}

// NewCaddyHandler create the handler
func NewCaddyHandler(next httpserver.Handler, loginHandler *login.Handler, config *login.Config) *CaddyHandler {
	_ = "STUB: not implemented"
	return nil
}

func (h *CaddyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) (int, error) {
	_ = "STUB: not implemented"
	//Fetch jwt token. If valid set a Caddy replacer for {user}
	return 0, nil
}

// let upstream middleware (e.g. fastcgi and cgi) know about authenticated
// user; this replaces the request with a wrapped instance

// Provide username to be used in log by replacer
