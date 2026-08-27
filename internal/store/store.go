// Package store persists the mapping from an Alertmanager alert group to the
// Slack thread it's being relayed into, so repeat notifications for the same
// group land as replies instead of new top-level messages.
package store

import "time"

// Thread is what we remember about one alert group's Slack thread.
type Thread struct {
	Channel     string    `json:"channel"`
	ThreadTS    string    `json:"thread_ts"`
	LastStatus  string    `json:"last_status"` // "firing" or "resolved"
	AlertCount  int       `json:"alert_count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastUpdated time.Time `json:"last_updated"`
	ResolvedAt  time.Time `json:"resolved_at,omitempty"`
}

// Store maps an Alertmanager groupKey to the Thread relaying it.
//
// Implementations must be safe for concurrent use, webhook deliveries can
// overlap.
type Store interface {
	// Get returns the Thread for groupKey, or ok=false if none exists yet.
	Get(groupKey string) (t Thread, ok bool)

	// Put creates or updates the Thread for groupKey.
	Put(groupKey string, t Thread) error

	// Prune removes entries resolved before the given cutoff, so the store
	// doesn't grow forever. Entries with a zero ResolvedAt (still firing)
	// are never pruned.
	Prune(olderThan time.Time) error
}
