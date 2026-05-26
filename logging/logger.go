package logging

import (
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

// The of cookies which should not be logged
var AccessLogCookiesBlacklist = []string{}

var LifecycleEnvVars = []string{"BUILD_NUMBER", "BUILD_HASH", "BUILD_DATE"}

func init() {
	Set("info", false)
}

// Set creates a new Logger with the matching specification
func Set(level string, textLogging bool) error { _ = "STUB: not implemented"; return nil }

// Access logs an access entry with call duration and status code
func Access(r *http.Request, start time.Time, statusCode int) { _ = "STUB: not implemented"; return }

// AccessError logs an error while accessing
func AccessError(r *http.Request, start time.Time, err error) { _ = "STUB: not implemented"; return }

func access(r *http.Request, start time.Time, statusCode int, err error) *logrus.Entry {
	_ = "STUB: not implemented"
	return nil
}

// Call logs the result of an outgoing call
func Call(r *http.Request, resp *http.Response, start time.Time, err error) {
	_ = "STUB: not implemented"
	return
}

// Cacheinfo logs the hit information a accessing a ressource
func Cacheinfo(url string, hit bool) { _ = "STUB: not implemented"; return }

// Return a log entry for application logs,
// prefilled with the correlation ids out of the supplied request.
func Application(h http.Header) *logrus.Entry { _ = "STUB: not implemented"; return nil }

// LifecycleStart logs the start of an application
// with the configuration struct or map as paramter.
func LifecycleStart(appName string, args interface{}) { _ = "STUB: not implemented"; return }

// LifecycleStop logs the stop of an application
func LifecycleStop(appName string, signal os.Signal, err error) { _ = "STUB: not implemented"; return }

// LifecycleStop logs the stop of an application
func ServerClosed(appName string) { _ = "STUB: not implemented"; return }

func getRemoteIp(r *http.Request) string { _ = "STUB: not implemented"; return "" }

func setCorrelationIds(fields logrus.Fields, h http.Header) { _ = "STUB: not implemented"; return }

func contains(s []string, e string) bool { _ = "STUB: not implemented"; return false }
