// Command alertmanager-slack-threader relays Alertmanager webhook
// notifications into Slack as threaded replies instead of one new top-level
// message per notification.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/MU5A/alertmanager-slack-threader/internal/config"
	"github.com/MU5A/alertmanager-slack-threader/internal/slackclient"
	"github.com/MU5A/alertmanager-slack-threader/internal/store"
	"github.com/MU5A/alertmanager-slack-threader/internal/webhook"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", "error", err)
		os.Exit(1)
	}

	st, err := store.NewFileStore(cfg.StorePath)
	if err != nil {
		logger.Error("store init failed", "error", err)
		os.Exit(1)
	}

	sc := slackclient.New(cfg.SlackBotToken)
	handler := webhook.NewHandler(st, sc, cfg.SlackChannel, cfg.WebhookAuthToken, logger)

	go pruneLoop(st, cfg.ResolvedRetention, logger)

	mux := http.NewServeMux()
	mux.Handle("/webhook", handler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	logger.Info("starting alertmanager-slack-threader", "addr", cfg.ListenAddr, "channel", cfg.SlackChannel)
	if err := http.ListenAndServe(cfg.ListenAddr, mux); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// pruneLoop periodically removes long-resolved entries from the store so it
// doesn't grow forever. Runs once an hour; the store itself decides what
// "long-resolved" means via retention.
func pruneLoop(st store.Store, retention time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		if err := st.Prune(time.Now().Add(-retention)); err != nil {
			logger.Warn("prune failed", "error", err)
		}
	}
}
