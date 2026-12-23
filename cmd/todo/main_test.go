package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestHelpPrintsUsageToStdoutAndExitsZero(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		var stdout, stderr bytes.Buffer
		code := run([]string{arg}, &stdout, &stderr)
		if code != 0 {
			t.Errorf("run(%q) = %d, want 0", arg, code)
		}
		if !strings.Contains(stdout.String(), "Usage:") {
			t.Errorf("run(%q) stdout = %q, want usage", arg, stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("run(%q) stderr = %q, want empty", arg, stderr.String())
		}
	}
}

func TestUnknownCommandPrintsUsageToStderrAndExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"foo"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("run(foo) = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("run(foo) stderr = %q, want usage", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("run(foo) stdout = %q, want empty", stdout.String())
	}
}

func TestAddAppendsOpenItemSilently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	t.Setenv("TODO_FILE", path)
	var stdout, stderr bytes.Buffer

	code := run([]string{"add", "ask", "Jan"}, &stdout, &stderr)

	if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("run(add) = %d, stdout %q, stderr %q; want 0 and no output", code, stdout.String(), stderr.String())
	}
	if b, _ := os.ReadFile(path); string(b) != "- [ ] ask Jan\n" {
		t.Errorf("file = %q, want %q", b, "- [ ] ask Jan\n")
	}
}

func TestAddWithoutTextPrintsUsageAndExitsTwo(t *testing.T) {
	t.Setenv("TODO_FILE", filepath.Join(t.TempDir(), "todo.md"))
	for _, args := range [][]string{{"add"}, {"add", " "}} {
		var stdout, stderr bytes.Buffer

		code := run(args, &stdout, &stderr)

		if code != 2 || !strings.Contains(stderr.String(), "Usage:") {
			t.Errorf("run(%q) = %d, stderr %q; want 2 and usage", args, code, stderr.String())
		}
	}
}

func TestTodoPathDefaultsToHome(t *testing.T) {
	t.Setenv("TODO_FILE", "")
	t.Setenv("HOME", "/Users/someone")

	if got := todoPath(); got != "/Users/someone/todo.md" {
		t.Errorf("todoPath() = %q, want /Users/someone/todo.md", got)
	}
}

func TestPathPrintsTheFileEvenBeforeItExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	t.Setenv("TODO_FILE", path)
	var stdout, stderr bytes.Buffer

	code := run([]string{"path"}, &stdout, &stderr)

	if code != 0 || stdout.String() != path+"\n" || stderr.Len() != 0 {
		t.Errorf("run(path) = %d, stdout %q, stderr %q; want 0 and %q", code, stdout.String(), stderr.String(), path+"\n")
	}
}

func TestPathMakesARelativeTodoFileAbsolute(t *testing.T) {
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_FILE", "lists/todo.md")
	var stdout, stderr bytes.Buffer

	run([]string{"path"}, &stdout, &stderr)

	if want := filepath.Join(wd, "lists", "todo.md") + "\n"; stdout.String() != want {
		t.Errorf("run(path) stdout = %q, want %q", stdout.String(), want)
	}
}

func TestVersionPrintsTheVersionAndExitsZero(t *testing.T) {
	for _, arg := range []string{"version", "-v", "--version"} {
		var stdout, stderr bytes.Buffer

		code := run([]string{arg}, &stdout, &stderr)

		if want := "todo " + version() + "\n"; code != 0 || stdout.String() != want || stderr.Len() != 0 {
			t.Errorf("run(%q) = %d, stdout %q, stderr %q; want 0 and %q", arg, code, stdout.String(), stderr.String(), want)
		}
	}
}

func TestUsageMentionsEveryCommand(t *testing.T) {
	for _, command := range []string{"todo path", "todo version"} {
		if !strings.Contains(usage, command) {
			t.Errorf("usage does not mention %s:\n%s", command, usage)
		}
	}
}

func TestTUIWithoutTerminalExitsOne(t *testing.T) {
	if term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stdout) {
		t.Skip("test runs in a terminal")
	}
	t.Setenv("TODO_FILE", filepath.Join(t.TempDir(), "todo.md"))
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "terminal") {
		t.Errorf("run() = %d, stderr %q; want 1 and a message about the terminal", code, stderr.String())
	}
}
