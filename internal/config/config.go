package config

import (
	"os"
	"sync"
)

// DatabaseConfig holds the database connection settings.
type DatabaseConfig struct {
	Type string
	URI  string
}

// PowerSyncConfig holds the PowerSync service settings.
type PowerSyncConfig struct {
	URL        string
	PrivateKey string
	PublicKey  string
	JWTIssuer  string
}

// ServerConfig holds the server settings.
type ServerConfig struct {
	Port string
}

// Config is the main configuration struct for the application.
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	PowerSync PowerSyncConfig
}

var (
	instance *Config
	once     sync.Once
)

// Load loads the application configuration from environment variables.
func Load() *Config {
	once.Do(func() {
		instance = &Config{
			Server: ServerConfig{
				Port: getEnv("PORT", "6060"),
			},
			Database: DatabaseConfig{
				Type: getEnv("DATABASE_TYPE", "postgres"),
				URI:  getEnv("DATABASE_URI", "postgres://user:pass@localhost:5432/db"),
			},
			PowerSync: PowerSyncConfig{
				URL:        getEnv("POWERSYNC_URL", ""),
				PrivateKey: getEnv("POWERSYNC_PRIVATE_KEY", ""),
				PublicKey:  getEnv("POWERSYNC_PUBLIC_KEY", ""),
				JWTIssuer:  getEnv("JWT_ISSUER", ""),
			},
		}
	})
	return instance
}

// getEnv retrieves an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

