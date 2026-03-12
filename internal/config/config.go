package config

import "os"

// MustLoad loads the application's configuration and panics
// if the loading process encounters an error.
func MustLoad() Config {
	return Config{
		ServerConfig{
			Port: port.getOrDefault("8080"),
		},
	}
}

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Port string
}

// ================ private ================

const (
	port envVar = "PORT"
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
