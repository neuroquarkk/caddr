package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type BlobConfig struct {
	Endpoint string
	Key      string
	Secret   string
	Bucket   string
}

type Config struct {
	POSTGRES_URL  string
	GC_INTERVAL   time.Duration
	GC_GRACE      time.Duration
	LIMIT_WAIT    time.Duration
	MAX_UPLOADS   int
	MAX_DOWNLOADS int
	AUTH_TOKEN    string
	Blob          BlobConfig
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

	wait, err := envDuration("LIMIT_WAIT", 8*time.Second)
	if err != nil {
		return nil, err
	}

	token, err := envSecret("AUTH_TOKEN")
	if err != nil {
		return nil, err
	}

	return &Config{
		POSTGRES_URL: envString(
			"POSTGRES_URL",
			"postgres://postgres:postgres@localhost:5432/caddr_db",
		),
		GC_INTERVAL:   interval,
		GC_GRACE:      grace,
		MAX_UPLOADS:   envInt("MAX_UPLOADS", 32),
		MAX_DOWNLOADS: envInt("MAX_DOWNLOADS", 96),
		LIMIT_WAIT:    wait,
		AUTH_TOKEN:    token,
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

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func envSecret(key string) (string, error) {
	path := os.Getenv(key + "_FILE")
	if path == "" {
		return "", nil // not configured
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s_FILE: %w", key, err)
	}

	v := strings.TrimSpace(string(b))
	if v == "" {
		return "", fmt.Errorf("%s_FILE is empty", key)
	}
	return v, nil
}
