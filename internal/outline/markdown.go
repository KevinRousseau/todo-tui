package outline

import "strings"

const tabWidth = 4

// Parse reads markdown leniently. Bullets (-, *, +) with or without a
// checkbox become items; any other non-blank line becomes an open item with
// the line as its text, so no text is ever lost. An item is a child of the
// nearest previous item that is indented less.
func Parse(src string) *Outline {
	o := &Outline{}
	type open struct {
		indent int
		item   *Item
	}
	var stack []open
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent, rest := splitIndent(line)
		item := parseItem(rest)
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			o.Items = append(o.Items, item)
		} else {
			parent := stack[len(stack)-1].item
			parent.Children = append(parent.Children, item)
		}
		stack = append(stack, open{indent, item})
	}
	return o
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
// level, "- [ ] " or "- [x] ", then the text.
func Format(o *Outline) string {
	var b strings.Builder
	var write func(items []*Item, level int)
	write = func(items []*Item, level int) {
		for _, it := range items {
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
