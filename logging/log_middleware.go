package logging

import (
	"net/http"
)

type LogMiddleware struct {
	Next http.Handler
}

func NewLogMiddleware(next http.Handler) *LogMiddleware { _ = "STUB: not implemented"; return nil }

func (mw *LogMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// identifyLogOrigin returns the location, where a panic was raised
// in the form package/subpackage.method:line
func identifyLogOrigin() string { _ = "STUB: not implemented"; return "" }

type logResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *logResponseWriter) Write(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (lrw *logResponseWriter) WriteHeader(statusCode int) { _ = "STUB: not implemented"; return }
