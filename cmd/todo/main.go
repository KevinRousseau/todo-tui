// Command todo is a live, vim-style outliner on top of a single markdown file.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/KevinRousseau/todo-tui/internal/store"
)

const usage = `todo — a live outliner on top of ~/todo.md

Usage:
  todo               open the list
  todo add <text>    add an item at the bottom
  todo path          print where the list is stored
  todo version       print the version
  todo help          show this help

The file is $TODO_FILE, or ~/todo.md if that is not set.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the command and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runTUI(todoPath(), stderr)
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "add":
		text := strings.Join(args[1:], " ")
		if strings.TrimSpace(text) == "" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		if err := store.Append(todoPath(), text); err != nil {
			fmt.Fprintln(stderr, "todo:", err)
			return 1
		}
		return 0
	case "path":
		fmt.Fprintln(stdout, todoPath())
		return 0
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, "todo", version())
		return 0
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
}

// todoPath returns $TODO_FILE, or ~/todo.md if that is not set. A relative
// $TODO_FILE is made absolute, so it shows which file is really used.
func todoPath() string {
	if p := os.Getenv("TODO_FILE"); p != "" {
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, "todo.md")
}

// version returns the version Go stamped into the build: a release tag such
// as v0.2.0, a pseudo-version for a build between releases, or (devel).
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}
