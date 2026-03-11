package config

import "os"

const (
	port envVar = "PORT"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Port string
}

// MustLoad loads the application's configuration and panics
// if the loading process encounters an error.
func MustLoad() Config {
	return Config{
		ServerConfig{
			Port: Port.GetOrDefault("8080"),
		},
	}
}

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
