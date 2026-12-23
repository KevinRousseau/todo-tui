package ui

import "github.com/KevinRousseau/todo-tui/internal/term"

// Groups in the help window.
const (
	groupNav    = "Navigate"
	groupEdit   = "Edit"
	groupTree   = "Structure"
	groupInsert = "Insert mode"
	groupOther  = "Other"
)

// helpGroups is the order of the groups in the help window.
var helpGroups = []string{groupNav, groupEdit, groupTree, groupInsert, groupOther}

// binding maps keys to an action. The tables are also the source of the help
// window.
type binding struct {
	keys   []term.Key
	label  string // the keys as shown in the help
	help   string
	group  string
	action func(s *State) []Effect

	// ownHistory: the action manages the undo history itself (u and ^R).
	ownHistory bool
}

// normalMode is the keymap for normal mode, in help order.
var normalMode = []binding{
	{keys: []term.Key{term.Rune('j'), {Kind: term.KeyDown}}, label: "j ↓", help: "next line", group: groupNav, action: cursorDown},
	{keys: []term.Key{term.Rune('k'), {Kind: term.KeyUp}}, label: "k ↑", help: "previous line", group: groupNav, action: cursorUp},
	{keys: []term.Key{term.Rune('g')}, label: "g", help: "first item", group: groupNav, action: cursorFirst},
	{keys: []term.Key{term.Rune('G')}, label: "G", help: "last item", group: groupNav, action: cursorLast},
	{keys: []term.Key{term.Rune('/')}, label: "/", help: "search", group: groupNav, action: openSearch},
	{keys: []term.Key{term.Rune('n')}, label: "n", help: "next match", group: groupNav, action: searchNext},
	{keys: []term.Key{term.Rune('N')}, label: "N", help: "previous match", group: groupNav, action: searchPrev},
	{keys: []term.Key{{Kind: term.KeyEsc}}, label: "Esc", help: "clear the search", group: groupNav, action: clearSearch},
	{keys: []term.Key{term.Rune('o')}, label: "o", help: "new item below", group: groupEdit, action: newBelow},
	{keys: []term.Key{term.Rune('O')}, label: "O", help: "new item above", group: groupEdit, action: newAbove},
	{keys: []term.Key{term.Rune('b')}, label: "b", help: "blank line below", group: groupEdit, action: blankBelow},
	{keys: []term.Key{term.Rune('B')}, label: "B", help: "blank line above", group: groupEdit, action: blankAbove},
	{keys: []term.Key{term.Rune('i')}, label: "i", help: "edit text from the start", group: groupEdit, action: insertAtStart},
	{keys: []term.Key{term.Rune('A')}, label: "A", help: "edit text from the end", group: groupEdit, action: insertAtEnd},
	{keys: []term.Key{term.Rune(' ')}, label: "space", help: "toggle done (with children)", group: groupEdit, action: toggle},
	{keys: []term.Key{term.Rune('d')}, label: "dd", help: "cut (with children)", group: groupEdit, action: startCut},
	{keys: []term.Key{term.Rune('p')}, label: "p", help: "paste below", group: groupEdit, action: pasteBelow},
	{keys: []term.Key{term.Rune('P')}, label: "P", help: "paste above", group: groupEdit, action: pasteAbove},
	{keys: []term.Key{term.Rune('u')}, label: "u", help: "undo", group: groupEdit, action: undoStep, ownHistory: true},
	{keys: []term.Key{term.Ctrl('r')}, label: "^R", help: "redo", group: groupEdit, action: redoStep, ownHistory: true},
	{keys: []term.Key{{Kind: term.KeyTab}, term.Rune('>')}, label: "Tab >", help: "indent", group: groupTree, action: indent},
	{keys: []term.Key{{Kind: term.KeyBacktab}, term.Rune('<')}, label: "⇧Tab <", help: "outdent", group: groupTree, action: outdent},
	{keys: []term.Key{term.Rune('J')}, label: "J", help: "move down", group: groupTree, action: moveDown},
	{keys: []term.Key{term.Rune('K')}, label: "K", help: "move up", group: groupTree, action: moveUp},
	{keys: []term.Key{term.Rune('?')}, label: "?", help: "this help", group: groupOther, action: openHelp},
	{keys: []term.Key{term.Ctrl('g')}, label: "^G", help: "show or hide the file", group: groupOther, action: toggleFile},
	{keys: []term.Key{term.Rune('q'), term.Ctrl('c')}, label: "q ^C", help: "quit", group: groupOther, action: quit},
}

// insertMode is the keymap for insert mode. Regular characters are inserted.
var insertMode = []binding{
	{keys: []term.Key{{Kind: term.KeyEsc}}, label: "Esc", help: "save, back to normal mode", group: groupInsert, action: commitInsert},
	{keys: []term.Key{{Kind: term.KeyEnter}}, label: "Enter", help: "save and add an item below", group: groupInsert, action: commitAndContinue},
	{keys: []term.Key{{Kind: term.KeyTab}}, label: "Tab", help: "indent a new item", group: groupInsert, action: indentNew},
	{keys: []term.Key{{Kind: term.KeyBacktab}}, label: "⇧Tab", help: "outdent a new item", group: groupInsert, action: outdentNew},
	{keys: []term.Key{{Kind: term.KeyLeft}}, label: "←", help: "cursor left", group: groupInsert, action: editing((*lineEdit).left)},
	{keys: []term.Key{{Kind: term.KeyRight}}, label: "→", help: "cursor right", group: groupInsert, action: editing((*lineEdit).right)},
	{keys: []term.Key{term.Ctrl('a')}, label: "^A", help: "start of text", group: groupInsert, action: editing((*lineEdit).home)},
	{keys: []term.Key{term.Ctrl('e')}, label: "^E", help: "end of text", group: groupInsert, action: editing((*lineEdit).end)},
	{keys: []term.Key{{Kind: term.KeyBackspace}}, label: "⌫", help: "delete character", group: groupInsert, action: editing((*lineEdit).backspace)},
	{keys: []term.Key{{Kind: term.KeyAltBackspace}, term.Ctrl('w')}, label: "⌥⌫ ^W", help: "delete word", group: groupInsert, action: editing((*lineEdit).deleteWord)},
	{keys: []term.Key{term.Ctrl('c')}, label: "^C", help: "save and quit", group: groupInsert, action: commitAndQuit},
}

var (
	normalIndex = index(normalMode)
	insertIndex = index(insertMode)
)

func index(bs []binding) map[term.Key]*binding {
	m := map[term.Key]*binding{}
	for i := range bs {
		for _, k := range bs[i].keys {
			m[k] = &bs[i]
		}
	}
	return m
}
