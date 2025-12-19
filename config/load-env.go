package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	APP_ENV     string
	DB_HOST     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
	DB_PORT     string
	SERVER_PORT string
	JWT_SECRET  string
}

func LoadEnv() (config Config, err error) {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "local"
	}

	if appEnv == "local" {
		err = godotenv.Load()
		if err != nil {
			return
		}
	}

	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "3000"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-default-secret-key-change-in-production"
	}

	config = Config{
		APP_ENV:     appEnv,
		DB_HOST:     dbHost,
		DB_USER:     dbUser,
		DB_PASSWORD: dbPassword,
		DB_NAME:     dbName,
		DB_PORT:     dbPort,
		SERVER_PORT: serverPort,
		JWT_SECRET:  jwtSecret,
	}

	return
}
