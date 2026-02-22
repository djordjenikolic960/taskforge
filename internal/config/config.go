package config

import (
	"log"
	"os"
)

type Config struct {
	Port      string
	DBURL     string
	JWTSecret string
}

func Load() Config {
	port := getEnv("PORT", "8080")
	dbURL := getEnv("DB_URL", "postgres://taskforge:taskforge@localhost:5432/taskforge?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-me")

	return Config{
		Port:      port,
		DBURL:     dbURL,
		JWTSecret: jwtSecret,
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func Must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
