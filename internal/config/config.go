package config

import (
	"errors"
	"log"
	"strings"
)

type Config struct {
	Server   ServerConfig
	Router   RouterConfig
	Service  ServiceConfig
	Response ResponseConfig
}

type ResponseConfig struct {
	PrettyPrint bool
}

type ServerConfig struct {
	Port string
}

type ServiceConfig struct {
	CountryAPI        string
	OpenMeteoAPI      string
	OpenAQAPI         string
	OpenAQAPIKey      string
	NominatimAPI      string
	CurrencyAPI       string
	FirebaseProjectID string
}

type RouterConfig struct {
	Prefix string
}

// MustLoad loads the application's configuration and panics
// if the loading process encounters an error.
func MustLoad() Config {
	cfg := Config{
		Server: ServerConfig{
			Port: port.getOrDefault("8080"),
		},
		Router: RouterConfig{
			Prefix: prefix.getOrDefault("/envdash/v1"),
		},
		Response: ResponseConfig{
			PrettyPrint: isTruthy(prettyPrint.get()),
		},
		Service: ServiceConfig{
			CountryAPI:        countryApiUrl.get(),
			OpenMeteoAPI:      openMeteoApiUrl.get(),
			OpenAQAPI:         openaqApiUrl.get(),
			OpenAQAPIKey:      openaqApiKey.get(),
			NominatimAPI:      nominatimApiUrl.get(),
			CurrencyAPI:       currencyApiUrl.get(),
			FirebaseProjectID: firebaseProjectID.get(),
		},
	}
	if err := validateConfig(cfg); err != nil {
		log.Fatalf("err loading config: %v", err)
	}
	return cfg
}

func validateConfig(cfg Config) error {
	if cfg.Router.Prefix == "" {
		return envvarRequiredErr(prefix)
	}
	if cfg.Service.CountryAPI == "" {
		return envvarRequiredErr(countryApiUrl)
	}
	if cfg.Service.OpenMeteoAPI == "" {
		return envvarRequiredErr(openMeteoApiUrl)
	}
	if cfg.Service.OpenAQAPI == "" {
		return envvarRequiredErr(openaqApiUrl)
	}
	if cfg.Service.NominatimAPI == "" {
		return envvarRequiredErr(nominatimApiUrl)
	}
	if cfg.Service.CurrencyAPI == "" {
		return envvarRequiredErr(currencyApiUrl)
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

func envvarRequiredErr(name envVar) error {
	return errors.New(string(name) + " is required") //nolint:err113 // error constructor
}
