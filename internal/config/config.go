package config

import (
	"fmt"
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
	GC_GRACE     time.Duration
	Blob         BlobConfig
}

func Load() (*Config, error) {
	interval, err := envDuration("GC_INTERVAL", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	grace, err := envDuration("GC_GRACE", 30*time.Minute)
	if err != nil {
		return nil, err
	}

	return &Config{
		POSTGRES_URL: envString(
			"POSTGRES_URL",
			"postgres://postgres:postgres@localhost:5432/caddr_db",
		),
		GC_INTERVAL: interval,
		GC_GRACE:    grace,
		Blob: BlobConfig{
			Endpoint: envString("BLOB_URL", "http://localhost:8333"),
			Key:      envString("BLOB_KEY", "admin"),
			Secret:   envString("BLOB_SECRET", "secret123"),
			Bucket:   envString("BLOB_BUCKET", "caddr"),
		},
	}, nil
}

func envString(key, def string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return def
}

func envDuration(key string, def time.Duration) (time.Duration, error) {
	val, ok := os.LookupEnv(key)
	if !ok {
		return def, nil
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, val, err)
	}

	if d <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	return d, nil
}
