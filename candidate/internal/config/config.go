package config

import "os"

type Config struct {
	DatabaseURL string
	NATSURL     string
	GRPCAddr    string
}

func Load() Config {
	return Config{
		DatabaseURL: env("DATABASE_URL", "postgres://fullenrich:fullenrich@localhost:5433/fullenrich?sslmode=disable"),
		NATSURL:     env("NATS_URL", "nats://localhost:4223"),
		GRPCAddr:    env("GRPC_ADDR", "localhost:50051"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
