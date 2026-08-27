package webhook

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/MU5A/alertmanager-slack-threader/internal/slackclient"
	"github.com/MU5A/alertmanager-slack-threader/internal/store"
)

// Handler relays Alertmanager webhook deliveries into threaded Slack
// messages: the first notification for an alert group posts a new message,
// every subsequent notification for that same group (more alerts firing, or
// the group resolving) replies into that message's thread.
type Handler struct {
	Store     store.Store
	Slack     slackclient.Poster
	Channel   string
	AuthToken string // optional; empty disables auth
	Logger    *slog.Logger
	nowFunc   func() time.Time
}

// NewHandler constructs a Handler with sane defaults for optional fields.
func NewHandler(st store.Store, sc slackclient.Poster, channel, authToken string, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		Store:     st,
		Slack:     sc,
		Channel:   channel,
		AuthToken: authToken,
		Logger:    logger,
		nowFunc:   time.Now,
	}
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !h.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var p Payload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.relay(p); err != nil {
		h.Logger.Error("relay failed", "groupKey", p.GroupKey, "error", err)
		http.Error(w, "relay failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) authorized(r *http.Request) bool {
	if h.AuthToken == "" {
		return true
	}
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return subtle.ConstantTimeCompare([]byte(got), []byte(h.AuthToken)) == 1
}

// relay posts or updates the Slack thread for p's alert group.
func (h *Handler) relay(p Payload) error {
	text := formatMessage(p)
	now := h.now()

	existing, ok := h.Store.Get(p.GroupKey)
	if !ok {
		threadTS, err := h.Slack.PostNew(h.Channel, text)
		if err != nil {
			return fmt.Errorf("posting new message: %w", err)
		}
		return h.Store.Put(p.GroupKey, store.Thread{
			Channel:     h.Channel,
			ThreadTS:    threadTS,
			LastStatus:  p.Status,
			AlertCount:  len(p.Alerts),
			FirstSeen:   now,
			LastUpdated: now,
			ResolvedAt:  resolvedAt(p, now),
		})
	}

	if err := h.Slack.PostReply(existing.Channel, existing.ThreadTS, text); err != nil {
		return fmt.Errorf("posting thread reply: %w", err)
	}
	existing.LastStatus = p.Status
	existing.AlertCount = len(p.Alerts)
	existing.LastUpdated = now
	if r := resolvedAt(p, now); !r.IsZero() {
		existing.ResolvedAt = r
	}
	return h.Store.Put(p.GroupKey, existing)
}

func resolvedAt(p Payload, now time.Time) time.Time {
	if p.IsFiring() {
		return time.Time{}
	}
	return now
}

func (h *Handler) now() time.Time {
	if h.nowFunc != nil {
		return h.nowFunc()
	}
	return time.Now()
}

// formatMessage builds a compact, human-readable Slack message for a
// notification. Firing groups lead with 🔥, resolved groups with ✅.
func formatMessage(p Payload) string {
	icon := "🔥"
	verb := "firing"
	if !p.IsFiring() {
		icon = "✅"
		verb = "resolved"
	}

	name := p.GroupLabels["alertname"]
	if name == "" {
		name = p.CommonLabels["alertname"]
	}
	if name == "" {
		name = "alert group"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s *%s* %s (%d alert", icon, name, verb, len(p.Alerts))
	if len(p.Alerts) != 1 {
		b.WriteString("s")
	}
	b.WriteString(")")

	if sev := p.CommonLabels["severity"]; sev != "" {
		fmt.Fprintf(&b, ", severity: `%s`", sev)
	}
	if summary := p.CommonAnnotations["summary"]; summary != "" {
		fmt.Fprintf(&b, "\n%s", summary)
	}
	if p.ExternalURL != "" {
		fmt.Fprintf(&b, "\n<%s|View in Alertmanager>", p.ExternalURL)
	}

	return b.String()
}
