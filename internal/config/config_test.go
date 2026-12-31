package config

import (
	"testing"
	"time"
)

func TestLoadConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATA_DIR", "/tmp/droply-test")
	t.Setenv("PORT", "9091")
	t.Setenv("MAX_UPLOAD_BYTES", "1024")
	t.Setenv("MAX_STORAGE_BYTES", "4096")
	t.Setenv("MAX_CONCURRENT_UPLOADS", "2")
	t.Setenv("SESSION_DURATION", "2h")
	t.Setenv("RATE_LIMIT_AUTH_RPS", "2")
	t.Setenv("RATE_LIMIT_AUTH_BURST", "4")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8")
	t.Setenv("METRICS_ADDR", "127.0.0.1:9090")
	t.Setenv("DISCORD_CLIENT_ID", "test")
	t.Setenv("DISCORD_CLIENT_SECRET", "test")
	t.Setenv("DISCORD_REDIRECT_URI", "https://droply.test/auth/callback/discord/")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServer(); err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Address != ":9091" || cfg.HTTP.MaxUploadBytes != 1024 || cfg.HTTP.MaxStorageBytes != 4096 || cfg.HTTP.MaxConcurrentUploads != 2 || cfg.SessionDuration != 2*time.Hour || cfg.HTTP.Auth.Burst != 4 || cfg.HTTP.Auth.RequestsPerSecond != 2 || len(cfg.HTTP.TrustedProxies) != 2 || cfg.HTTP.PublicOrigin != "https://droply.test" || !cfg.HTTP.SecureCookies || cfg.MetricsAddress != "127.0.0.1:9090" {
		t.Fatalf("configuration was not applied")
	}
	if cfg.DatabasePath() != "/tmp/droply-test/droply.db" || cfg.StoragePath() != "/tmp/droply-test/files" {
		t.Fatal("incorrect data paths")
	}
}

func TestRejectInvalidConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, setting := range []struct{ key, value string }{
		{"PORT", "invalid"}, {"MAX_UPLOAD_BYTES", "0"}, {"MAX_STORAGE_BYTES", "-1"}, {"SESSION_DURATION", "1ms"}, {"TRUSTED_PROXIES", "invalid"}, {"METRICS_ADDR", "0.0.0.0:9090"}, {"RATE_LIMIT_AUTH_RPS", "NaN"},
	} {
		t.Run(setting.key, func(t *testing.T) {
			t.Setenv(setting.key, setting.value)
			if _, err := Load(); err == nil {
				t.Fatalf("accepted invalid %s", setting.key)
			}
		})
	}
	cfg := Defaults()
	cfg.DiscordClientID, cfg.DiscordClientSecret = "test", "test"
	cfg.DiscordRedirectURI = "http://droply.test/auth/callback/discord/"
	if err := cfg.ValidateServer(); err == nil {
		t.Fatal("accepted insecure public OAuth redirect")
	}
	cfg.DiscordRedirectURI = "http://localhost:8080/auth/callback/discord/"
	if err := cfg.ValidateServer(); err != nil {
		t.Fatal(err)
	}
}
