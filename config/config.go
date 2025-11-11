package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	CORS     CORSConfig
}

type ServerConfig struct {
	Port           string
	Environment    string
	AppName        string
	DefaultPageSize int
	MaxPageSize     int
}

type DatabaseConfig struct {
	Host               string
	Port               string
	User               string
	Password           string
	Name               string
	SSLMode            string
	MaxConnections     int
	MaxIdleConnections int
	ConnLifetime       time.Duration
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type CORSConfig struct {
	AllowedOrigins string
}

var AppConfig *Config

// Load loads configuration from environment variables
func Load() error {
	// Load .env file if exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	maxConn, _ := strconv.Atoi(getEnv("DB_MAX_CONNECTIONS", "25"))
	maxIdleConn, _ := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNECTIONS", "5"))
	connLifetimeStr := getEnv("DB_CONNECTION_LIFETIME", "5m")
	connLifetime, _ := time.ParseDuration(connLifetimeStr)
	
	jwtExpire, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	defaultPageSize, _ := strconv.Atoi(getEnv("DEFAULT_PAGE_SIZE", "10"))
	maxPageSize, _ := strconv.Atoi(getEnv("MAX_PAGE_SIZE", "100"))

	AppConfig = &Config{
		Server: ServerConfig{
			Port:            getEnv("PORT", "3000"),
			Environment:     getEnv("APP_ENV", "development"),
			AppName:         getEnv("APP_NAME", "golang-fiber-clean"),
			DefaultPageSize: defaultPageSize,
			MaxPageSize:     maxPageSize,
		},
		Database: DatabaseConfig{
			Host:               getEnv("DB_HOST", "localhost"),
			Port:               getEnv("DB_PORT", "5432"),
			User:               getEnv("DB_USER", "postgres"),
			Password:           getEnv("DB_PASSWORD", "postgres"),
			Name:               getEnv("DB_NAME", "fiber_clean"),
			SSLMode:            getEnv("DB_SSLMODE", "disable"),
			MaxConnections:     maxConn,
			MaxIdleConnections: maxIdleConn,
			ConnLifetime:       connLifetime,
		},
		JWT: JWTConfig{
			Secret:      getEnv("JWT_SECRET", "default-secret-change-me"),
			ExpireHours: jwtExpire,
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnv("ALLOWED_ORIGINS", "*"),
		},
	}

	return nil
}

// GetDSN returns PostgreSQL connection string
func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
