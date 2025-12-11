package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBName     string
	DBUser     string
	DBPassword string
	RedisHost  string
	RedisPort  int
	JWTSecret  string
	AppPort    int
}

func Load() *Config {
	godotenv.Load()

	port, _ := strconv.Atoi(os.Getenv("DB_PORT"))
	redisPort, _ := strconv.Atoi(os.Getenv("REDIS_PORT"))
	appPort, _ := strconv.Atoi(os.Getenv("APP_PORT"))

	return &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     port,
		DBName:     os.Getenv("DB_NAME"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		RedisHost:  os.Getenv("REDIS_HOST"),
		RedisPort:  redisPort,
		JWTSecret:  os.Getenv("JWT_SECRET"),
		AppPort:    appPort,
	}
}
