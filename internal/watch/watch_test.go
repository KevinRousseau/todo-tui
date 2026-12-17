package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const timeout = time.Second

func newFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte("- [ ] a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func startWatcher(t *testing.T, path string) *Watcher {
	t.Helper()
	w, err := New(path)
	if err != nil {
		t.Fatalf("New(%q): %v", path, err)
	}
	t.Cleanup(func() { w.Close() })
	return w
}

func expectEvent(t *testing.T, w *Watcher, what string) {
	t.Helper()
	select {
	case <-w.Events:
	case <-time.After(timeout):
		t.Fatalf("no event within %v after %s", timeout, what)
	}
}

func replaceViaRename(t *testing.T, path, content string) {
	t.Helper()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

func TestEventOnWriteInPlace(t *testing.T) {
	path := newFile(t)
	w := startWatcher(t, path)

	if err := os.WriteFile(path, []byte("- [ ] b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	expectEvent(t, w, "write in place")
}

func TestFollowsFileReplacedViaRename(t *testing.T) {
	path := newFile(t)
	w := startWatcher(t, path)

	replaceViaRename(t, path, "- [ ] b\n")
	expectEvent(t, w, "replace via rename")

	if err := os.WriteFile(path, []byte("- [ ] c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectEvent(t, w, "write to the replacing file")
}

func TestFollowsFileDeletedAndRecreated(t *testing.T) {
	path := newFile(t)
	w := startWatcher(t, path)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	drain(w)
	if err := os.WriteFile(path, []byte("- [ ] b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectEvent(t, w, "recreate")

	drain(w)
	if err := os.WriteFile(path, []byte("- [ ] c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectEvent(t, w, "write to the recreated file")
}

func TestWatchesFileThatDoesNotExistYet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	w := startWatcher(t, path)

	if err := os.WriteFile(path, []byte("- [ ] a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	expectEvent(t, w, "create")
}

func TestCloseStopsWatcher(t *testing.T) {
	w := startWatcher(t, newFile(t))

	done := make(chan struct{})
	go func() {
		w.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(timeout):
		t.Fatal("Close did not return")
	}
	for range w.Events { // the channel must be closed
	}
}

// drain discards events that are already pending.
func drain(w *Watcher) {
	for {
		select {
		case <-w.Events:
		default:
			return
		}
	}
}
