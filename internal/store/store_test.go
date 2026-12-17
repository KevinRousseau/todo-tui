package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLoadCreatesMissingFileEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	s := New(path)

	o, err := s.Load()

	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(o.Items) != 0 {
		t.Errorf("Load of missing file = %d items, want 0", len(o.Items))
	}
	if got := readFile(t, path); got != "" {
		t.Errorf("created file = %q, want empty", got)
	}
}

func TestLoadReadsItems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	writeFile(t, path, "- [ ] a\n  - [x] b\n")

	o, err := New(path).Load()

	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := outline.Format(o); got != "- [ ] a\n  - [x] b\n" {
		t.Errorf("Load = %q", got)
	}
}

func TestWriteStoresOutlineAndIsNotSeenAsChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todo.md")
	writeFile(t, path, "- [ ] a\n")
	s := New(path)
	o, _ := s.Load()
	o.Toggle(outline.Path{0})

	if err := s.Write(o); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if got := readFile(t, path); got != "- [x] a\n" {
		t.Errorf("file = %q, want %q", got, "- [x] a\n")
	}
	if s.Changed() {
		t.Error("Changed() = true after own Write, want false")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("dir has %d entries, want only todo.md (no temp files left)", len(entries))
	}
}

func TestWriteRefusesWhenFileChangedExternally(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	writeFile(t, path, "- [ ] a\n")
	s := New(path)
	o, _ := s.Load()
	writeFile(t, path, "- [ ] a\n- [ ] external\n")

	err := s.Write(o)

	if !errors.Is(err, ErrConflict) {
		t.Errorf("Write = %v, want ErrConflict", err)
	}
	if got := readFile(t, path); got != "- [ ] a\n- [ ] external\n" {
		t.Errorf("file = %q, external content must stay", got)
	}
}

func TestChangedDetectsExternalWriteUntilReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	writeFile(t, path, "- [ ] a\n")
	s := New(path)
	s.Load()

	writeFile(t, path, "- [ ] b\n")
	if !s.Changed() {
		t.Error("Changed() = false after external write, want true")
	}
	s.Load()
	if s.Changed() {
		t.Error("Changed() = true after Load, want false")
	}
}

func TestWriteThroughSymlinkKeepsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	link := filepath.Join(dir, "todo.md")
	writeFile(t, target, "- [ ] a\n")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	s := New(link)
	o, _ := s.Load()
	o.Toggle(outline.Path{0})

	if err := s.Write(o); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("todo.md is no longer a symlink (err %v)", err)
	}
	if got := readFile(t, target); got != "- [x] a\n" {
		t.Errorf("target = %q, want %q", got, "- [x] a\n")
	}
}

func TestWriteKeepsFileMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	writeFile(t, path, "- [ ] a\n")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(path)
	o, _ := s.Load()

	if err := s.Write(o); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
	}
}

func TestAppend(t *testing.T) {
	tests := []struct {
		name, before, text, want string
	}{
		{"to file ending in newline", "- [ ] a\n", "ask Jan", "- [ ] a\n- [ ] ask Jan\n"},
		{"to file without final newline", "- [ ] a", "ask Jan", "- [ ] a\n- [ ] ask Jan\n"},
		{"to empty file", "", "ask Jan", "- [ ] ask Jan\n"},
		{"newlines become spaces", "", "line 1\nline 2", "- [ ] line 1 line 2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "todo.md")
			writeFile(t, path, tt.before)

			if err := Append(path, tt.text); err != nil {
				t.Fatalf("Append: %v", err)
			}

			if got := readFile(t, path); got != tt.want {
				t.Errorf("file = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAppendCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")

	if err := Append(path, "a"); err != nil {
		t.Fatalf("Append: %v", err)
	}

	if got := readFile(t, path); got != "- [ ] a\n" {
		t.Errorf("file = %q", got)
	}
}
