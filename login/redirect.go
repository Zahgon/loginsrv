package login

import (
	"net/http"
	"net/url"
)

func (h *Handler) setRedirectCookie(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) deleteRedirectCookie(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) allowRedirect(r *http.Request) bool { _ = "STUB: not implemented"; return false }

func (h *Handler) redirectURL(r *http.Request, w http.ResponseWriter) string {
	_ = "STUB: not implemented"
	return ""
}

func (h *Handler) getRedirectTarget(r *http.Request) (*url.URL, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// try reading parameter as it might be a POST request and so not have set the cookie yet

func (h *Handler) isRedirectDomainWhitelisted(r *http.Request, host string) bool {
	_ = "STUB: not implemented"
	return false
}
