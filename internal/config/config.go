package config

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
