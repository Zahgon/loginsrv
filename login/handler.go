package login

import (
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/tarent/loginsrv/model"
	"github.com/tarent/loginsrv/oauth2"
)

const contentTypeHTML = "text/html; charset=utf-8"
const contentTypeJWT = "application/jwt"
const contentTypeJSON = "application/json"
const contentTypePlain = "text/plain"

type userClaimsFunc func(userInfo model.UserInfo) (jwt.Claims, error)

// Handler is the mail login handler.
// It serves the login ressource and does the authentication against the backends or oauth provider.
type Handler struct {
	backends         []Backend
	oauth            oauthManager
	config           *Config
	signingMethod    jwt.SigningMethod
	signingKey       interface{}
	signingVerifyKey interface{}
	userClaims       userClaimsFunc
}

// NewHandler creates a login handler based on the supplied configuration.
func NewHandler(config *Config) (*Handler, error) { _ = "STUB: not implemented"; return nil, nil }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) handleOauth(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// the oauth flow started

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// ignore error of encoding

// No token found or credentials found, assuming new authentication

func (h *Handler) handleAuthentication(w http.ResponseWriter, r *http.Request, username string, password string) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) handleRefresh(w http.ResponseWriter, r *http.Request, userInfo model.UserInfo) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) deleteToken(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

func (h *Handler) respondAuthenticated(w http.ResponseWriter, r *http.Request, userInfo model.UserInfo) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) respondAuthenticatedHTML(w http.ResponseWriter, r *http.Request, token string) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) createToken(userInfo model.UserInfo) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (h *Handler) GetToken(r *http.Request) (userInfo model.UserInfo, valid bool) {
	_ = "STUB: not implemented"
	return *new(model.UserInfo), false
}

func (h *Handler) signingInfo() (signingMethod jwt.SigningMethod, key, verifyKey interface{}, err error) {
	_ = "STUB: not implemented"
	return *new(jwt.SigningMethod), nil, nil, nil
}

func (h *Handler) respondError(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) respondBadRequest(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) respondNotFound(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) respondMaxRefreshesReached(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) respondAuthFailure(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func wantHTML(r *http.Request) bool { _ = "STUB: not implemented"; return false }

func wantJSON(r *http.Request) bool { _ = "STUB: not implemented"; return false }

func getCredentials(r *http.Request) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *Handler) authenticate(username, password string) (bool, model.UserInfo, error) {
	_ = "STUB: not implemented"
	return false, *new(model.UserInfo), nil
}

type oauthManager interface {
	Handle(w http.ResponseWriter, r *http.Request) (
		startedFlow bool,
		authenticated bool,
		userInfo model.UserInfo,
		err error)
	AddConfig(providerName string, opts map[string]string) error
	GetConfigFromRequest(r *http.Request) (oauth2.Config, error)
}
