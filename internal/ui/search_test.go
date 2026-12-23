package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

// Rows: Buy milk {0}, oat milk {0,0}, Milk for mom {0,1}, bread {1},
// MILK run {2}.
const searchSample = "- [ ] Buy milk\n  - [ ] oat milk\n  - [x] Milk for mom\n- [ ] bread\n- [ ] MILK run\n"

func search(text string) []term.Key { return typed("/" + text) }

func keys(parts ...[]term.Key) []term.Key {
	var all []term.Key
	for _, p := range parts {
		all = append(all, p...)
	}
	return all
}

func one(k term.Key) []term.Key { return []term.Key{k} }

func checkMessage(t *testing.T, s State, want string) {
	t.Helper()
	if s.Message != want {
		t.Errorf("message = %q, want %q", s.Message, want)
	}
}

func TestSlashOpensThePromptWithoutMoving(t *testing.T) {
	s, eff := press(newState(searchSample, 40, 10), typed("j/")...)

	if s.Mode != Search || len(eff) != 0 {
		t.Errorf("mode = %v, effects = %v, want Search and none", s.Mode, eff)
	}
	checkCursor(t, s, outline.Path{0, 0})
}

func TestSearchJumpsWhileTyping(t *testing.T) {
	tests := []struct {
		name string
		keys []term.Key
		want outline.Path
	}{
		{"first match below the cursor", search("mi"), outline.Path{0, 0}},
		{"narrows down", search("milk r"), outline.Path{2}},
		{"starts from the origin again after a change", keys(search("milk r"), one(backspace), one(backspace)), outline.Path{0, 0}},
		{"wraps around to the top", keys(typed("G"), search("bread")), outline.Path{1}},
		{"the origin is the last candidate", keys(typed("G"), search("run")), outline.Path{2}},
		{"no match goes back to the origin", keys(typed("j"), search("milk r"), typed("x")), outline.Path{0, 0}},
		{"done items match", search("for mom"), outline.Path{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(searchSample, 40, 10), tt.keys...)
			checkCursor(t, s, tt.want)
			if s.Mode != Search {
				t.Errorf("mode = %v, want Search", s.Mode)
			}
		})
	}
}

func TestSearchSmartCase(t *testing.T) {
	tests := []struct {
		query string
		want  []outline.Path
	}{
		{"milk", []outline.Path{{0, 0}, {0, 1}, {2}, {0}}},
		{"Milk", []outline.Path{{0, 1}, {0, 1}}},
		{"MILK", []outline.Path{{2}, {2}}},
		{"mILK", []outline.Path{{0}, {0}}}, // no match: the cursor stays
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			s, _ := press(newState(searchSample, 40, 10), keys(search(tt.query), one(enter))...)
			got := []outline.Path{s.Cursor}
			for range len(tt.want) - 1 {
				s, _ = press(s, typed("n")...)
				got = append(got, s.Cursor)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("matches = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSearchFoldsCasePerRune(t *testing.T) {
	m := newMatcher("é")

	if got := m.ranges([]rune("CAFÉ é")); !reflect.DeepEqual(got, [][2]int{{3, 4}, {5, 6}}) {
		t.Errorf("ranges = %v, want [[3 4] [5 6]]", got)
	}
}

func TestBlankLinesAndEmptyTextNeverMatch(t *testing.T) {
	if newMatcher("a").matches(&outline.Item{Blank: true}) {
		t.Error("a blank line matches")
	}
	if newMatcher("").matches(&outline.Item{Text: "a"}) {
		t.Error("an empty search matches")
	}
}

func TestEnterKeepsTheMatch(t *testing.T) {
	s, eff := press(newState(searchSample, 40, 10), keys(search("milk"), one(enter))...)

	if s.Mode != Normal || len(eff) != 0 {
		t.Errorf("mode = %v, effects = %v, want Normal and none", s.Mode, eff)
	}
	checkCursor(t, s, outline.Path{0, 0})
	checkMessage(t, s, "/milk  2/4")
}

func TestEnterWithoutMatchKeepsThePreviousSearch(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("bread"), one(enter), typed("g"), search("xyz"), one(enter))...)

	checkCursor(t, s, outline.Path{0})
	checkMessage(t, s, "not found: xyz")
	s, _ = press(s, typed("n")...)
	checkCursor(t, s, outline.Path{1})
}

func TestLeavingThePromptRestoresCursorAndScroll(t *testing.T) {
	var md strings.Builder
	for i := range 30 {
		fmt.Fprintf(&md, "- [ ] item %d\n", i)
	}
	tests := []struct {
		name  string
		leave []term.Key
	}{
		{"esc", keys(typed("item 25"), one(esc))},
		{"enter on an empty prompt", keys(typed("25"), one(backspace), one(backspace), one(enter))},
		{"backspace on an empty prompt", keys(typed("25"), one(backspace), one(backspace), one(backspace))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(md.String(), 40, 6), typed("jjjjjjkk")...)
			origin, top := s.Cursor, s.top
			s, _ = press(s, typed("/25")...)
			if s.top == top {
				t.Fatal("the search did not scroll")
			}
			s, _ = press(s, keys(one(backspace), one(backspace), tt.leave)...)

			if s.Mode != Normal {
				t.Errorf("mode = %v, want Normal", s.Mode)
			}
			checkCursor(t, s, origin)
			if s.top != top {
				t.Errorf("top = %d, want %d", s.top, top)
			}
		})
	}
}

func TestEscKeepsThePreviousSearch(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("bread"), one(enter), typed("g"), search("milk"), one(esc), typed("n"))...)

	checkCursor(t, s, outline.Path{1})
}

func TestCtrlCInThePromptQuits(t *testing.T) {
	_, eff := press(newState(searchSample, 40, 10), keys(search("mi"), one(term.Ctrl('c')))...)

	if !hasEffect(eff, Quit) {
		t.Errorf("effects = %v, want Quit", eff)
	}
}

func TestNextAndPreviousMatchWrapAround(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("milk"), one(enter))...)
	steps := []struct {
		key  rune
		want outline.Path
		msg  string
	}{
		{'n', outline.Path{0, 1}, "/milk  3/4"},
		{'n', outline.Path{2}, "/milk  4/4"},
		{'n', outline.Path{0}, "/milk  1/4"},
		{'N', outline.Path{2}, "/milk  4/4"},
		{'N', outline.Path{0, 1}, "/milk  3/4"},
	}
	for i, st := range steps {
		s, _ = press(s, term.Rune(st.key))
		if !reflect.DeepEqual(s.Cursor, st.want) || s.Message != st.msg {
			t.Errorf("step %d (%c): cursor %v, message %q, want %v, %q", i, st.key, s.Cursor, s.Message, st.want, st.msg)
		}
	}
}

func TestNextFromAnItemThatDoesNotMatch(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("milk"), one(enter), typed("jj"))...)
	checkCursor(t, s, outline.Path{1}) // bread

	next, _ := press(s, typed("n")...)
	checkCursor(t, next, outline.Path{2})
	prev, _ := press(s, typed("N")...)
	checkCursor(t, prev, outline.Path{0, 1})
}

func TestNextWithOneMatchUnderTheCursorStays(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("bread"), one(enter), typed("nN"))...)

	checkCursor(t, s, outline.Path{1})
	checkMessage(t, s, "/bread  1/1")
}

func TestNextWithoutSearch(t *testing.T) {
	for _, k := range "nN" {
		s, _ := press(newState(searchSample, 40, 10), term.Rune(k))
		checkCursor(t, s, outline.Path{0})
		checkMessage(t, s, "no search yet")
	}
}

func TestEscInNormalModeClearsTheSearch(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("milk"), one(enter), one(esc))...)
	rows, _ := Render(s)
	plain, _ := press(newState(searchSample, 40, 10), typed("j")...)
	want, _ := Render(plain)
	if got := dump(rows); got != dump(want) {
		t.Errorf("still highlighted after Esc:\n%s\nwant\n%s", got, dump(want))
	}

	s, _ = press(s, typed("n")...)
	checkCursor(t, s, outline.Path{0, 0})
	checkMessage(t, s, "no search yet")
}

func TestNextWhenNothingMatchesAnymore(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("bread"), one(enter), typed("ddn"))...)

	checkMessage(t, s, "not found: bread")
}

func TestSearchSurvivesAReload(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(search("bread"), one(enter), typed("g"))...)

	s = s.Reload(outline.Parse("- [ ] a\n- [ ] b\n- [ ] white bread\n"))
	s, _ = press(s, typed("n")...)

	checkCursor(t, s, outline.Path{2})
}

func TestSearchNeverChangesTheList(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), typed(" ")...) // one undo step
	want := outline.Format(s.Outline)

	s, eff := press(s, keys(
		search("milk"), one(enter), typed("nNn"), one(esc),
		search("xyz"), one(enter), search("bre"), one(esc), typed("nN"),
		search("a"), one(left), one(right), one(term.Ctrl('a')), one(term.Ctrl('e')), one(term.Ctrl('w')), one(tab), one(esc),
	)...)

	if len(eff) != 0 {
		t.Errorf("effects = %v, want none", eff)
	}
	checkOutline(t, s, want)
	s, eff = press(s, typed("u")...)
	if !hasEffect(eff, Write) {
		t.Fatal("u after a search did not undo")
	}
	checkOutline(t, s, searchSample)
}

func TestPromptEditingKeys(t *testing.T) {
	tests := []struct {
		name string
		keys []term.Key
		want string
	}{
		{"backspace", keys(typed("breax"), one(backspace), typed("d")), "bread"},
		{"left and right", keys(typed("bred"), one(left), typed("a"), one(right), typed("!")), "bread!"},
		{"start and end", keys(typed("read"), one(term.Ctrl('a')), typed("b"), one(term.Ctrl('e')), typed("!")), "bread!"},
		{"delete word", keys(typed("oat milk"), one(term.Ctrl('w')), typed("x")), "oat x"},
		{"alt backspace", keys(typed("oat milk"), one(term.Key{Kind: term.KeyAltBackspace})), "oat "},
		{"paste becomes one line", one(term.Key{Kind: term.KeyPaste, Text: "oat\nmilk"}), "oat milk"},
		{"tab is ignored", keys(typed("oat"), one(tab)), "oat"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(searchSample, 40, 10), keys(typed("/"), tt.keys)...)
			if got := s.search.String(); got != tt.want {
				t.Errorf("prompt = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSearchKeysAreTextInInsertMode(t *testing.T) {
	s, _ := press(newState(searchSample, 40, 10), keys(typed("o/nN"), one(esc))...)

	if got := s.Outline.At(s.Cursor).Text; got != "/nN" {
		t.Errorf("text = %q, want /nN", got)
	}
}

func TestSlashAfterDCancelsTheCut(t *testing.T) {
	s, eff := press(newState(searchSample, 40, 10), typed("d/")...)

	if s.Mode != Normal || len(eff) != 0 {
		t.Errorf("mode = %v, effects = %v, want Normal and none", s.Mode, eff)
	}
	checkOutline(t, s, searchSample)
}

func TestSearchInEmptyList(t *testing.T) {
	s, _ := press(newState("", 30, 4), search("a")...)

	checkCursor(t, s, nil)
	rows, _ := Render(s)
	if got := dump(rows); !strings.Contains(got, "no match") {
		t.Errorf("screen lacks no match:\n%s", got)
	}
	s, _ = press(s, enter)
	checkMessage(t, s, "not found: a")
}

func TestSearchScreens(t *testing.T) {
	long := "- [ ] milk and more milk than fits\n- [ ] other\n"
	tests := []struct {
		name          string
		md            string
		width, height int
		keys          []term.Key
		cursor        term.Cursor
	}{
		{"search_prompt", searchSample, 30, 7, search("milk"), term.Cursor{Visible: true, Row: 6, Col: 5}},
		{"search_prompt_empty", searchSample, 30, 7, search(""), term.Cursor{Visible: true, Row: 6, Col: 1}},
		{"search_no_match", searchSample, 30, 7, search("xyz"), term.Cursor{Visible: true, Row: 6, Col: 4}},
		{"search_active", searchSample, 30, 7, keys(search("milk"), one(enter), typed("n")), term.Cursor{}},
		{"search_after_message", searchSample, 30, 7, keys(search("milk"), one(enter), typed("j")), term.Cursor{}},
		{"search_truncated", long, 20, 4, keys(search("milk"), one(enter), typed("j")), term.Cursor{}},
		{"search_wide_prompt", searchSample, 12, 7, search("milk for mom and"), term.Cursor{Visible: true, Row: 6, Col: 11}},
		{"search_wide_prompt_start", searchSample, 12, 7, keys(search("milk for mom and"), one(term.Ctrl('a'))), term.Cursor{Visible: true, Row: 6, Col: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(tt.md, tt.width, tt.height), tt.keys...)

			rows, cur := Render(s)

			if len(rows) != tt.height {
				t.Errorf("Render gave %d rows, want %d", len(rows), tt.height)
			}
			if cur != tt.cursor {
				t.Errorf("cursor = %+v, want %+v", cur, tt.cursor)
			}
			checkGolden(t, tt.name, rows)
		})
	}
}

func TestPromptHidesTheCursorBar(t *testing.T) {
	for _, md := range []string{searchSample, "- [ ] a\n\n- [ ] b\n"} {
		s, _ := press(newState(md, 30, 7), typed("j/")...)

		rows, _ := Render(s)

		if got := dump(rows); strings.Contains(got, "inv") {
			t.Errorf("a row looks selected in the prompt:\n%s", got)
		}
		s, _ = press(s, esc)
		rows, _ = Render(s)
		if got := dump(rows); !strings.Contains(got, "inv") {
			t.Errorf("no cursor bar after the prompt:\n%s", got)
		}
	}
}

func TestActiveSearchKeepsTheCursorBar(t *testing.T) {
	s, _ := press(newState(searchSample, 30, 7), keys(search("milk"), one(enter))...)
	for _, k := range typed("njk") {
		s, _ = press(s, k)
		rows, _ := Render(s)
		lines := s.Outline.Lines()
		if got := dump(rows[s.row(lines) : s.row(lines)+1]); !strings.HasPrefix(got, "{inv:") || strings.Contains(got, "}[") {
			t.Errorf("after %c the cursor row is not a full bar: %s", k.Rune, got)
		}
	}
}

func TestEditedRowIsNotHighlighted(t *testing.T) {
	s, _ := press(newState("- [ ] milk\n- [ ] more milk\n", 30, 4), keys(search("milk"), one(enter), typed("A"))...)

	rows, _ := Render(s)

	if got := dump(rows[1:2]); strings.Contains(got, "inv") {
		t.Errorf("edited row is highlighted: %s", got)
	}
	if got := dump(rows[0:1]); !strings.Contains(got, "{inv:milk}") {
		t.Errorf("other row is not highlighted: %s", got)
	}
}
