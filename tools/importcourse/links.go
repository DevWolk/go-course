package main

import (
	"regexp"
	"strings"
)

var (
	inlineLink  = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)\)`)
	refDef      = regexp.MustCompile(`^( {0,3}\[[^\]]+\]:[ \t]*)(\S+)(.*)$`)
	refDefLabel = regexp.MustCompile(`^ {0,3}\[([^\]]+)\]:`)
)

// exercismConcepts maps the Exercism Go concepts linked from exercise text
// to the course lessons that teach them.
var exercismConcepts = map[string]string{
	"functions":       "basics/functions",
	"maps":            "maps-and-functions/maps",
	"methods":         "methods/methods",
	"range-iteration": "arrays-and-slices/range",
	"slices":          "arrays-and-slices/slices",
	"structs":         "pointers-and-structs/structs",
	"zero-values":     "basics/zero-values",
}

// gbeTopics maps Go by Example examples that the course does not import to
// the hand-written lessons that cover them.
var gbeTopics = map[string]string{
	"mutexes": "concurrency-patterns/locks-and-atomics",
	"timers":  "concurrency-patterns/timeouts-and-leaks",
}

// linkResolver rewrites the link targets of one imported lesson.
type linkResolver struct {
	self string            // the lesson's ID
	gbe  map[string]string // Go by Example slug to the lesson that imports it
}

// resolve returns the target a link of the lesson should have on the course
// page, or "" when the link should become plain text. Links within the page
// would reach the course's router, which takes them for lessons; links
// relative to Exercism or Go by Example would reach the course server.
func (r linkResolver) resolve(target string) string {
	switch {
	case strings.HasPrefix(target, "http://"), strings.HasPrefix(target, "https://"),
		strings.HasPrefix(target, "mailto:"), strings.HasPrefix(target, "#/"):
		return target
	case strings.HasPrefix(target, "#"):
		return ""
	case strings.HasPrefix(target, "/tracks/go/concepts/"):
		if id, ok := exercismConcepts[strings.Trim(strings.TrimPrefix(target, "/tracks/go/concepts/"), "/")]; ok {
			return r.lesson(id)
		}

		return "https://exercism.org" + target
	case strings.HasPrefix(target, "/"):
		return "https://exercism.org" + target
	case strings.ContainsAny(target, "./:"):
		return "" // a file next to the upstream text
	}

	slug, _, _ := strings.Cut(target, "#")
	if id, ok := r.gbe[slug]; ok {
		return r.lesson(id)
	}

	if id, ok := gbeTopics[slug]; ok {
		return r.lesson(id)
	}

	return "https://gobyexample.com/" + target
}

// lesson links to the lesson id, or to nothing when it is this lesson.
func (r linkResolver) lesson(id string) string {
	if id == r.self {
		return ""
	}

	return "#/" + id
}

// fixLinks prepares imported lesson text for the course page. Images become
// links headed "Figure", because the page loads no images from other sites,
// and every link target goes through resolve. Code blocks and code spans are
// left alone.
func fixLinks(md string, resolve func(string) string) string {
	lines := strings.Split(md, "\n")
	dropped := map[string]bool{}
	fence := ""

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}

			continue
		}

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = trimmed[:3]
			continue
		}

		if m := refDef.FindStringSubmatch(line); m != nil && !strings.HasPrefix(trimmed, "[//]:") {
			target := resolve(m[2])
			if target == "" {
				dropped[strings.ToLower(refDefLabel.FindStringSubmatch(line)[1])] = true
				lines[i] = ""

				continue
			}

			lines[i] = m[1] + target + m[3]

			continue
		}

		lines[i] = outsideCode(line, func(s string) string {
			// An image, inline or by reference and with alt text over
			// several lines, starts with "![".
			s = strings.ReplaceAll(strings.ReplaceAll(s, "![]", "[Figure]"), "![", "[Figure: ")

			return inlineLink.ReplaceAllStringFunc(s, func(m string) string {
				sub := inlineLink.FindStringSubmatch(m)

				target := resolve(sub[2])
				if target == "" {
					return sub[1]
				}

				return "[" + sub[1] + "](" + target + ")"
			})
		})
	}

	md = strings.Join(lines, "\n")

	for label := range dropped {
		md = regexp.MustCompile(`\[([^\]]+)\]\[(?i:`+regexp.QuoteMeta(label)+`)\]`).ReplaceAllString(md, "$1")
	}

	return md
}

var codeSpanSplit = regexp.MustCompile("`+[^`]*`+")

// outsideCode applies f to the parts of line that are not code spans.
func outsideCode(line string, f func(string) string) string {
	var b strings.Builder

	last := 0
	for _, loc := range codeSpanSplit.FindAllStringIndex(line, -1) {
		b.WriteString(f(line[last:loc[0]]))
		b.WriteString(line[loc[0]:loc[1]])
		last = loc[1]
	}

	b.WriteString(f(line[last:]))

	return b.String()
}
