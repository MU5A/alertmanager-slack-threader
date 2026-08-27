package webhook

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MU5A/alertmanager-slack-threader/internal/store"
)

// memStore is a minimal in-memory store.Store for tests, avoiding file I/O.
type memStore struct {
	data map[string]store.Thread
}

func newMemStore() *memStore { return &memStore{data: map[string]store.Thread{}} }

func (m *memStore) Get(groupKey string) (store.Thread, bool) {
	t, ok := m.data[groupKey]
	return t, ok
}

func (m *memStore) Put(groupKey string, t store.Thread) error {
	m.data[groupKey] = t
	return nil
}

func (m *memStore) Prune(olderThan time.Time) error { return nil }

// fakeSlack records calls instead of hitting the network.
type fakeSlack struct {
	newCalls   []string // channel+text of PostNew calls
	replyCalls []string // channel+threadTS+text of PostReply calls
	nextTS     string
}

func (f *fakeSlack) PostNew(channel, text string) (string, error) {
	f.newCalls = append(f.newCalls, channel+"|"+text)
	if f.nextTS == "" {
		f.nextTS = "1700000000.000100"
	}
	return f.nextTS, nil
}

func (f *fakeSlack) PostReply(channel, threadTS, text string) error {
	f.replyCalls = append(f.replyCalls, channel+"|"+threadTS+"|"+text)
	return nil
}

func firingPayload(groupKey string, n int) Payload {
	alerts := make([]Alert, n)
	for i := range alerts {
		alerts[i] = Alert{Status: "firing"}
	}
	return Payload{
		Version:      "4",
		GroupKey:     groupKey,
		Status:       "firing",
		Receiver:     "slack-threader",
		GroupLabels:  map[string]string{"alertname": "HighErrorRate"},
		CommonLabels: map[string]string{"alertname": "HighErrorRate", "severity": "critical"},
		Alerts:       alerts,
	}
}

func TestHandler_FirstFiring_PostsNewMessage(t *testing.T) {
	st := newMemStore()
	sl := &fakeSlack{}
	h := NewHandler(st, sl, "C123", "", nil)

	if err := h.relay(firingPayload("group-a", 1)); err != nil {
		t.Fatalf("relay: %v", err)
	}

	if len(sl.newCalls) != 1 {
		t.Fatalf("expected 1 new-message call, got %d", len(sl.newCalls))
	}
	if len(sl.replyCalls) != 0 {
		t.Fatalf("expected 0 reply calls, got %d", len(sl.replyCalls))
	}

	th, ok := st.Get("group-a")
	if !ok {
		t.Fatalf("expected store entry after first firing")
	}
	if th.LastStatus != "firing" {
		t.Errorf("LastStatus = %q, want firing", th.LastStatus)
	}
}

func TestHandler_RepeatFiring_RepliesInThread(t *testing.T) {
	st := newMemStore()
	sl := &fakeSlack{}
	h := NewHandler(st, sl, "C123", "", nil)

	if err := h.relay(firingPayload("group-a", 1)); err != nil {
		t.Fatalf("relay 1: %v", err)
	}
	if err := h.relay(firingPayload("group-a", 3)); err != nil {
		t.Fatalf("relay 2: %v", err)
	}

	if len(sl.newCalls) != 1 {
		t.Fatalf("expected exactly 1 new-message call across both deliveries, got %d", len(sl.newCalls))
	}
	if len(sl.replyCalls) != 1 {
		t.Fatalf("expected exactly 1 reply call, got %d", len(sl.replyCalls))
	}

	th, _ := st.Get("group-a")
	if th.AlertCount != 3 {
		t.Errorf("AlertCount = %d, want 3", th.AlertCount)
	}
}

func TestHandler_Resolved_RepliesAndMarksResolved(t *testing.T) {
	st := newMemStore()
	sl := &fakeSlack{}
	h := NewHandler(st, sl, "C123", "", nil)

	if err := h.relay(firingPayload("group-a", 2)); err != nil {
		t.Fatalf("relay firing: %v", err)
	}

	resolved := firingPayload("group-a", 2)
	resolved.Status = "resolved"
	for i := range resolved.Alerts {
		resolved.Alerts[i].Status = "resolved"
	}
	if err := h.relay(resolved); err != nil {
		t.Fatalf("relay resolved: %v", err)
	}

	th, _ := st.Get("group-a")
	if th.LastStatus != "resolved" {
		t.Errorf("LastStatus = %q, want resolved", th.LastStatus)
	}
	if th.ResolvedAt.IsZero() {
		t.Errorf("expected ResolvedAt to be set")
	}
}

func TestHandler_DifferentGroups_DoNotShareThread(t *testing.T) {
	st := newMemStore()
	sl := &fakeSlack{}
	h := NewHandler(st, sl, "C123", "", nil)

	if err := h.relay(firingPayload("group-a", 1)); err != nil {
		t.Fatalf("relay a: %v", err)
	}
	if err := h.relay(firingPayload("group-b", 1)); err != nil {
		t.Fatalf("relay b: %v", err)
	}

	if len(sl.newCalls) != 2 {
		t.Fatalf("expected 2 distinct new-message calls for 2 groups, got %d", len(sl.newCalls))
	}
}

func TestServeHTTP_RejectsNonPost(t *testing.T) {
	h := NewHandler(newMemStore(), &fakeSlack{}, "C123", "", nil)
	req := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestServeHTTP_RejectsBadAuth(t *testing.T) {
	h := NewHandler(newMemStore(), &fakeSlack{}, "C123", "secret-token", nil)
	body, _ := json.Marshal(firingPayload("group-a", 1))
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer wrong-token")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestServeHTTP_AcceptsCorrectAuth(t *testing.T) {
	h := NewHandler(newMemStore(), &fakeSlack{}, "C123", "secret-token", nil)
	body, _ := json.Marshal(firingPayload("group-a", 1))
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret-token")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestServeHTTP_RejectsMalformedJSON(t *testing.T) {
	h := NewHandler(newMemStore(), &fakeSlack{}, "C123", "", nil)
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader([]byte("not json")))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestFormatMessage_FiringAndResolved(t *testing.T) {
	firing := formatMessage(firingPayload("group-a", 2))
	if !strings.Contains(firing, "🔥") || !strings.Contains(firing, "HighErrorRate") {
		t.Errorf("firing message missing expected content: %q", firing)
	}

	resolved := firingPayload("group-a", 2)
	resolved.Status = "resolved"
	got := formatMessage(resolved)
	if !strings.Contains(got, "✅") {
		t.Errorf("resolved message missing checkmark: %q", got)
	}
}
