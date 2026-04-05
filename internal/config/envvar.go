package config

import "os"

// Source of truth, it should match `.env.example`
const (
	// Server
	port        envVar = "PORT"
	prefix      envVar = "PREFIX"
	baseURL     envVar = "BASE_URL"
	logLevel    envVar = "LOG_LEVEL"
	prettyPrint envVar = "PRETTY_PRINT"

	// Client
	countryApiUrl   envVar = "COUNTRIES_API_URL"
	currencyApiUrl  envVar = "CURRENCY_API_URL"
	nominatimApiUrl envVar = "NOMINATIM_API_URL"
	openaqApiUrl    envVar = "OPENAQ_API_URL"
	openaqApiKey    envVar = "OPENAQ_API_KEY" //nolint:gosec // env var name, not a credential
	openMeteoApiUrl envVar = "OPEN_METEO_API_URL"

	// DB
	firebaseProjectID envVar = "FIREBASE_PROJECT_ID"

	// Jobs
	cachePurgeInterval envVar = "CACHE_PURGE_INTERVAL"
)

type envVar string

func (env envVar) get() string {
	return os.Getenv(string(env))
}

func (env envVar) lookupOrDefault(defVal string) string {
	if val, ok := os.LookupEnv(string(env)); ok {
		return val
	}
	return defVal
}
