package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	JWTSecret            string
	DBPath               string
	DataDir              string
	CORSOrigins          []string
	MigrationsAutoApply  bool
	InitialAdminEmail    string
	InitialAdminPassword string
	// Period between background link-health sweeps; 0 disables them
	HealthCheckInterval time.Duration
}

// Reads environment file and returns config
func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("[WARN] No .env file found, using environment variables.")
	} else {
		log.Println("[INFO] Found .env file, using it.")
	}

	return &Config{
		Port:                 getEnv("PORT", "8080"),
		JWTSecret:            getEnv("JWT_SECRET", ""),
		DBPath:               getEnv("DB_PATH", "internal/db/nerdy_link_manager.db"),
		DataDir:              getEnv("DATA_DIR", "data"),
		CORSOrigins:          getEnvList("CORS_ORIGINS", []string{"*"}),
		MigrationsAutoApply:  getEnvBool("MIGRATIONS_AUTO_APPLY", true),
		InitialAdminEmail:    getEnv("INITIAL_ADMIN_EMAIL", ""),
		InitialAdminPassword: getEnv("INITIAL_ADMIN_PASSWORD", ""),
		HealthCheckInterval:  getEnvDuration("HEALTH_CHECK_INTERVAL", time.Hour),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		log.Printf("[WARN] Invalid boolean for %s: %q, using %v.", key, value, fallback)
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("[WARN] Invalid duration for %s: %q, using %v.", key, value, fallback)
		return fallback
	}

	return parsed
}

// getEnvList reads a comma-separated env list, dropping empty entries.
func getEnvList(key string, fallback []string) []string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	out := make([]string, 0, len(value))
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
