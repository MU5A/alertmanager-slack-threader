package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileStore is a Store backed by a single JSON file, guarded by a mutex.
// It's intentionally simple: the data volume here (one entry per active or
// recently-resolved alert group) is small, and a file needs no extra infra
// to run. Swap in a different Store implementation if that stops being true.
type FileStore struct {
	mu   sync.Mutex
	path string
	data map[string]Thread
}

// NewFileStore loads (or creates) the JSON file at path.
func NewFileStore(path string) (*FileStore, error) {
	fs := &FileStore{path: path, data: map[string]Thread{}}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("creating store directory: %w", err)
	}

	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return fs, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading store file: %w", err)
	}
	if len(raw) == 0 {
		return fs, nil
	}
	if err := json.Unmarshal(raw, &fs.data); err != nil {
		return nil, fmt.Errorf("parsing store file: %w", err)
	}
	return fs, nil
}

// Get implements Store.
func (fs *FileStore) Get(groupKey string) (Thread, bool) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	t, ok := fs.data[groupKey]
	return t, ok
}

// Put implements Store.
func (fs *FileStore) Put(groupKey string, t Thread) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.data[groupKey] = t
	return fs.flushLocked()
}

// Prune implements Store.
func (fs *FileStore) Prune(olderThan time.Time) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	for k, t := range fs.data {
		if !t.ResolvedAt.IsZero() && t.ResolvedAt.Before(olderThan) {
			delete(fs.data, k)
		}
	}
	return fs.flushLocked()
}

// flushLocked writes fs.data to disk. Caller must hold fs.mu.
//
// Writes to a temp file and renames over the target so a crash mid-write
// can't leave a truncated/corrupt store file behind.
func (fs *FileStore) flushLocked() error {
	raw, err := json.MarshalIndent(fs.data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling store: %w", err)
	}

	tmp := fs.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("writing temp store file: %w", err)
	}
	if err := os.Rename(tmp, fs.path); err != nil {
		return fmt.Errorf("renaming store file: %w", err)
	}
	return nil
}
