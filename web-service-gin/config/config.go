package config

import (
	"os"
)

// Config holds application configuration.
type Config struct {
	Port string
	Host string
}

// LoadConfig loads configuration from environment variables with defaults.
func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "localhost"
	}

	return &Config{
		Port: port,
		Host: host,
	}
}

// GetAddress returns the full address string for the server.
func (c *Config) GetAddress() string {
	return c.Host + ":" + c.Port
}
