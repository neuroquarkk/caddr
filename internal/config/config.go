package config

import (
	"os"
	"time"
)

type BlobConfig struct {
	Endpoint string
	Key      string
	Secret   string
	Bucket   string
}

type Config struct {
	POSTGRES_URL string
	GC_INTERVAL  time.Duration
	GRACE        time.Duration
}

func LoadConfig() *Config {
	return &Config{
		POSTGRES_URL: loadEnv(
			"POSTGRES_URL",
			"postgres://postgres:postgres@localhost:5432/caddr_db",
		),
		GC_INTERVAL: 5 * time.Minute,
		GRACE:       30 * time.Minute,
	}
}

func LoadBlobConfig() *BlobConfig {
	return &BlobConfig{
		Endpoint: loadEnv("BLOB_URL", "http://localhost:8333"),
		Key:      loadEnv("BLOB_KEY", "admin"),
		Secret:   loadEnv("BLOB_SECRET", "secret123"),
		Bucket:   loadEnv("BLOB_BUCKET", "caddr"),
	}
}

func loadEnv(key, def string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return def
}
