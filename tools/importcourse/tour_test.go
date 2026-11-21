package main

import "testing"

func TestToMarkdownPreformattedBlocks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, in, want string }{
		{"tabs", "Write\n\n\tx := 1\n\ty := 2\n\nthen.", "Write\n\n```\nx := 1\ny := 2\n```\n\nthen.\n"},
		{"spaces", "Skip it with `_`.\n\n    for i, _ := range pow\n    for _, value := range pow\n\nDone.", "Skip it with `_`.\n\n```\nfor i, _ := range pow\nfor _, value := range pow\n```\n\nDone.\n"},
		{"two spaces", "It reads\n\n  func Index[T comparable](s []T, x T) int\n", "It reads\n\n```\nfunc Index[T comparable](s []T, x T) int\n```\n"},
		{"list", "- one\n- two", "- one\n- two\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := toMarkdown(splitLines(tc.in)); got != tc.want {
				t.Errorf("toMarkdown(%q)\n got %q\nwant %q", tc.in, got, tc.want)
			}
		})
	}
}

func splitLines(s string) []string {
	var lines []string

	start := 0

	for i := range len(s) {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}

	return append(lines, s[start:])
}
