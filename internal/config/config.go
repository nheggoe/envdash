package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

var errInvalidPurgeInterval = errors.New("cache purge interval must be positive")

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

// Load reads and validates the application's configuration.
func Load() (Config, error) {
	if err := applyDefaults(); err != nil {
		return Config{}, err
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(LogLevel.Get())); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", LogLevel, err)
	}
	interval, err := time.ParseDuration(CachePurgeInterval.Get())
	if err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", CachePurgeInterval, err)
	}
	if interval <= 0 {
		return Config{}, fmt.Errorf("%s: %w", CachePurgeInterval, errInvalidPurgeInterval)
	}

	cfg := Config{
		Server: ServerConfig{
			Port:     Port.Get(),
			LogLevel: level,
		},
		Router: RouterConfig{
			Prefix:  Prefix.Get(),
			BaseURL: BaseURL.Get(),
		},
		Response: ResponseConfig{
			PrettyPrint: isTruthy(PrettyPrint.Get()),
		},
		Client: ClientConfig{
			CountryAPIURL:   CountryAPIURL.Get(),
			CurrencyAPIURL:  CurrencyAPIURL.Get(),
			NominatimAPIURL: NominatimAPIURL.Get(),
			OpenAQAPIURL:    OpenAQAPIURL.Get(),
			OpenAQAPIKey:    OpenAQAPIKey.Get(),
			OpenMeteoAPIURL: OpenMeteoAPIURL.Get(),
		},
		Database: DatabaseConfig{
			FirebaseProjectID:            FirebaseProjectID.Get(),
			GoogleApplicationCredentials: GoogleApplicationCredentials.Get(),
		},
		Job: JobConfig{
			CachePurgeInterval: interval,
		},
	}
	if err := validateConfig(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validateConfig(cfg Config) error {
	if cfg.Client.CountryAPIURL == "" {
		return newErrEnvVarRequire(CountryAPIURL)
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
