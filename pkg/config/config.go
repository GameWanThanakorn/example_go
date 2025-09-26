package config

import (
	"os"
	"sync"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	MongoURI  string
	JWTSecret string
	Port      string
	DBName    string
	GinMode   string
}

var (
	instance *Config
	once     sync.Once
)

// GetInstance returns the singleton instance of Config
func GetInstance() *Config {
	once.Do(func() {
		instance = load()
	})
	return instance
}

// Load loads configuration from environment variables (deprecated, use GetInstance)
func Load() (*Config, error) {
	return GetInstance(), nil
}

// load loads configuration from environment variables (internal)
func load() *Config {
	// Load .env file if it exists
	_ = godotenv.Load()

	return &Config{
		MongoURI:  getEnv("MONGODB_URI", "mongodb://localhost:27017/userdb"),
		JWTSecret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		Port:      getEnv("PORT", "8080"),
		DBName:    getEnv("DB_NAME", "userdb"),
		GinMode:   getEnv("GIN_MODE", "debug"),
	}
}

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
