package config

import (
	"log"
	"os"
)

// Source of truth. Update `.env.example` accordingly
const (
	// Server
	port        envVar = "PORT"
	logLevel    envVar = "LOG_LEVEL"
	prettyPrint envVar = "PRETTY_PRINT"

	// Router
	prefix  envVar = "PREFIX"
	baseURL envVar = "BASE_URL"

	// Client
	countryApiUrl   envVar = "COUNTRIES_API_URL"
	currencyApiUrl  envVar = "CURRENCY_API_URL"
	nominatimApiUrl envVar = "NOMINATIM_API_URL"
	openaqApiUrl    envVar = "OPENAQ_API_URL"
	openaqApiKey    envVar = "OPENAQ_API_KEY" //nolint:gosec // variable name, not a credential
	openMeteoApiUrl envVar = "OPEN_METEO_API_URL"

	// DB
	firebaseProjectID            envVar = "FIREBASE_PROJECT_ID"
	googleApplicationCredentials envVar = "GOOGLE_APPLICATION_CREDENTIALS" //nolint:gosec // variable name, not a credential

	// Jobs
	cachePurgeInterval envVar = "CACHE_PURGE_INTERVAL"
)

type envVar string

func (env envVar) get() string {
	return os.Getenv(string(env))
}

func (env envVar) set(val string) {
	if err := os.Setenv(string(env), val); err != nil {
		log.Fatalf("failed to set the %s=%q", env, val)
	}
}

// lookupOrDefault checks if an environmental variable is already set, otherwise
// it will return the default value. It differs from getOrDefault, where this
// allows for empty strings.
func (env envVar) lookupOrDefault(defVal string) string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	env.set(defVal)
	return defVal
}
