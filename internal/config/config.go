package config

import (
	"fmt"
	"log"
	"log/slog"
	"strings"
	"time"
)

type errEnvVarRequired struct {
	envVar EnvVar
}

func newErrEnvVarRequire(envVar EnvVar) *errEnvVarRequired {
	return &errEnvVarRequired{
		envVar: envVar,
	}
}

func (err *errEnvVarRequired) Error() string {
	return fmt.Sprintf("%q is required", err.envVar)
}

type Config struct {
	Server   ServerConfig
	Router   RouterConfig
	Client   ClientConfig
	Response ResponseConfig
	Database DatabaseConfig
	Job      JobConfig
}

type ResponseConfig struct {
	PrettyPrint bool
}

type ServerConfig struct {
	Port     string
	LogLevel slog.Level
}

type ClientConfig struct {
	CountryAPIURL   string
	OpenMeteoAPIURL string
	OpenAQAPIURL    string
	OpenAQAPIKey    string
	NominatimAPIURL string
	CurrencyAPIURL  string
}

type RouterConfig struct {
	BaseURL string
	Prefix  string
}

type DatabaseConfig struct {
	FirebaseProjectID string
	// GoogleApplicationCredentials is not explicitly passed to anywhere in the
	// codebase, but implicitly read by firestore client. Part of Google's ADC
	// (Application Default Credentials).
	GoogleApplicationCredentials string
}

type JobConfig struct {
	CachePurgeInterval time.Duration
}

// MustLoad loads the application's configuration and panics
// if the loading process encounters an error.
func MustLoad() Config {
	p := Port.LookupOrDefault()
	pfx := Prefix.LookupOrDefault()

	cfg := Config{
		Server: ServerConfig{
			Port:     p,
			LogLevel: parse(LogLevel, defaults[LogLevel], parseLogLevel),
		},
		Router: RouterConfig{
			Prefix:  pfx,
			BaseURL: BaseURL.LookupOr("http://localhost:" + p),
		},
		Response: ResponseConfig{
			PrettyPrint: isTruthy(PrettyPrint.LookupOrDefault()),
		},
		Client: ClientConfig{
			CountryAPIURL:   CountryAPIURL.LookupOrDefault(),
			CurrencyAPIURL:  CurrencyAPIURL.LookupOrDefault(),
			NominatimAPIURL: NominatimAPIURL.LookupOrDefault(),
			OpenAQAPIURL:    OpenAQAPIURL.LookupOrDefault(),
			OpenAQAPIKey:    OpenAQAPIKey.Get(),
			OpenMeteoAPIURL: OpenMeteoAPIURL.LookupOrDefault(),
		},
		Database: DatabaseConfig{
			FirebaseProjectID:            FirebaseProjectID.Get(),
			GoogleApplicationCredentials: GoogleApplicationCredentials.LookupOrDefault(),
		},
		Job: JobConfig{
			CachePurgeInterval: parse(CachePurgeInterval, defaults[CachePurgeInterval], parseDuration),
		},
	}
	if err := validateConfig(cfg); err != nil {
		log.Fatalf("err loading config: %v", err)
	}
	return cfg
}

func validateConfig(cfg Config) error {
	if cfg.Client.CountryAPIURL == "" {
		return newErrEnvVarRequire(CurrencyAPIURL)
	}
	if cfg.Client.OpenMeteoAPIURL == "" {
		return newErrEnvVarRequire(OpenMeteoAPIURL)
	}
	if cfg.Client.OpenAQAPIURL == "" {
		return newErrEnvVarRequire(OpenAQAPIURL)
	}
	if cfg.Client.NominatimAPIURL == "" {
		return newErrEnvVarRequire(NominatimAPIURL)
	}
	if cfg.Client.CurrencyAPIURL == "" {
		return newErrEnvVarRequire(CurrencyAPIURL)
	}
	if cfg.Client.OpenAQAPIKey == "" {
		return newErrEnvVarRequire(OpenAQAPIKey)
	}
	if cfg.Database.FirebaseProjectID == "" {
		return newErrEnvVarRequire(FirebaseProjectID)
	}
	return nil
}

func isTruthy(val string) bool {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "true", "on", "enable":
		return true
	default:
		return false
	}
}

func parseLogLevel(val string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(val)); err != nil {
		return 0, err
	}
	return level, nil
}

func parseDuration(val string) (time.Duration, error) {
	return time.ParseDuration(val)
}

func parse[T any](env EnvVar, defaultVal string, f func(string) (T, error)) T {
	val := env.LookupOr(defaultVal)
	res, err := f(val)
	if err != nil {
		log.Fatalf("failed to parse %s=%q: %v", env, val, err)
	}
	return res
}
