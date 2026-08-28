// Package config memuat semua konfigurasi aplikasi dari environment variables.
// Tidak ada nilai rahasia (secret) yang di-hardcode di source code — semua
// wajib disuplai lewat .env / environment agar aman untuk production.
package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv      string // "development" | "production"
	AppPort     string
	AppURL      string
	FrontendURL string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTAccessSecret  string
	JWTRefreshSecret string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration

	UploadDir     string
	MaxUploadMB   int64
	AllowedOrigin []string

	RateLimitGlobalMax int
	RateLimitAuthMax   int

	AdminEmail    string
	AdminPassword string
	AdminName     string
}

func mustEnv(key, fallback string, required bool) string {
	v := os.Getenv(key)
	if v == "" {
		if required && fallback == "" {
			log.Fatalf("konfigurasi wajib '%s' belum diisi di environment", key)
		}
		return fallback
	}
	return v
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func envInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return i
}

// Load membaca file .env (jika ada) lalu environment variables sistem.
// Di production, .env biasanya tidak dipakai — env disuntikkan lewat
// docker-compose / orchestrator, tapi memanggil godotenv.Load tetap aman
// karena akan diam-diam gagal jika file tidak ditemukan.
func Load() *Config {
	_ = godotenv.Load()

	env := mustEnv("APP_ENV", "development", false)

	cfg := &Config{
		AppEnv:      env,
		AppPort:     mustEnv("APP_PORT", "8080", false),
		AppURL:      mustEnv("APP_URL", "http://localhost:8080", false),
		FrontendURL: mustEnv("FRONTEND_URL", "http://localhost:3000", false),

		DBHost:     mustEnv("DB_HOST", "mysql", false),
		DBPort:     mustEnv("DB_PORT", "3306", false),
		DBUser:     mustEnv("DB_USER", "", true),
		DBPassword: mustEnv("DB_PASSWORD", "", true),
		DBName:     mustEnv("DB_NAME", "", true),

		JWTAccessSecret:  mustEnv("JWT_ACCESS_SECRET", "", true),
		JWTRefreshSecret: mustEnv("JWT_REFRESH_SECRET", "", true),
		AccessTokenTTL:   time.Duration(envInt("ACCESS_TOKEN_TTL_MINUTES", 15)) * time.Minute,
		RefreshTokenTTL:  time.Duration(envInt("REFRESH_TOKEN_TTL_DAYS", 7)) * 24 * time.Hour,

		UploadDir:   mustEnv("UPLOAD_DIR", "./uploads", false),
		MaxUploadMB: envInt64("MAX_UPLOAD_MB", 5),

		RateLimitGlobalMax: envInt("RATE_LIMIT_GLOBAL_MAX", 100),
		RateLimitAuthMax:   envInt("RATE_LIMIT_AUTH_MAX", 8),

		AdminEmail:    mustEnv("SEED_ADMIN_EMAIL", "admin@mathplatform.local", false),
		AdminPassword: mustEnv("SEED_ADMIN_PASSWORD", "", false),
		AdminName:     mustEnv("SEED_ADMIN_NAME", "Administrator", false),
	}

	origins := mustEnv("ALLOWED_ORIGINS", "http://localhost:3000", false)
	cfg.AllowedOrigin = strings.Split(origins, ",")

	if env == "production" {
		if cfg.JWTAccessSecret == "changeme" || len(cfg.JWTAccessSecret) < 32 {
			log.Fatal("JWT_ACCESS_SECRET wajib diisi dengan string acak minimal 32 karakter di production")
		}
		if cfg.JWTRefreshSecret == "changeme" || len(cfg.JWTRefreshSecret) < 32 {
			log.Fatal("JWT_REFRESH_SECRET wajib diisi dengan string acak minimal 32 karakter di production")
		}
	}

	return cfg
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}
