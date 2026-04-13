package config

import (
"os"
"strconv"
)

type Config struct {
// Database
DBHost     string
DBPort     string
DBUser     string
DBPassword string
DBName     string
DBSSLMode  string

// Redis
RedisHost     string
RedisPort     string
RedisPassword string
RedisDB       int

// JWT
JWTSecret     string
JWTExpiration int

// Server
Port    string
GinMode string

// Encryption
EncryptionKey string

// Rate Limiting
RateLimitEnabled     bool
RateLimitPublic      int // req/min para endpoints públicos
RateLimitAuth        int // req/min para endpoints autenticados
RateLimitAdmin       int // req/min para endpoints admin
RateLimitWindowMin   int // janela em minutos
}

func Load() *Config {
return &Config{
// Database
DBHost:     getEnv("DB_HOST", "localhost"),
DBPort:     getEnv("DB_PORT", "5432"),
DBUser:     getEnv("DB_USER", "postgres"),
DBPassword: getEnv("DB_PASSWORD", "postgres"),
DBName:     getEnv("DB_NAME", "dashboard_db"),
DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

// Redis
RedisHost:     getEnv("REDIS_HOST", "localhost"),
RedisPort:     getEnv("REDIS_PORT", "6379"),
RedisPassword: getEnv("REDIS_PASSWORD", ""),
RedisDB:       getEnvAsInt("REDIS_DB", 0),

// JWT
JWTSecret:     getEnv("JWT_SECRET", "your-secret-key"),
JWTExpiration: getEnvAsInt("JWT_EXPIRATION", 24),

// Server
Port:    getEnv("PORT", "8080"),
GinMode: getEnv("GIN_MODE", "debug"),

// Encryption
EncryptionKey: getEnv("ENCRYPTION_KEY", ""),

// Rate Limiting
RateLimitEnabled:   getEnvAsBool("RATE_LIMIT_ENABLED", true),
RateLimitPublic:    getEnvAsInt("RATE_LIMIT_PUBLIC", 20),
RateLimitAuth:      getEnvAsInt("RATE_LIMIT_AUTH", 100),
RateLimitAdmin:     getEnvAsInt("RATE_LIMIT_ADMIN", 200),
RateLimitWindowMin: getEnvAsInt("RATE_LIMIT_WINDOW_MIN", 1),
}
}

func getEnv(key, defaultValue string) string {
if value := os.Getenv(key); value != "" {
return value
}
return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
valueStr := os.Getenv(key)
if value, err := strconv.Atoi(valueStr); err == nil {
return value
}
return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
valueStr := os.Getenv(key)
if value, err := strconv.ParseBool(valueStr); err == nil {
return value
}
return defaultValue
}
