package config

import (
	"testing"
	"time"
)

func TestLoad_RequiresBotToken(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "C123")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error when SLACK_BOT_TOKEN is unset")
	}
}

func TestLoad_RequiresChannel(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-test")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error when SLACK_DEFAULT_CHANNEL is unset")
	}
}

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-test")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "C123")
	t.Setenv("LISTEN_ADDR", "")
	t.Setenv("STORE_PATH", "")
	t.Setenv("RESOLVED_RETENTION", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("ListenAddr = %q, want :8080", cfg.ListenAddr)
	}
	if cfg.StorePath != "./data/threads.json" {
		t.Errorf("StorePath = %q, want ./data/threads.json", cfg.StorePath)
	}
	if cfg.ResolvedRetention != 72*time.Hour {
		t.Errorf("ResolvedRetention = %v, want 72h", cfg.ResolvedRetention)
	}
}

func TestLoad_CustomRetention(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-test")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "C123")
	t.Setenv("RESOLVED_RETENTION", "24h")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ResolvedRetention != 24*time.Hour {
		t.Errorf("ResolvedRetention = %v, want 24h", cfg.ResolvedRetention)
	}
}

func TestLoad_InvalidRetention(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-test")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "C123")
	t.Setenv("RESOLVED_RETENTION", "not-a-duration")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for invalid RESOLVED_RETENTION")
	}
}
