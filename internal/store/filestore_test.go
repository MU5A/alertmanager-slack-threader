package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestFileStore_PutGet(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(filepath.Join(dir, "threads.json"))
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}

	if _, ok := fs.Get("group-a"); ok {
		t.Fatalf("expected no entry for unseen group")
	}

	want := Thread{Channel: "C123", ThreadTS: "1700000000.000100", LastStatus: "firing", AlertCount: 1}
	if err := fs.Put("group-a", want); err != nil {
		t.Fatalf("Put: %v", err)
	}

	got, ok := fs.Get("group-a")
	if !ok {
		t.Fatalf("expected entry after Put")
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestFileStore_PersistsAcrossReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "threads.json")

	fs1, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	if err := fs1.Put("group-a", Thread{Channel: "C123", ThreadTS: "111.222"}); err != nil {
		t.Fatalf("Put: %v", err)
	}

	fs2, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore (reload): %v", err)
	}
	got, ok := fs2.Get("group-a")
	if !ok {
		t.Fatalf("expected entry to survive reload")
	}
	if got.ThreadTS != "111.222" {
		t.Fatalf("got ThreadTS %q, want %q", got.ThreadTS, "111.222")
	}
}

func TestFileStore_Prune(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(filepath.Join(dir, "threads.json"))
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}

	now := time.Now()

	// Resolved long ago: should be pruned.
	if err := fs.Put("old-resolved", Thread{ResolvedAt: now.Add(-72 * time.Hour)}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	// Resolved recently: should survive.
	if err := fs.Put("recent-resolved", Thread{ResolvedAt: now.Add(-1 * time.Hour)}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	// Still firing (zero ResolvedAt): must never be pruned regardless of age.
	if err := fs.Put("still-firing", Thread{LastStatus: "firing"}); err != nil {
		t.Fatalf("Put: %v", err)
	}

	if err := fs.Prune(now.Add(-24 * time.Hour)); err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if _, ok := fs.Get("old-resolved"); ok {
		t.Errorf("expected old-resolved to be pruned")
	}
	if _, ok := fs.Get("recent-resolved"); !ok {
		t.Errorf("expected recent-resolved to survive prune")
	}
	if _, ok := fs.Get("still-firing"); !ok {
		t.Errorf("expected still-firing to survive prune regardless of age")
	}
}
