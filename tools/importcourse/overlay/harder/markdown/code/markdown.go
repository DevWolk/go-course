package main

// implementation to refactor

import (
	"fmt"
	"strings"
)

// Render translates markdown to HTML
func Render(markdown string) string {
	header := 0
	markdown = strings.Replace(markdown, "__", "<strong>", 1)
	markdown = strings.Replace(markdown, "__", "</strong>", 1)
	markdown = strings.Replace(markdown, "_", "<em>", 1)
	markdown = strings.Replace(markdown, "_", "</em>", 1)
	pos := 0
	list := 0
	listOpened := false
	var html strings.Builder
	he := false
	for {
		char := markdown[pos]
		if char == '#' {
			for char == '#' {
				header++
				pos++
				char = markdown[pos]
			}
			if header == 7 {
				html.WriteString(fmt.Sprintf("<p>%s ", strings.Repeat("#", header)))
			} else if he {
				html.WriteString("# ")
				header--
			} else {
				html.WriteString(fmt.Sprintf("<h%d>", header))
			}
			pos++
			continue
		}
		he = true
		if char == '*' && header == 0 && strings.Contains(markdown, "\n") {
			if list == 0 {
				html.WriteString("<ul>")
			}
			list++
			if !listOpened {
				html.WriteString("<li>")
				listOpened = true
			} else {
				html.WriteString(string(char) + " ")
			}
			pos += 2
			continue
		}
		if char == '\n' {
			if listOpened && strings.LastIndex(markdown, "\n") == pos && strings.LastIndex(markdown, "\n") > strings.LastIndex(markdown, "*") {
				html.WriteString("</li></ul><p>")
				listOpened = false
				list = 0
			}
			if list > 0 && listOpened {
				html.WriteString("</li>")
				listOpened = false
			}
			if header > 0 {
				html.WriteString(fmt.Sprintf("</h%d>", header))
				header = 0
			}
			pos++
			continue
		}
		html.WriteString(string(char))
		pos++
		if pos >= len(markdown) {
			break
		}
	}
	switch {
	case header == 7:
		return html.String() + "</p>"
	case header > 0:
		return html.String() + fmt.Sprintf("</h%d>", header)
	}
	if list > 0 {
		return html.String() + "</li></ul>"
	}
	if strings.Contains(html.String(), "<p>") {
		return html.String() + "</p>"
	}
	return "<p>" + html.String() + "</p>"
}
