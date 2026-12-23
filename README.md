# todo

A fast, keyboard-driven todo outliner for the terminal, on top of a plain
markdown file.

```
[ ] Groceries
  [ ] milk
  [x] bread
[ ] Release v0.1
  [x] write the README
  [ ] tag and push
[x] Call mom

NORMAL                                    ? help
```

- **An outline, not just a list.** Insert items anywhere, nest them, move them
  around. Vim-style keys, no mouse needed.
- **Your data is a markdown file.** Everything lives in `~/todo.md` as
  `- [ ]` / `- [x]` items. Edit it in any editor, sync it, grep it, let a script
  or an AI agent append to it.
- **Live.** Keep `todo` open in a split pane: changes made to the file by
  anything else show up immediately.
- **No dependencies.** Only the Go standard library. A single ~2 MB binary.
- **Fast.** Starts instantly, renders and updates 1000 items in well under a
  millisecond, and uses 0% CPU while idle: it watches the file with kqueue
  instead of polling.

> **macOS only** for now: the file watcher uses kqueue and the terminal code
> uses Darwin ioctls.

## Install

With Go 1.27 or later:

```sh
go install github.com/KevinRousseau/todo-tui/cmd/todo@latest
```

Or from source:

```sh
git clone https://github.com/KevinRousseau/todo-tui.git
cd todo-tui
make install            # installs to ~/.local/bin/todo
make install PREFIX=/usr/local
```

### Updates

When a newer release is out, the status line says so, for example
`v0.2.0 available`. `todo` asks the Go module proxy (proxy.golang.org) in the
background, at most once a day, and only in a release build: a build from a
commit between two releases never asks. Set `TODO_NO_UPDATE_CHECK=1` to turn
it off.

To update, run the `go install` command above again, or `git pull` and
`make install` in your clone. `todo version` prints the version you have.

## Usage

```
todo               open the list
todo add <text>    add an item at the bottom
todo path          print where the list is stored
todo version       print the version
todo help          show help
```

The list is stored in `~/todo.md`. Set `TODO_FILE` to use another file:

```sh
export TODO_FILE=~/Documents/todo.md
```

`todo path` prints the absolute path of the file in use, which is handy to
copy it or open it elsewhere:

```sh
todo path | pbcopy
open -R "$(todo path)"    # show it in Finder
```

`todo add` is quick to call from scripts, aliases or other tools. It appends
one line to the file and never touches the rest, so it is safe to use while
the TUI is open.

## Keys

Press `?` in the app to see all keys and the file in use.

### Normal mode

| Key | Action |
|---|---|
| `j` `↓` / `k` `↑` | next / previous line |
| `g` / `G` | first / last item |
| `/` | search |
| `n` / `N` | next / previous match |
| `Esc` | clear the search |
| `o` | new item below (as the first child if the item has children) |
| `O` | new item above |
| `b` / `B` | blank line below / above, for some space between items |
| `i` / `A` | edit the text from the start / from the end |
| `space` | toggle done, together with all children |
| `dd` | cut the item and its children |
| `p` / `P` | paste below / above |
| `u` / `Ctrl-R` | undo / redo |
| `Tab` `>` | indent: the item becomes the last child of its previous sibling |
| `Shift-Tab` `<` | outdent: the item moves out to just below its parent; items below it stay where they are |
| `J` / `K` | move the item down / up among its siblings |
| `?` | help |
| `Ctrl-G` | show or hide the file in the status line |
| `q` `Ctrl-C` | quit |

### Insert mode

| Key | Action |
|---|---|
| `Esc` | save and go back to normal mode |
| `Enter` | save and start a new item below; press it on an empty item to stop |
| `Tab` / `Shift-Tab` | indent / outdent a new item while you type it |
| `←` `→` | move the cursor |
| `Ctrl-A` / `Ctrl-E` | start / end of the text |
| `Backspace` | delete a character |
| `⌥⌫` `Ctrl-W` | delete a word |
| `Ctrl-C` | save and quit |

A new item that you leave empty disappears again. Pasted text becomes a
single line.

`⌥⌫` needs a terminal that sends Option as Meta (in Terminal.app: *Settings →
Profiles → Keyboard → Use Option as Meta key*). `Ctrl-W` works everywhere.

### Done and not done

- Toggling an item also toggles all its children.
- An item with children is done exactly when all its children are done.
  Checking off the last open child checks off the parent; reopening a child,
  or adding a new one, reopens it.
- Done items stay where they are, dimmed and struck through.
- Blank lines are never done and do not count for their parent.

## The file

```markdown
- [ ] Groceries
  - [ ] milk
  - [x] bread
- [ ] Release v0.1
  - [x] write the README
  - [ ] tag and push
- [x] Call mom
```

One item per line, two spaces of indentation per level. Reading is lenient:
`*` and `+` bullets, `[X]`, tabs and other indentation widths all work, and
any other non-empty line (a heading, a loose note) becomes an open item, so no
text is ever lost. A blank line stays a blank line: it shows up as an empty
row that you can move, cut and paste like an item. On the first change, the
file is written back in the canonical form shown above.

### Saving and syncing

- Every change is saved immediately. Writes are atomic (temporary file, fsync,
  rename), so the file is never half written. If `~/todo.md` is a symlink, the
  link is kept and its target is updated.
- When something else changes the file, the list reloads and the cursor stays
  on the same item. While you are typing, the reload waits until you press
  `Esc`.
- If the file changed after it was loaded, `todo` does not overwrite it: it
  cancels the action and loads the new version. Text you typed is never lost:
  it is applied to the new version, or added at the bottom if its item is
  gone.
- Undo keeps the last 100 steps; one typing session is one step. A reload
  from disk clears the undo history.

## Development

```sh
make test     # run all tests
make lint     # gofmt and go vet
make cover    # tests with coverage
make bench    # benchmarks
make run      # run against ./tmp/dev.md, never your real list
```

The code is split into pure logic and thin I/O layers:

| Package | Role |
|---|---|
| `internal/outline` | the tree, its operations and the markdown format |
| `internal/ui` | the editor as a state machine: `Update(State, Key)` returns the new state and effects, `Render(State)` returns the screen |
| `internal/store` | atomic reads and writes with conflict detection |
| `internal/watch` | kqueue file watching |
| `internal/term` | raw mode, key decoding and drawing |
| `cmd/todo` | wires it all together |

The UI is tested with golden files in `internal/ui/testdata`. After an
intended change to the screen, regenerate them with
`go test ./internal/ui -update` and review the diff. `tools/keylog` prints the
raw bytes your terminal sends for each key, which helps when a key does not
work.

Issues and pull requests are welcome. Please keep the project free of
external dependencies.

## License

[MIT](LICENSE)
