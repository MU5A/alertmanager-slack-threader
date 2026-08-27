// Package webhook implements the HTTP endpoint that receives Alertmanager's
// webhook_config payload (v4) and relays it into threaded Slack messages.
package webhook

import "time"

// Payload is Alertmanager's webhook receiver payload (webhook_config v4).
// See https://prometheus.io/docs/alerting/latest/configuration/#webhook_config
type Payload struct {
	Version           string            `json:"version"`
	GroupKey          string            `json:"groupKey"`
	TruncatedAlerts   int               `json:"truncatedAlerts"`
	Status            string            `json:"status"` // "firing" or "resolved"
	Receiver          string            `json:"receiver"`
	GroupLabels       map[string]string `json:"groupLabels"`
	CommonLabels      map[string]string `json:"commonLabels"`
	CommonAnnotations map[string]string `json:"commonAnnotations"`
	ExternalURL       string            `json:"externalURL"`
	Alerts            []Alert           `json:"alerts"`
}

// Alert is a single alert within a Payload.
type Alert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
	Fingerprint  string            `json:"fingerprint"`
}

// IsFiring reports whether the payload represents a firing (not resolved)
// notification.
func (p Payload) IsFiring() bool {
	return p.Status == "firing"
}
