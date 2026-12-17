// Package watch reports changes to one file through kqueue, without polling.
package watch

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"syscall"
)

const fileEvents = syscall.NOTE_WRITE | syscall.NOTE_EXTEND | syscall.NOTE_DELETE | syscall.NOTE_RENAME

// Watcher follows one path. When the file is replaced (atomic save) or
// removed, it follows the new file at the same path. While the path does not
// exist, it watches the directory until the file appears.
type Watcher struct {
	// Events receives a value after each change. Changes in quick succession
	// are coalesced. The channel is closed after Close.
	Events <-chan struct{}

	events    chan struct{}
	path      string
	kq        int
	wake      [2]int // pipe that Close uses to stop the loop
	fd        int    // the file or directory being watched
	inDir     bool   // true if fd is the directory
	closeOnce sync.Once
	done      chan struct{}
}

// New starts watching path.
func New(path string) (*Watcher, error) {
	kq, err := syscall.Kqueue()
	if err != nil {
		return nil, fmt.Errorf("kqueue: %w", err)
	}
	events := make(chan struct{}, 1)
	w := &Watcher{Events: events, events: events, path: path, kq: kq, fd: -1, done: make(chan struct{})}
	if err := syscall.Pipe(w.wake[:]); err != nil {
		syscall.Close(kq)
		return nil, fmt.Errorf("pipe: %w", err)
	}
	err = w.register(w.wake[0], syscall.EVFILT_READ, 0)
	if err == nil {
		err = w.follow()
	}
	if err != nil {
		w.cleanup()
		return nil, err
	}
	go w.loop()
	return w, nil
}

// Close stops the watcher and waits for its loop to end.
func (w *Watcher) Close() error {
	w.closeOnce.Do(func() { syscall.Write(w.wake[1], []byte{0}) })
	<-w.done
	return nil
}

func (w *Watcher) register(fd, filter int, fflags uint32) error {
	var ev syscall.Kevent_t
	syscall.SetKevent(&ev, fd, filter, syscall.EV_ADD|syscall.EV_CLEAR)
	ev.Fflags = fflags
	if _, err := syscall.Kevent(w.kq, []syscall.Kevent_t{ev}, nil, nil); err != nil {
		return fmt.Errorf("kevent: %w", err)
	}
	return nil
}

// follow watches the file, or the directory if the file does not exist.
// A closed fd drops out of the kqueue by itself.
func (w *Watcher) follow() error {
	if w.fd >= 0 {
		syscall.Close(w.fd)
		w.fd = -1
	}
	if fd, err := syscall.Open(w.path, syscall.O_EVTONLY|syscall.O_CLOEXEC, 0); err == nil {
		w.fd, w.inDir = fd, false
		return w.register(fd, syscall.EVFILT_VNODE, fileEvents)
	}
	fd, err := syscall.Open(filepath.Dir(w.path), syscall.O_EVTONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("watch directory of %s: %w", w.path, err)
	}
	w.fd, w.inDir = fd, true
	return w.register(fd, syscall.EVFILT_VNODE, syscall.NOTE_WRITE)
}

func (w *Watcher) loop() {
	defer w.cleanup()
	buf := make([]syscall.Kevent_t, 8)
	for {
		n, err := syscall.Kevent(w.kq, nil, buf, nil)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err != nil {
			return
		}
		changed, refollow := false, false
		for _, ev := range buf[:n] {
			switch {
			case int(ev.Ident) == w.wake[0]:
				return
			case w.inDir: // something changed in the directory: maybe the file is back
				refollow = true
			case ev.Fflags&(syscall.NOTE_DELETE|syscall.NOTE_RENAME) != 0:
				refollow, changed = true, true
			default:
				changed = true
			}
		}
		if refollow {
			wasDir := w.inDir
			if err := w.follow(); err != nil {
				return
			}
			if wasDir && !w.inDir {
				changed = true
			}
		}
		if changed {
			select {
			case w.events <- struct{}{}:
			default: // an event is already pending
			}
		}
	}
}

func (w *Watcher) cleanup() {
	if w.fd >= 0 {
		syscall.Close(w.fd)
	}
	syscall.Close(w.wake[0])
	syscall.Close(w.wake[1])
	syscall.Close(w.kq)
	close(w.events)
	close(w.done)
}
