package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	DB     DBConfig
	Server ServerConfig
}

type DBConfig struct {
	Host     string
	Dbname   string
	User     string
	Password string
	Port     string
}
type ServerConfig struct {
	Port string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("env not found,using system env")
	}
	return &Config{
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Dbname:   getEnv("DB_NAME", "todo"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "1234"),
			Port:     getEnv("DB_PORT", "5432"),
		},
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
	}

}
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
