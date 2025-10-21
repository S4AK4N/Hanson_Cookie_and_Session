package session

import (
	"net/http"
	"os"
	"time"
)

// Config はセッション設定を保持します
type Config struct {
	TTL          time.Duration
	CookieName   string
	CookieDomain string
	SecureCookie bool
	SameSite     http.SameSite
}

// NewConfig は環境変数から Config を生成します
func NewConfig() *Config {
	ttl := os.Getenv("SESSION_TTL")
	if ttl == "" {
		ttl = "20m"
	}
	duration, _ := time.ParseDuration(ttl)

	cookieName := os.Getenv("COOKIE_NAME")
	if cookieName == "" {
		cookieName = "sid"
	}

	cookieDomain := os.Getenv("COOKIE_DOMAIN")
	// 空のままでいい（localhost用）

	secure := os.Getenv("SECURE_COOKIE") == "true"

	sameSite := http.SameSiteLaxMode
	if samesite := os.Getenv("SAMESITE"); samesite == "Strict" {
		sameSite = http.SameSiteStrictMode
	} else if samesite == "None" {
		sameSite = http.SameSiteNoneMode
	}

	return &Config{
		TTL:          duration,
		CookieName:   cookieName,
		CookieDomain: cookieDomain,
		SecureCookie: secure,
		SameSite:     sameSite,
	}
}
