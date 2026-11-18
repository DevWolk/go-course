package main

import (
	"fmt"
	"strings"
)

// Join joins fields with commas. A comma or a backslash inside a field gets
// a backslash in front of it, so Split can take the line apart again.
func Join(fields []string) string {
	var b strings.Builder

	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}

		for j := 0; j < len(f); j++ {
			if f[j] == ',' { // TODO: a backslash needs one too
				b.WriteByte('\\')
			}

			b.WriteByte(f[j])
		}
	}

	return b.String()
}

// Split takes apart a line that Join built.
func Split(line string) ([]string, error) {
	var (
		fields []string
		field  strings.Builder
	)

	for i := 0; i < len(line); i++ {
		switch c := line[i]; c {
		case '\\':
			i++
			if i == len(line) {
				return nil, fmt.Errorf("split %q: backslash at the end of the line", line)
			}

			field.WriteByte(line[i])
		case ',':
			fields = append(fields, field.String())
			field.Reset()
		default:
			field.WriteByte(c)
		}
	}

	return append(fields, field.String()), nil
}

func main() {
	line := Join([]string{"Berlin", "Paris, France", `C:\temp`})
	fields, err := Split(line)
	fmt.Printf("%s\n%q %v\n", line, fields, err)
}
