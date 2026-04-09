package config

import (
	"log"
	"os"
)

// Source of truth. Update `.env.example` accordingly
const (
	// Server
	Port        EnvVar = "PORT"
	LogLevel    EnvVar = "LOG_LEVEL"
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

// Get returns the current value of the environment variable.
func (env EnvVar) Get() string {
	return os.Getenv(string(env))
}

func (env EnvVar) Set(val string) {
	if err := os.Setenv(string(env), val); err != nil {
		log.Fatalf("failed to set the %s=%q", env, val)
	}
}

// LookupOrDefault checks if an environmental variable is already Set, otherwise
// it will return the default value. It differs from getOrDefault, where this
// allows for empty strings.
func (env EnvVar) LookupOrDefault(defVal string) string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	env.Set(defVal)
	return defVal
}
