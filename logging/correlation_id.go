package logging

import (
	"math/rand"
	"net/http"
	"time"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func init() {
	rand.Seed(time.Now().UTC().UnixNano())
}

var CorrelationIdHeader = "X-Correlation-Id"
var UserCorrelationCookie = ""

// EnsureCorrelationId returns the correlation from of the request.
// If the request does not have a correlation id, one will be generated and set to the request.
func EnsureCorrelationId(r *http.Request) string { _ = "STUB: not implemented"; return "" }

// GetCorrelationId returns the correlation from of the request.
func GetCorrelationId(h http.Header) string { _ = "STUB: not implemented"; return "" }

func randStringBytes(n int) string { _ = "STUB: not implemented"; return "" }

// GetCorrelationId returns the users correlation id of the headers.
func GetUserCorrelationId(h http.Header) string { _ = "STUB: not implemented"; return "" }
