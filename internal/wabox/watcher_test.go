package wabox

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcherSignalsOnWrite(t *testing.T) {
	dir := t.TempDir()
	w, err := NewWatcher(dir)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	if w == nil {
		t.Fatal("expected a watcher for an existing dir")
	}
	defer w.Close()

	// Simulate a message landing in the watched directory.
	if err := os.WriteFile(filepath.Join(dir, "abc.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	select {
	case <-w.C():
		// got the debounced signal
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for a change signal")
	}
}

func TestWatcherNoWatchablePaths(t *testing.T) {
	w, err := NewWatcher("", "/nonexistent/wabox/path/xyz")
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	if w != nil {
		w.Close()
		t.Fatal("expected nil watcher when nothing is watchable")
	}
	// Nil watcher must be safe to use.
	if w.C() != nil {
		t.Error("nil watcher C() should be nil")
	}
	if err := w.Close(); err != nil {
		t.Errorf("nil watcher Close() = %v", err)
	}
}

func TestWatcherDebouncesBurst(t *testing.T) {
	dir := t.TempDir()
	w, err := NewWatcher(dir)
	if err != nil || w == nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	defer w.Close()

	// A burst of writes should collapse toward a single signal.
	for i := 0; i < 5; i++ {
		os.WriteFile(filepath.Join(dir, "f.json"), []byte("x"), 0o644)
	}
	select {
	case <-w.C():
	case <-time.After(2 * time.Second):
		t.Fatal("no signal after burst")
	}
	// No second signal should be waiting immediately after the first drains.
	select {
	case <-w.C():
		t.Error("burst was not coalesced into a single signal")
	case <-time.After(50 * time.Millisecond):
	}
}
