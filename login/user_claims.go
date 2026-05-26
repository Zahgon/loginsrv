package login

import (
	"github.com/dgrijalva/jwt-go"
	"github.com/tarent/loginsrv/model"
)

type customClaims map[string]interface{}

func (custom customClaims) Valid() error { _ = "STUB: not implemented"; return nil }

func (custom customClaims) merge(values map[string]interface{}) { _ = "STUB: not implemented"; return }

type UserClaims interface {
	Claims(userInfo model.UserInfo) (jwt.Claims, error)
}

func NewUserClaims(config *Config) (UserClaims, error) {
	_ = "STUB: not implemented"
	return *new(UserClaims), nil
}
