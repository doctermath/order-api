package config

import (
	"os"
)

type Config struct {
	Addr  string
	DBDSN string
}

func Load() Config {
	addr := getEnv("APP_ADDR", ":8080")
	dsn := getEnv("DB_DSN", "yordan:AlternateVersion78&*@tcp(localhost:3306)/orders_db?parseTime=true&utf8mb4&loc=Local")

	return Config{
		Addr:  addr,
		DBDSN: dsn,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
