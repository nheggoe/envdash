package config

import (
	"errors"
	"log"

	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Overload()
}

type Config struct {
	Server  ServerConfig
	Router  RouterConfig
	Service ServiceConfig
}

type ServerConfig struct {
	Port string
}

type ServiceConfig struct {
	CountryAPI        string
	OpenMeteoAPI      string
	OpenAQApi         string
	NominatimApi      string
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
		Service: ServiceConfig{
			CountryAPI:        countryApiUrl.get(),
			OpenMeteoAPI:      openMeteoApiUrl.get(),
			OpenAQApi:         openaqApiUrl.get(),
			NominatimApi:      nominatimApiUrl.get(),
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
	// if cfg.Service.OpenAQApi == "" {
	// 	return envvarRequiredErr(openaqApiUrl)
	// }
	// if cfg.Service.NominatimApi == "" {
	// 	return envvarRequiredErr(nominatimApiUrl)
	// }
	if cfg.Service.CurrencyAPI == "" {
		return envvarRequiredErr(currencyApiUrl)
	}
	return nil
}

func envvarRequiredErr(name envVar) error {
	return errors.New(string(name) + " is required") //nolint:err113 // error constructor
}
