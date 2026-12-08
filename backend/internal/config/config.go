package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	// JWTSecret signs tokens; empty means a random one kept in the database.
	JWTSecret     string
	AdminUsername string
	AdminPassword string
	StaticDir     string
	CORSOrigins   []string
	// Timezone decides where a "day" starts in reports and shift summaries.
	Timezone string
	DemoData bool
	// TLS: phone browsers only allow the camera (barcode scanning) over https.
	TLSCertFile string
	TLSKeyFile  string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:          env("PORT", "9098"),
		DatabaseURL:   env("DATABASE_URL", "postgres://dokon:dokon@localhost:5441/dokon?sslmode=disable"),
		JWTSecret:     env("JWT_SECRET", ""),
		AdminUsername: env("ADMIN_USERNAME", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", "secret"),
		StaticDir:     env("STATIC_DIR", ""),
		CORSOrigins:   splitList(env("CORS_ORIGINS", "http://localhost:5174")),
		Timezone:      env("TIMEZONE", "Asia/Tashkent"),
		DemoData:      env("DEMO_DATA", "false") == "true",
		TLSCertFile:   env("TLS_CERT_FILE", ""),
		TLSKeyFile:    env("TLS_KEY_FILE", ""),
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
