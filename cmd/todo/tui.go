package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/KevinRousseau/todo-tui/internal/store"
	"github.com/KevinRousseau/todo-tui/internal/term"
	"github.com/KevinRousseau/todo-tui/internal/ui"
	"github.com/KevinRousseau/todo-tui/internal/update"
	"github.com/KevinRousseau/todo-tui/internal/watch"
)

// app connects the terminal, the store, the watcher and the UI state.
type app struct {
	t        *term.Terminal
	store    *store.Store
	watcher  *watch.Watcher
	releases <-chan string
	state    ui.State

	reloadPending bool // a change came in during insert mode
}

// runTUI starts the TUI on path and returns the exit code.
func runTUI(path string, stderr io.Writer) int {
	if !term.IsTerminal(os.Stdin) || !term.IsTerminal(os.Stdout) {
		fmt.Fprintln(stderr, "todo: stdin and stdout must be a terminal")
		return 1
	}
	st := store.New(path)
	o, err := st.Load()
	if err != nil {
		fmt.Fprintln(stderr, "todo:", err)
		return 1
	}
	t, err := term.Open(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(stderr, "todo:", err)
		return 1
	}
	defer t.Close()
	defer func() {
		if r := recover(); r != nil {
			t.Close() // restore the terminal first, then print the stack trace
			panic(r)
		}
	}()
	if err := t.Fullscreen(); err != nil {
		fmt.Fprintln(stderr, "todo:", err)
		return 1
	}
	w, h, err := t.Size()
	if err != nil {
		fmt.Fprintln(stderr, "todo:", err)
		return 1
	}
	watcher, err := watch.New(path)
	if err != nil {
		fmt.Fprintln(stderr, "todo:", err)
		return 1
	}
	defer watcher.Close()
	state := ui.New(o, w, h)
	state.File = displayPath(path)
	a := &app{t: t, store: st, watcher: watcher, releases: watchReleases(), state: state}
	return a.loop()
}

// watchReleases looks for a newer release in the background, unless
// TODO_NO_UPDATE_CHECK is set.
func watchReleases() <-chan string {
	found := make(chan string, 1)
	if os.Getenv("TODO_NO_UPDATE_CHECK") != "" {
		return found
	}
	checker, err := update.New()
	if err != nil {
		return found
	}
	go checker.Watch(version(), found)
	return found
}

func (a *app) loop() int {
	input := make(chan []byte)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := a.t.Read(buf)
			if err != nil {
				close(input)
				return
			}
			input <- append([]byte(nil), buf[:n]...)
		}
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGWINCH, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	escTimer := time.NewTimer(escTimeout)
	escTimer.Stop()

	var keysIn keyReader
	a.draw()
	for {
		var keys []term.Key
		select {
		case b, ok := <-input:
			if !ok {
				return 1
			}
			now := time.Now()
			keys = keysIn.feed(b, now)
			if d, ok := keysIn.wait(now); ok {
				escTimer.Reset(d)
			}
		case <-escTimer.C:
			now := time.Now()
			keys = keysIn.tick(now)
			if d, ok := keysIn.wait(now); ok { // not due yet: wait again
				escTimer.Reset(d)
			}
		case <-a.watcher.Events:
			a.fileChanged()
		case release := <-a.releases:
			a.state.Release = release
		case sig := <-signals:
			if sig != syscall.SIGWINCH {
				return 1
			}
			if w, h, err := a.t.Size(); err == nil {
				a.state = a.state.Resize(w, h)
			}
		}
		for _, k := range keys {
			var effects []ui.Effect
			a.state, effects = ui.Update(a.state, k)
			if a.apply(effects) {
				return 0
			}
		}
		a.draw()
	}
}

// apply carries out the effects of an Update and reports whether the app must stop.
func (a *app) apply(effects []ui.Effect) (quit bool) {
	for _, e := range effects {
		switch e {
		case ui.Quit:
			return true
		case ui.Write:
			a.write(true)
		}
	}
	if a.reloadPending && a.state.Mode == ui.Normal {
		a.reloadPending = false
		a.reloadIfChanged()
	}
	return false
}

// fileChanged handles a watcher event. While typing, in an item or in the
// search prompt, the reload waits until normal mode is back.
func (a *app) fileChanged() {
	if a.state.Mode != ui.Normal {
		a.reloadPending = true
		return
	}
	a.reloadIfChanged()
}

// write saves the list. If the file was changed externally in the meantime,
// ResolveConflict resolves that against the version on disk; typed text is
// then saved again (once).
func (a *app) write(retry bool) {
	err := a.store.Write(a.state.Persisted())
	switch {
	case errors.Is(err, store.ErrConflict):
		o, err := a.store.Load()
		if err != nil {
			a.state.Message = "reload failed: " + err.Error()
			return
		}
		var again bool
		a.state, again = a.state.ResolveConflict(o)
		if again && retry {
			a.write(false)
		}
	case err != nil:
		a.state.Message = "save failed: " + err.Error()
	}
}

// reloadIfChanged reloads the file if it was changed externally. The store
// does not count its own writes as changes.
func (a *app) reloadIfChanged() {
	if !a.store.Changed() {
		return
	}
	o, err := a.store.Load()
	if err != nil {
		a.state.Message = "reload failed: " + err.Error()
		return
	}
	a.state = a.state.Reload(o)
}

func (a *app) draw() {
	rows, cursor := ui.Render(a.state)
	a.t.Write(term.Frame(rows, cursor, a.state.Width()))
}

// displayPath returns path with the home directory shortened to ~.
func displayPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~" + string(filepath.Separator) + rest
	}
	return path
}
