package config

import (
	"fmt"
	"os"
)

// Source of truth. Update `.env.example` accordingly
const (
	// Server
	Port        EnvVar = "PORT"
	LogLevel    EnvVar = "LOG_LEVEL"
	LogFormat   EnvVar = "LOG_FORMAT"
	PrettyPrint EnvVar = "PRETTY_PRINT"

	// Router
	Prefix  EnvVar = "PREFIX"
	BaseURL EnvVar = "BASE_URL"

	// Client
	CountryAPIURL   EnvVar = "COUNTRIES_API_URL"
	CurrencyAPIURL  EnvVar = "CURRENCY_API_URL"
	NominatimAPIURL EnvVar = "NOMINATIM_API_URL"
	OpenAQAPIURL    EnvVar = "OPENAQ_API_URL"
	OpenAQAPIKey    EnvVar = "OPENAQ_API_KEY" //nolint:gosec // variable name, not a credential
	OpenMeteoAPIURL EnvVar = "OPEN_METEO_API_URL"

	// DB
	FirebaseProjectID            EnvVar = "FIREBASE_PROJECT_ID"
	GoogleApplicationCredentials EnvVar = "GOOGLE_APPLICATION_CREDENTIALS" //nolint:gosec // variable name, not a credential

	// Jobs
	CachePurgeInterval EnvVar = "CACHE_PURGE_INTERVAL"
)

// EnvVar represents an environment variable name.
type EnvVar string

var defaults = map[EnvVar]string{
	Port:                         "8080",
	LogLevel:                     "INFO",
	LogFormat:                    "text",
	PrettyPrint:                  "false",
	Prefix:                       "/envdash/v1",
	CountryAPIURL:                "http://129.241.150.113:8080",
	CurrencyAPIURL:               "http://129.241.150.113:9090",
	NominatimAPIURL:              "https://nominatim.openstreetmap.org",
	OpenAQAPIURL:                 "https://api.openaq.org",
	OpenMeteoAPIURL:              "https://api.open-meteo.com",
	GoogleApplicationCredentials: "service-account-file.json",
	CachePurgeInterval:           "8h",
}

// Get returns the current value of the environment variable.
func (env EnvVar) Get() string {
	return os.Getenv(string(env))
}

// LookupOrDefault returns the environment value or its registered default.
func (env EnvVar) LookupOrDefault() string {
	return env.LookupOr(defaults[env])
}

// LookupOr returns the environment value or fallback if unset.
func (env EnvVar) LookupOr(fallback string) string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	return fallback
}

// applyDefaults also makes defaults available to libraries that read the
// environment directly, such as Firestore's credentials provider.
func applyDefaults() error {
	for env, value := range defaults {
		if err := env.setDefault(value); err != nil {
			return err
		}
	}
	return BaseURL.setDefault("http://localhost:" + Port.Get())
}

func (env EnvVar) setDefault(value string) error {
	if _, ok := os.LookupEnv(string(env)); ok {
		return nil
	}
	if err := os.Setenv(string(env), value); err != nil {
		return fmt.Errorf("set %s: %w", env, err)
	}
	return nil
}
