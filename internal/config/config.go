package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the configuration settings for the application.
type Config struct {
	Port			  string
	DatabaseURL	      string
	SessionTTL		time.Duration
	CookieName	  string
	CookieSecure	  bool
	CookieDomain	  string
	BcryptCost	  int
	DevMode		  bool
}


// LoadConfig reads configuration from environment variables and returns a Config struct.
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db := os.Getenv("DATABASE_URL")

	ttlStr := os.Getenv("SESSION_TTL")
	if ttlStr == "" {
		ttlStr = "168h" // default to 1 hour
	}

	ttl, _ := time.ParseDuration(ttlStr)

	cookieName := os.Getenv("COOKIE_NAME")
	if cookieName == "" {
		cookieName = "session"
	}

	cookieName := os.Getenv("COOKIE_NAME")
	if cookieName == "" {
		cookieName = "session"
	}

	cookieDomain := os.Getenv("COOKIE_DOMAIN")

	bcryptCost := 12

	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			bcryptCost = n
		}		
	}

	dev := false
	if os.Getenv("DEV_MODE") == "true" {
		dev = true
	}

	cookieSecure := !dev

	return &Config{
		Port:         port,
		DatabaseURL:  db,
		SessionTTL:   ttl,
		CookieName:   cookieName,
		CookieSecure: cookieSecure,
		CookieDomain: cookieDomain,
		BcryptCost:   bcryptCost,
		DevMode:      dev,
	}

}