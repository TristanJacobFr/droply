package config

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type RateLimit struct {
	RequestsPerSecond float64
	Burst             int
}

type HTTP struct {
	MaxStorageBytes                int64
	PublicOrigin                   string
	Address                        string
	TrustedProxies                 []string
	SecureCookies                  bool
	ReadHeaderTimeout              time.Duration
	TransferTimeout                time.Duration
	IdleTimeout                    time.Duration
	ShutdownTimeout                time.Duration
	MaxConcurrentUploads           int
	MaxUploadBytes                 int64
	Global, Upload, Auth, Download RateLimit
	RateLimitMaxKeys               int
	RateLimitCleanupInterval       time.Duration
	RateLimitMaxAge                time.Duration
}

type Config struct {
	MetricsAddress      string
	DataDir             string
	HTTP                HTTP
	DiscordClientID     string
	DiscordClientSecret string
	DiscordRedirectURI  string
	SessionDuration     time.Duration
	OAuthTimeout        time.Duration
}

func Defaults() Config {
	return Config{
		DataDir: "data",
		HTTP: HTTP{
			RateLimitMaxKeys: 10000, RateLimitCleanupInterval: time.Minute, RateLimitMaxAge: 15 * time.Minute,
			Address: ":8080", TrustedProxies: []string{"127.0.0.1", "::1"},
			ReadHeaderTimeout: 10 * time.Second, TransferTimeout: 30 * time.Minute, IdleTimeout: 60 * time.Second, ShutdownTimeout: 5 * time.Second,
			MaxConcurrentUploads: 4, MaxUploadBytes: 2 << 30, MaxStorageBytes: 20 << 30,
			Global: RateLimit{10, 30}, Upload: RateLimit{1.0 / 12, 2}, Auth: RateLimit{1.0 / 6, 3}, Download: RateLimit{0.5, 10},
		},
		SessionDuration: 30 * 24 * time.Hour,
		OAuthTimeout:    15 * time.Second,
	}
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("unable to read .env")
	}
	cfg := Defaults()
	if value := os.Getenv("DATA_DIR"); value != "" {
		cfg.DataDir = value
	}
	if value := os.Getenv("PORT"); value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("PORT must be between 1 and 65535")
		}
		cfg.HTTP.Address = ":" + value
	}
	if value, ok := os.LookupEnv("TRUSTED_PROXIES"); ok {
		cfg.HTTP.TrustedProxies = nil
		for _, proxy := range strings.Split(value, ",") {
			proxy = strings.TrimSpace(proxy)
			if proxy == "" {
				continue
			}
			if net.ParseIP(proxy) == nil {
				if _, _, err := net.ParseCIDR(proxy); err != nil {
					return Config{}, fmt.Errorf("invalid TRUSTED_PROXIES entry %q", proxy)
				}
			}
			cfg.HTTP.TrustedProxies = append(cfg.HTTP.TrustedProxies, proxy)
		}
	}
	for _, setting := range []struct {
		name   string
		target *time.Duration
	}{
		{"SESSION_DURATION", &cfg.SessionDuration}, {"OAUTH_TIMEOUT", &cfg.OAuthTimeout},
		{"READ_HEADER_TIMEOUT", &cfg.HTTP.ReadHeaderTimeout}, {"TRANSFER_TIMEOUT", &cfg.HTTP.TransferTimeout},
		{"IDLE_TIMEOUT", &cfg.HTTP.IdleTimeout}, {"SHUTDOWN_TIMEOUT", &cfg.HTTP.ShutdownTimeout},
	} {
		if value := os.Getenv(setting.name); value != "" {
			duration, err := time.ParseDuration(value)
			if err != nil || duration <= 0 {
				return Config{}, fmt.Errorf("%s must be a positive Go duration", setting.name)
			}
			*setting.target = duration
		}
	}
	if value := os.Getenv("MAX_CONCURRENT_UPLOADS"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit <= 0 {
			return Config{}, fmt.Errorf("MAX_CONCURRENT_UPLOADS must be positive")
		}
		cfg.HTTP.MaxConcurrentUploads = limit
	}
	if value := os.Getenv("MAX_UPLOAD_BYTES"); value != "" {
		limit, err := strconv.ParseInt(value, 10, 64)
		if err != nil || limit <= 0 || limit > 1<<50 {
			return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES must be between 1 and 2^50")
		}
		cfg.HTTP.MaxUploadBytes = limit
	}
	if value := os.Getenv("MAX_STORAGE_BYTES"); value != "" {
		limit, err := strconv.ParseInt(value, 10, 64)
		if err != nil || limit < 0 || limit > 1<<50 {
			return Config{}, fmt.Errorf("MAX_STORAGE_BYTES must be between 0 and 2^50")
		}
		cfg.HTTP.MaxStorageBytes = limit
	}
	for _, setting := range []struct {
		name   string
		target *RateLimit
	}{
		{"GLOBAL", &cfg.HTTP.Global}, {"UPLOAD", &cfg.HTTP.Upload}, {"AUTH", &cfg.HTTP.Auth}, {"DOWNLOAD", &cfg.HTTP.Download},
	} {
		prefix := "RATE_LIMIT_" + setting.name
		if raw := os.Getenv(prefix + "_RPS"); raw != "" {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
				return Config{}, fmt.Errorf("%s_RPS must be positive", prefix)
			}
			setting.target.RequestsPerSecond = value
		}
		if raw := os.Getenv(prefix + "_BURST"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value <= 0 {
				return Config{}, fmt.Errorf("%s_BURST must be positive", prefix)
			}
			setting.target.Burst = value
		}
	}
	if cfg.SessionDuration < time.Second {
		return Config{}, fmt.Errorf("SESSION_DURATION must be at least one second")
	}
	if cfg.HTTP.TransferTimeout > time.Duration(1<<63-1)-time.Hour {
		return Config{}, fmt.Errorf("TRANSFER_TIMEOUT is too large")
	}
	if value := os.Getenv("METRICS_ADDR"); value != "" {
		host, port, err := net.SplitHostPort(value)
		number, portErr := strconv.Atoi(port)
		if err != nil || portErr != nil || number < 1 || number > 65535 || !net.ParseIP(host).IsLoopback() {
			return Config{}, fmt.Errorf("METRICS_ADDR must be a loopback IP and port")
		}
		cfg.MetricsAddress = value
	}
	cfg.DiscordClientID = os.Getenv("DISCORD_CLIENT_ID")
	cfg.DiscordClientSecret = os.Getenv("DISCORD_CLIENT_SECRET")
	cfg.DiscordRedirectURI = os.Getenv("DISCORD_REDIRECT_URI")

	return cfg, nil
}

func (c *Config) ValidateServer() error {
	redirect, err := url.Parse(c.DiscordRedirectURI)
	if c.DiscordClientID == "" || c.DiscordClientSecret == "" || err != nil || redirect.Host == "" || redirect.User != nil || redirect.RawQuery != "" || redirect.Fragment != "" || redirect.Path != "/auth/callback/discord/" || (redirect.Scheme != "http" && redirect.Scheme != "https") {
		return fmt.Errorf("set DISCORD_CLIENT_ID, DISCORD_CLIENT_SECRET and DISCORD_REDIRECT_URI")
	}
	if redirect.Scheme == "http" && redirect.Hostname() != "localhost" && redirect.Hostname() != "127.0.0.1" && redirect.Hostname() != "::1" {
		return fmt.Errorf("DISCORD_REDIRECT_URI must use HTTPS outside localhost")
	}
	c.HTTP.SecureCookies = redirect.Scheme == "https"
	c.HTTP.PublicOrigin = redirect.Scheme + "://" + redirect.Host
	return nil
}

func (c Config) DatabasePath() string { return filepath.Join(c.DataDir, "droply.db") }
func (c Config) StoragePath() string  { return filepath.Join(c.DataDir, "files") }
