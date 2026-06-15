package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	DatabasePath     string
	Token            string
	Development      bool
	LeaseDuration    time.Duration
	SchedulerEvery   time.Duration
	RetentionEvery   time.Duration
	SuccessRetention time.Duration
	FailureRetention time.Duration
	MaxPayloadBytes  int64
	MaxResultBytes   int64
	RetryBase        time.Duration
	RetryMax         time.Duration
	UIEnabled        bool
	PublicURL        string
	SessionTTL       time.Duration
	SetupTokenTTL    time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Addr:             env("QLYTT_ADDR", "127.0.0.1:8787"),
		DatabasePath:     env("QLYTT_DATABASE", filepath.Join("data", "qlytt.db")),
		Token:            os.Getenv("QLYTT_TOKEN"),
		Development:      envBool("QLYTT_DEV", false),
		LeaseDuration:    envDuration("QLYTT_LEASE_DURATION", 30*time.Second),
		SchedulerEvery:   envDuration("QLYTT_SCHEDULER_INTERVAL", time.Second),
		RetentionEvery:   envDuration("QLYTT_RETENTION_INTERVAL", time.Hour),
		SuccessRetention: envDuration("QLYTT_SUCCESS_RETENTION", 7*24*time.Hour),
		FailureRetention: envDuration("QLYTT_FAILURE_RETENTION", 30*24*time.Hour),
		MaxPayloadBytes:  envInt64("QLYTT_MAX_PAYLOAD_BYTES", 256*1024),
		MaxResultBytes:   envInt64("QLYTT_MAX_RESULT_BYTES", 256*1024),
		RetryBase:        envDuration("QLYTT_RETRY_BASE", time.Second),
		RetryMax:         envDuration("QLYTT_RETRY_MAX", 15*time.Minute),
		UIEnabled:        envBool("QLYTT_UI_ENABLED", false),
		PublicURL:        strings.TrimRight(os.Getenv("QLYTT_PUBLIC_URL"), "/"),
		SessionTTL:       envDuration("QLYTT_SESSION_TTL", 12*time.Hour),
		SetupTokenTTL:    envDuration("QLYTT_SETUP_TOKEN_TTL", 24*time.Hour),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.LeaseDuration <= 0 || c.SchedulerEvery <= 0 {
		return errors.New("lease duration and scheduler interval must be positive")
	}
	if c.MaxPayloadBytes <= 0 || c.MaxResultBytes <= 0 {
		return errors.New("payload and result limits must be positive")
	}
	if c.SessionTTL <= 0 || c.SetupTokenTTL <= 0 {
		return errors.New("session and setup token TTLs must be positive")
	}
	if c.UIEnabled {
		if c.PublicURL == "" {
			return errors.New("QLYTT_PUBLIC_URL is required when QLYTT_UI_ENABLED=true")
		}
		parsed, err := url.Parse(c.PublicURL)
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return errors.New("QLYTT_PUBLIC_URL must be an absolute http or https URL")
		}
		if parsed.Scheme != "https" && !isLoopback(parsed.Hostname()) {
			return errors.New("QLYTT_PUBLIC_URL must use https outside localhost")
		}
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return fmt.Errorf("invalid QLYTT_ADDR: %w", err)
	}
	if c.Token == "" && !c.Development && !isLoopback(host) {
		return errors.New("QLYTT_TOKEN is required for non-loopback binds unless QLYTT_DEV=true")
	}
	return nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	return err == nil && parsed
}

func envInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
