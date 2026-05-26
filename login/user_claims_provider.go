package login

import (
	"net/http"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/tarent/loginsrv/model"
)

type userClaimsProvider struct {
	url        string
	auth       string
	httpClient http.Client
}

func newUserClaimsProvider(url, auth string, timeout time.Duration) (*userClaimsProvider, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (provider *userClaimsProvider) Claims(userInfo model.UserInfo) (jwt.Claims, error) {
	_ = "STUB: not implemented"
	return *new(jwt.Claims), nil
}

func (provider *userClaimsProvider) buildURL(userInfo model.UserInfo) string {
	_ = "STUB: not implemented"
	// error can be ignored, it was already checked in validateURL
	return ""
}

func mergeClaims(userInfo model.UserInfo, remoteClaims map[string]interface{}) customClaims {
	_ = "STUB: not implemented"
	return *new(customClaims)
}

func validateURL(s string) error { _ = "STUB: not implemented"; return nil }
