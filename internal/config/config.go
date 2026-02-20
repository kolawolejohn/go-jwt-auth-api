package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	JWT_SECRET string
	ServerPort string
	RedisAddr  string
}

func extractEnv(key string) (string, error) {
	val := os.Getenv(key)

	if val == "" {
		return "", fmt.Errorf("Missing required env")
	}

	return val, nil
}

func Load() (Config, error) {
	//godotenv.Loads() reads the .env and sets them into the process env
	//os.getenv -> reads the values
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("Failed to load env")
	}

	mongoURI, err := extractEnv("MONGO_URI")

	if err != nil {
		return Config{}, err
	}

	mongoDB, err := extractEnv("MONGO_DB_NAME")
	if err != nil {
		return Config{}, err
	}

	jwt_secret, err := extractEnv("JWT_SECRET")
	if err != nil {
		return Config{}, err
	}

	port, err := extractEnv("PORT")
	if err != nil {
		return Config{}, err
	}

	redisAddr, err := extractEnv("REDIS_ADDR")
	if err != nil {
		return Config{}, err
	}

	return Config{
		MongoURI:   mongoURI,
		MongoDB:    mongoDB,
		JWT_SECRET: jwt_secret,
		ServerPort: port,
		RedisAddr:  redisAddr,
	}, nil

}
