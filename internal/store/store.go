// Package store reads and writes the todo list on disk: atomically, with
// conflict detection, and without breaking symlinks.
package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

// ErrConflict means the file was changed by someone else since the last Load
// or Write.
var ErrConflict = errors.New("file changed by someone else")

// stamp identifies a version of the file.
type stamp struct {
	mtime int64 // ns
	size  int64
}

func statStamp(path string) (stamp, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return stamp{}, err
	}
	return stamp{fi.ModTime().UnixNano(), fi.Size()}, nil
}

// Store is the todo list at one path.
type Store struct {
	path  string
	known stamp // the version after the last Load or Write
}

// New returns a Store for path. It does no I/O yet.
func New(path string) *Store { return &Store{path: path} }

// Path returns the path of the file.
func (s *Store) Path() string { return s.path }

// Load reads the file. If it does not exist, it is created empty.
func (s *Store) Load() (*outline.Outline, error) {
	if _, err := os.Stat(s.path); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(s.path, nil, 0o644); err != nil {
			return nil, fmt.Errorf("create: %w", err)
		}
	}
	// Read until the version before and after reading is the same, so the
	// stored stamp belongs to the content we read. After ten attempts we take
	// the last read; Changed will then simply report a change next time.
	for attempt := 1; ; attempt++ {
		before, err := statStamp(s.path)
		if err != nil {
			return nil, fmt.Errorf("load: %w", err)
		}
		data, err := os.ReadFile(s.path)
		if err != nil {
			return nil, fmt.Errorf("load: %w", err)
		}
		after, err := statStamp(s.path)
		if err != nil {
			return nil, fmt.Errorf("load: %w", err)
		}
		if before == after || attempt == 10 {
			s.known = before
			return outline.Parse(string(data)), nil
		}
	}
}

// Changed reports whether the file changed since the last Load or Write.
func (s *Store) Changed() bool {
	st, err := statStamp(s.path)
	return err != nil || st != s.known
}

// Write saves o atomically: to a temporary file in the same directory, fsync,
// then rename. If the path is a symlink, its target is replaced and the
// symlink stays. If the file changed since the last Load or Write, Write
// writes nothing and returns ErrConflict.
func (s *Store) Write(o *outline.Outline) error {
	if s.Changed() {
		return ErrConflict
	}
	target, err := filepath.EvalSymlinks(s.path)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	mode := fs.FileMode(0o644)
	if fi, err := os.Stat(target); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".todo-*.tmp")
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	defer os.Remove(tmp.Name()) // fails silently after a successful rename
	if _, err := tmp.WriteString(outline.Format(o)); err != nil {
		tmp.Close()
		return fmt.Errorf("write: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return fmt.Errorf("write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	s.known, err = statStamp(s.path)
	return err
}

// Append adds text as an open top-level item at the bottom. Line breaks in
// text become spaces. If the file does not exist, it is created.
func Append(path, text string) error {
	text = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("append: %w", err)
	}
	defer f.Close()
	line := "- [ ] " + text + "\n"
	if fi, err := f.Stat(); err == nil && fi.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, fi.Size()-1); err == nil && last[0] != '\n' {
			line = "\n" + line
		}
	}
	if _, err := f.WriteString(line); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	return f.Close()
}
