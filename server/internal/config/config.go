package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	UploadsDir     string
	PublicBaseURL  string
	MaxUploadBytes int64
}

func Load() Config {
	maxBytes, _ := strconv.ParseInt(getenv("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	return Config{
		Port:           getenv("PORT", "8080"),
		DatabaseURL:    getenv("DATABASE_URL", ""),
		UploadsDir:     getenv("UPLOADS_DIR", "/data/uploads"),
		PublicBaseURL:  getenv("PUBLIC_BASE_URL", "http://localhost:8080"),
		MaxUploadBytes: maxBytes,
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
