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

var defaults = map[EnvVar]string{
	Port:                         "8080",
	LogLevel:                     "INFO",
	PrettyPrint:                  "false",
	Prefix:                       "/envdash/v1",
	CountryAPIURL:                "http://129.241.150.113:8080/v3.1",
	CurrencyAPIURL:               "http://129.241.150.113:9090/currency",
	NominatimAPIURL:              "https://nominatim.openstreetmap.org",
	OpenAQAPIURL:                 "https://api.openaq.org/v3",
	OpenMeteoAPIURL:              "https://api.open-meteo.com/v1",
	GoogleApplicationCredentials: "service-account-file.json",
	CachePurgeInterval:           "8h",
}

// Get returns the current value of the environment variable.
func (env EnvVar) Get() string {
	return os.Getenv(string(env))
}

// LookupOrDefault checks if the env var is set; if not, it sets and returns
// the registered default from the defaults map. The value is written back to
// the environment because some libraries (e.g. Google Firestore ADC) read
// env vars directly rather than going through our config.
func (env EnvVar) LookupOrDefault() string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	defVal, ok := defaults[env]
	if !ok {
		log.Fatalf("no default registered for %s", env)
	}
	env.Set(defVal)
	return defVal
}

// LookupOr checks if the env var is set; if not, it sets and returns val.
// See LookupOrDefault for why the value is written back to the environment.
func (env EnvVar) LookupOr(val string) string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	env.Set(val)
	return val
}

func (env EnvVar) Set(val string) {
	if err := os.Setenv(string(env), val); err != nil {
		log.Fatalf("failed to set the %s=%q", env, val)
	}
}
