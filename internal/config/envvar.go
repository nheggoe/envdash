package config

import "os"

// Source of truth, it should match `.env.example`
const (
	port              envVar = "PORT"
	prefix            envVar = "PREFIX"
	countryApiUrl     envVar = "COUNTRIES_API_URL"
	openMeteoApiUrl   envVar = "OPEN_METEO_API_URL"
	openaqApiUrl      envVar = "OPENAQ_API_URL"
	nominatimApiUrl   envVar = "NOMINATIM_API_URL"
	currencyApiUrl    envVar = "CURRENCY_API_URL"
	openaqApiKey      envVar = "OPENAQ_API_KEY" //nolint:gosec // env var name, not a credential
	prettyPrint       envVar = "PRETTY_PRINT"
	firebaseProjectID envVar = "FIREBASE_PROJECT_ID"
)

type envVar string

func (env envVar) get() string {
	return os.Getenv(string(env))
}

func (env envVar) getOrDefault(defVal string) string {
	if val := env.get(); val != "" {
		return val
	}
	return defVal
}
