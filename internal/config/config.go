package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Server
	Host string
	Port string

	// JWT
	JWTSecret     string
	JWTExpiration time.Duration

	// TURN
	TURNServerURL string
	TURNUsername  string
	TURNPassword  string
	TURNRealm     string
	TURNTTL       time.Duration

	// Push (FCM/APNs)
	FCMKey       string
	APNsKeyID    string
	APNsTeamID   string
	APNsBundleID string
	APNsKeyPath  string

	// Logging
	LogLevel string
}

func Load() *Config {
	cfg := &Config{
		Host:          getEnv("HOST", "0.0.0.0"),
		Port:          getEnv("PORT", "8080"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiration: getDurationEnv("JWT_EXPIRATION", 24*time.Hour),

		TURNServerURL: getEnv("TURN_SERVER_URL", "turn:localhost:3478"),
		TURNUsername:  getEnv("TURN_USERNAME", "callgate"),
		TURNPassword:  getEnv("TURN_PASSWORD", "callgate-secret"),
		TURNRealm:     getEnv("TURN_REALM", "callgate"),
		TURNTTL:       getDurationEnv("TURN_TTL", 24*time.Hour),

		FCMKey:       getEnv("FCM_KEY", ""),
		APNsKeyID:    getEnv("APNS_KEY_ID", ""),
		APNsTeamID:   getEnv("APNS_TEAM_ID", ""),
		APNsBundleID: getEnv("APNS_BUNDLE_ID", ""),
		APNsKeyPath:  getEnv("APNS_KEY_PATH", ""),

		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getDurationEnv(key string, defaultVal time.Duration) time.Duration {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return time.Duration(val) * time.Second
}
