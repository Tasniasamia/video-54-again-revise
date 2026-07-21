package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Version   string `json:"version"`
	Port      string `json:"port"`
	Env       string `json:"env"`
	JwtSecret string `json:"jwtsecret"`
}

var configuration Config
func LoadConfig() error {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	version := os.Getenv("VERSION")
	port := os.Getenv("PORT")
	env := os.Getenv("ENV")
	jwtSecret := os.Getenv("JWT_SECRET")

	if port == "" {
		port = "5050" // default
	}
	if env == "" {
		env = "Development"
	}
	if jwtSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	configuration = Config{
		Version:   version,
		Port:      port,
		Env:       env,
		JwtSecret: jwtSecret,
	}

	return nil
}

func GetConfig()Config{

	return configuration;
}