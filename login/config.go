package login

import (
	"flag"
	"time"
)

var jwtDefaultSecret string

func init() {
	var err error
	jwtDefaultSecret, err = randStringBytes(64)
	if err != nil {
		panic(err)
	}
}

// DefaultConfig for the loginsrv handler
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

const envPrefix = "LOGINSRV_"

// Config for the loginsrv handler
type Config struct {
	Host                   string
	Port                   string
	LogLevel               string
	TextLogging            bool
	JwtSecret              string
	JwtSecretFile          string
	JwtAlgo                string
	JwtExpiry              time.Duration
	JwtRefreshes           int
	SuccessURL             string
	Redirect               bool
	RedirectQueryParameter string
	RedirectCheckReferer   bool
	RedirectHostFile       string
	LogoutURL              string
	Template               string
	LoginPath              string
	CookieName             string
	CookieExpiry           time.Duration
	CookieDomain           string
	CookieHTTPOnly         bool
	CookieSecure           bool
	Backends               Options
	Oauth                  Options
	GracePeriod            time.Duration
	UserFile               string
	UserEndpoint           string
	UserEndpointToken      string
	UserEndpointTimeout    time.Duration
}

// Options is the configuration structure for oauth and backend provider
// key is the providername, value is a options map.
type Options map[string]map[string]string

// addOauthOpts adds the options for a provider in the form of key=value,key=value,..
func (c *Config) addOauthOpts(providerName, optsKvList string) error {
	_ = "STUB: not implemented"
	return nil
}

// addBackendOpts adds the options for a provider in the form of key=value,key=value,..
func (c *Config) addBackendOpts(providerName, optsKvList string) error {
	_ = "STUB: not implemented"
	return nil
}

// ResolveFileReferences resolves configuration values, which are dynamically referenced via files
func (c *Config) ResolveFileReferences() error {
	_ = "STUB: not implemented"
	// Try to load the secret from a file, if set
	return nil
}

// ConfigureFlagSet adds all flags to the supplied flag set
func (c *Config) ConfigureFlagSet(f *flag.FlagSet) { _ = "STUB: not implemented"; return }

// the -backends is deprecated, but we support it for backwards compatibility

// One option for each oauth provider

// One option for each backend provider

// ReadConfig from the commandline args
func ReadConfig() *Config { _ = "STUB: not implemented"; return nil }

// should never happen, because of flag default policy ExitOnError

func readConfig(f *flag.FlagSet, args []string) (*Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fist use the environment settings

// prefer flags over environment settings

func randStringBytes(n int) (string, error) { _ = "STUB: not implemented"; return "", nil }

func envName(flagName string) string { _ = "STUB: not implemented"; return "" }

func parseOptions(b string) (map[string]string, error) { _ = "STUB: not implemented"; return nil, nil }

// Helper type to wrap a function closure with the Value interface
type setFunc func(optsKvList string) error

func (f setFunc) Set(value string) error { _ = "STUB: not implemented"; return nil }

func (f setFunc) String() string { _ = "STUB: not implemented"; return "" }
