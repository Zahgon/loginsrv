package login

import (
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/tarent/loginsrv/model"
)

type userFileEntry struct {
	Sub    string                 `yaml:"sub"`
	Origin string                 `yaml:"origin"`
	Email  string                 `yaml:"email"`
	Domain string                 `yaml:"domain"`
	Groups []string               `yaml:"groups"`
	Claims map[string]interface{} `yaml:"claims"`
}

type userClaimsFile struct {
	userFile        string
	userFileEntries []userFileEntry
}

func newUserClaimsFile(file string) (*userClaimsFile, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *userClaimsFile) parseUserFile() error { _ = "STUB: not implemented"; return nil }

// Claims returns a map of the token claims for a user.
func (c *userClaimsFile) Claims(userInfo model.UserInfo) (jwt.Claims, error) {
	_ = "STUB: not implemented"
	return *new(jwt.Claims), nil
}

func match(userInfo model.UserInfo, entry userFileEntry) bool {
	_ = "STUB: not implemented"
	return false
}
