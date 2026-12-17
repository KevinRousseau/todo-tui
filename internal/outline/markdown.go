package outline

import "strings"

const tabWidth = 4

// Parse reads markdown leniently. Bullets (-, *, +) with or without a
// checkbox become items; any other non-blank line becomes an open item with
// the line as its text, so no text is ever lost. An item is a child of the
// nearest previous item that is indented less. A blank line becomes a Blank
// item next to the item below it, or at the top level at the end.
func Parse(src string) *Outline {
	o := &Outline{}
	type open struct {
		indent int
		item   *Item
	}
	var stack []open
	blanks := 0
	lines := strings.Split(src, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1] // the final newline does not start a line
	}
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			blanks++
			continue
		}
		indent, rest := splitIndent(line)
		item := parseItem(rest)
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		list := &o.Items
		if len(stack) > 0 {
			list = &stack[len(stack)-1].item.Children
		}
		*list = appendBlanks(*list, blanks)
		blanks = 0
		*list = append(*list, item)
		stack = append(stack, open{indent, item})
	}
	o.Items = appendBlanks(o.Items, blanks)
	return o
}

func appendBlanks(list []*Item, n int) []*Item {
	for range n {
		list = append(list, &Item{Blank: true})
	}
	return list
}

// splitIndent returns the indentation in columns and the rest of the line.
func splitIndent(line string) (int, string) {
	cols := 0
	for i, c := range line {
		switch c {
		case ' ':
			cols++
		case '\t':
			cols += tabWidth
		default:
			return cols, line[i:]
		}
	}
	return cols, ""
}

func parseItem(s string) *Item {
	rest, ok := cutBullet(s)
	if !ok {
		return &Item{Text: s}
	}
	switch {
	case rest == "[ ]" || strings.HasPrefix(rest, "[ ] "):
		return &Item{Text: strings.TrimPrefix(rest[3:], " ")}
	case rest == "[x]" || rest == "[X]" || strings.HasPrefix(rest, "[x] ") || strings.HasPrefix(rest, "[X] "):
		return &Item{Text: strings.TrimPrefix(rest[3:], " "), Done: true}
	}
	return &Item{Text: rest}
}

// cutBullet strips a leading "- ", "* " or "+ ". A bullet without text ("-")
// counts too.
func cutBullet(s string) (string, bool) {
	if len(s) == 0 || !strings.ContainsRune("-*+", rune(s[0])) {
		return s, false
	}
	if len(s) == 1 {
		return "", true
	}
	if s[1] != ' ' {
		return s, false
	}
	return s[2:], true
}

// Format writes the list in canonical form: one line per item, two spaces per
// level, "- [ ] " or "- [x] ", then the text. A Blank item is an empty line.
func Format(o *Outline) string {
	var b strings.Builder
	var write func(items []*Item, level int)
	write = func(items []*Item, level int) {
		for _, it := range items {
			if it.Blank {
				b.WriteByte('\n')
				continue
			}
			for range level {
				b.WriteString("  ")
			}
			if it.Done {
				b.WriteString("- [x] ")
			} else {
				b.WriteString("- [ ] ")
			}
			b.WriteString(it.Text)
			b.WriteByte('\n')
			write(it.Children, level+1)
		}
	}
	write(o.Items, 0)
	return b.String()
}
