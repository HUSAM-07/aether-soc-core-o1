package config

import (
	"cmp"
	"fmt"
	"os"
)

type Config struct {
	Host          string
	Port          string
	AllowedOrigin string
	ShodanAPIKey  string
	WhoAPIKey     string
}

func New() Config {
	host := getEnvDefault("HOST", "0.0.0.0")
	port := getEnvDefault("PORT", "8080")
	return Config{
		Host:          host,
		Port:          port,
		AllowedOrigin: getEnvDefault("ALLOWED_ORIGINS", fmt.Sprintf("http://%s:%s", host, port)),
		ShodanAPIKey:  getEnvDefault("SHODAN_API_KEY", ""),
		WhoAPIKey:     getEnvDefault("WHO_API_KEY", ""),
	}
}

func getEnvDefault(key, def string) string {
	return cmp.Or(os.Getenv(key), def)
}
