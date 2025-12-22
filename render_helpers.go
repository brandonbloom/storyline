package storyline

import (
	"strings"
)

func renderTextBlock(text string, opts PutOptions, width int) []string {
	if width <= 0 {
		width = 80
	}
	text = strings.ReplaceAll(text, "\t", "        ")
	lines := strings.Split(text, "\n")
	var out []string
	for _, line := range lines {
		if opts.Layout == "prelaid" {
			out = append(out, clipLine(line, width, opts.OverflowX))
			continue
		}
		switch opts.Wrap {
		case "char":
			out = append(out, wrapChars(line, width)...)
		case "off":
			out = append(out, clipLine(line, width, opts.OverflowX))
		default:
			out = append(out, wrapWords(line, width)...)
		}
	}
	return out
}

func wrapWords(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	var current strings.Builder
	for _, w := range words {
		if current.Len() == 0 {
			current.WriteString(w)
			continue
		}
		if current.Len()+1+len(w) <= width {
			current.WriteByte(' ')
			current.WriteString(w)
			continue
		}
		lines = append(lines, current.String())
		current.Reset()
		current.WriteString(w)
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

func wrapChars(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	var lines []string
	for len(s) > width {
		lines = append(lines, s[:width])
		s = s[width:]
	}
	lines = append(lines, s)
	return lines
}

func clipLine(s string, width int, overflow string) string {
	if width <= 0 || len(s) <= width {
		return s
	}
	if overflow == "clip" {
		return s[:width]
	}
	if width <= 3 {
		return s[:width]
	}
	return s[:width-3] + "..."
}
