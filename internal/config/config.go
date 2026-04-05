package config

import (
	"fmt"
	"log"
	"log/slog"
	"strings"
	"time"
)

type errEnvVarRequired struct {
	envVar envVar
}

func newErrEnvVarRequire(envVar envVar) *errEnvVarRequired {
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
	Service  ServiceConfig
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

type ServiceConfig struct {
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
	p := port.lookupOrDefault("8080")
	pfx := prefix.lookupOrDefault("/envdash/v1")

	cfg := Config{
		Server: ServerConfig{
			Port:     p,
			LogLevel: parse(logLevel, "INFO", parseLogLevel),
		},
		Router: RouterConfig{
			Prefix:  pfx,
			BaseURL: baseURL.lookupOrDefault("http://localhost:" + p + pfx),
		},
		Response: ResponseConfig{
			PrettyPrint: isTruthy(prettyPrint.lookupOrDefault("false")),
		},
		Service: ServiceConfig{
			CountryAPIURL:   countryApiUrl.lookupOrDefault("http://129.241.150.113:8080/v3.1"),
			CurrencyAPIURL:  currencyApiUrl.lookupOrDefault("http://129.241.150.113:9090/currency"),
			NominatimAPIURL: nominatimApiUrl.lookupOrDefault("https://nominatim.openstreetmap.org"),
			OpenAQAPIURL:    openaqApiUrl.lookupOrDefault("https://api.openaq.org/v3"),
			OpenAQAPIKey:    openaqApiKey.get(),
			OpenMeteoAPIURL: openMeteoApiUrl.lookupOrDefault("https://api.open-meteo.com/v1"),
		},
		Database: DatabaseConfig{
			FirebaseProjectID:            firebaseProjectID.get(),
			GoogleApplicationCredentials: googleApplicationCredentials.lookupOrDefault("service-account-file.json"),
		},
		Job: JobConfig{
			CachePurgeInterval: parse(cachePurgeInterval, "8h", parseDuration),
		},
	}
	if err := validateConfig(cfg); err != nil {
		log.Fatalf("err loading config: %v", err)
	}
	return cfg
}

func validateConfig(cfg Config) error {
	if cfg.Service.CountryAPIURL == "" {
		return newErrEnvVarRequire(countryApiUrl)
	}
	if cfg.Service.OpenMeteoAPIURL == "" {
		return newErrEnvVarRequire(openMeteoApiUrl)
	}
	if cfg.Service.OpenAQAPIURL == "" {
		return newErrEnvVarRequire(openaqApiUrl)
	}
	if cfg.Service.NominatimAPIURL == "" {
		return newErrEnvVarRequire(nominatimApiUrl)
	}
	if cfg.Service.CurrencyAPIURL == "" {
		return newErrEnvVarRequire(currencyApiUrl)
	}
	if cfg.Service.OpenAQAPIKey == "" {
		return newErrEnvVarRequire(openaqApiKey)
	}
	if cfg.Database.FirebaseProjectID == "" {
		return newErrEnvVarRequire(firebaseProjectID)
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

func parse[T any](env envVar, defaultVal string, f func(string) (T, error)) T {
	val := env.lookupOrDefault(defaultVal)
	res, err := f(val)
	if err != nil {
		log.Fatalf("failed to parse %s=%q: %v", env, val, err)
	}
	return res
}
