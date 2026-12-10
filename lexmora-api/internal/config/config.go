package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	JWTSecret           string
	DatabasePath        string
	StaticDir           string
	CorsOrigins         []string
	AdminEmail          string
	AdminFirstName      string
	AdminLastName       string
	AdminPassword       string
	OpenRouterHTTPProxy string
	// OAuth providers. Empty client ID/secret disables that provider.
	GoogleClientID        string
	GoogleClientSecret    string
	MicrosoftClientID     string
	MicrosoftClientSecret string
	MicrosoftTenant       string
	// PublicBaseURL is the externally reachable API origin used to build
	// OAuth redirect URIs, e.g. https://lexmora.example.com. Empty = derive
	// from the incoming request (same-origin deployments).
	PublicBaseURL string
	// FrontendURL is where the OAuth callback redirects the browser after
	// sign-in, e.g. https://lexmora.example.com/lexmora. Empty = derive from
	// the incoming request.
	FrontendURL string
	// TrustedProxies lists proxy IPs/CIDRs whose X-Forwarded-For header Gin
	// may trust when resolving the client IP stored at login. "none" trusts
	// no proxy (always the TCP peer). Empty keeps Gin's default (trust all),
	// which is only safe when the API is reachable solely through the proxy
	// (the T3/HAProxy topology) — set it whenever the port is exposed directly.
	TrustedProxies string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                  getEnv("PORT", "8080"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		DatabasePath:          getEnv("DATABASE_PATH", "lexmora.db"),
		StaticDir:             os.Getenv("STATIC_DIR"),
		CorsOrigins:           splitList(getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:8082,http://127.0.0.1:8082")),
		AdminEmail:            getEnv("ADMIN_EMAIL", "admin@lexmora.local"),
		AdminFirstName:        getEnv("ADMIN_FIRST_NAME", "admin"),
		AdminLastName:         getEnv("ADMIN_LAST_NAME", "admin"),
		AdminPassword:         getEnv("ADMIN_PASSWORD", "admin@lexmora.local"),
		OpenRouterHTTPProxy:   os.Getenv("OPENROUTER_HTTP_PROXY"),
		GoogleClientID:        strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GoogleClientSecret:    strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		MicrosoftClientID:     strings.TrimSpace(os.Getenv("MICROSOFT_CLIENT_ID")),
		MicrosoftClientSecret: strings.TrimSpace(os.Getenv("MICROSOFT_CLIENT_SECRET")),
		MicrosoftTenant:       getEnv("MICROSOFT_TENANT", "common"),
		PublicBaseURL:         strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		FrontendURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/"),
		TrustedProxies:        strings.TrimSpace(os.Getenv("TRUSTED_PROXIES")),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
