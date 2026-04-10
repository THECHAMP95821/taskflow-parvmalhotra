package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DBConnStr   string
	JWTSecret   string
	JWTExpiry   int
	BcryptCost  int
	Environment string
}

func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DBConnStr:   getDBConnStr(),
		JWTSecret:   getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:   getEnvAsInt("JWT_EXPIRY_HOURS", 24),
		BcryptCost:  getEnvAsInt("BCRYPT_COST", 14),
		Environment: getEnv("ENV", "development"),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}

func getDBConnStr() string {
	user := getEnv("DB_USER", "postgres")
	pass := getEnv("DB_PASSWORD", "password123")
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	name := getEnv("DB_NAME", "taskflow_db")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, pass, host, port, name)
}
