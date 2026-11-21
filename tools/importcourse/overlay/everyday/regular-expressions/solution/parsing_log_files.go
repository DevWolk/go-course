package main

import "regexp"

// The patterns are fixed, so they are compiled once, in package variables.
var (
	validLine      = regexp.MustCompile(`^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`)
	fieldSeparator = regexp.MustCompile(`<[*~=-]*>`)
	quotedPassword = regexp.MustCompile(`(?i)".*password.*"`)
	endOfLine      = regexp.MustCompile(`end-of-line\d+`)
	userName       = regexp.MustCompile(`\sUser\s+(\S+)`)
)

func IsValidLine(text string) bool {
	return validLine.MatchString(text)
}

func SplitLogLine(text string) []string {
	return fieldSeparator.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	count := 0
	for _, line := range lines {
		if quotedPassword.MatchString(line) {
			count++
		}
	}
	return count
}

func RemoveEndOfLineText(text string) string {
	return endOfLine.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	var result []string
	for _, line := range lines {
		if match := userName.FindStringSubmatch(line); match != nil {
			line = "[USR] " + match[1] + " " + line
		}
		result = append(result, line)
	}
	return result
}
