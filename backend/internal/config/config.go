package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	Port              string
	JWTSecret         string
	DatabaseURL       string
	KubeConfig        string
	AdminUser         string
	AdminPassword     string
	PrometheusURL     string
	AlertManagerURL   string
	GrafanaURL        string
	RedisURL          string
	CORSAllowOrigins  []string
	AccessTTL         time.Duration
	RefreshTTL        time.Duration
	OIDCIssuerURL     string
	OIDCClientID      string
	OIDCClientSecret  string
	OIDCRedirectURL   string
	KubeconfigSealKey string
}

func Load() Config {
	return Config{
		Port:              getEnv("PORT", "8080"),
		JWTSecret:         getEnv("JWT_SECRET", "kubepilotgo-dev-secret-change-me"),
		DatabaseURL:       getEnv("DATABASE_URL", "sqlite://data/kubepilot.db"),
		KubeConfig:        getEnv("KUBECONFIG", ""),
		AdminUser:         getEnv("ADMIN_USER", "admin"),
		AdminPassword:     getEnv("ADMIN_PASSWORD", "admin123"),
		PrometheusURL:     getEnv("PROMETHEUS_URL", "http://prometheus:9090"),
		AlertManagerURL:   getEnv("ALERTMANAGER_URL", "http://alertmanager:9093"),
		GrafanaURL:        getEnv("GRAFANA_URL", "http://grafana:3000"),
		RedisURL:          getEnv("REDIS_URL", "redis://redis:6379/0"),
		CORSAllowOrigins:  splitCSV(getEnv("CORS_ALLOW_ORIGINS", "*")),
		AccessTTL:         getDuration("ACCESS_TTL", 15*time.Minute),
		RefreshTTL:        getDuration("REFRESH_TTL", 7*24*time.Hour),
		OIDCIssuerURL:     getEnv("OIDC_ISSUER_URL", ""),
		OIDCClientID:      getEnv("OIDC_CLIENT_ID", ""),
		OIDCClientSecret:  getEnv("OIDC_CLIENT_SECRET", ""),
		OIDCRedirectURL:   getEnv("OIDC_REDIRECT_URL", ""),
		KubeconfigSealKey: getEnv("KUBECONFIG_SEAL_KEY", ""),
	}
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
