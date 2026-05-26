package htpasswd

import (
	"sync"
	"time"
)

// File is a struct to serve an individual modTime
type File struct {
	name string
	// Used in func reloadIfChanged to reload htpasswd file if it changed
	modTime time.Time
}

// Auth is the htpassword authenticater
type Auth struct {
	filenames  []File
	userHash   map[string]string
	muUserHash sync.RWMutex
}

// NewAuth creates an htpassword authenticater
func NewAuth(filenames []string) (*Auth, error) { _ = "STUB: not implemented"; return nil, nil }

func (a *Auth) parse() error { _ = "STUB: not implemented"; return nil }

// Authenticate the user
func (a *Auth) Authenticate(username, password string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// Reload htpasswd file if it changed during current run
func reloadIfChanged(a *Auth) { _ = "STUB: not implemented"; return }

//On error, retain current file

func compareSha(hashedPassword, password []byte) bool { _ = "STUB: not implemented"; return false }

func compareMD5(hashedPassword, password []byte) bool { _ = "STUB: not implemented"; return false }
