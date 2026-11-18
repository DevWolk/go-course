package main

import (
	"fmt"
	"strings"
	"testing"
)

// joinPlus joins parts with commas, using += on a string.
func joinPlus(parts []string) string {
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ","
		}

		s += p
	}

	return s
}

// joinBuilder joins parts with commas, using a strings.Builder.
func joinBuilder(parts []string) string {
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			b.WriteByte(',')
		}

		b.WriteString(p)
	}

	return b.String()
}

func main() {
	parts := strings.Fields(strings.Repeat("lap ", 100))

	if joinPlus(parts) != strings.Join(parts, ",") || joinBuilder(parts) != strings.Join(parts, ",") {
		fmt.Println("the join functions disagree with strings.Join")
		return
	}

	for _, bm := range []struct {
		name string
		join func([]string) string
	}{
		{name: "joinPlus", join: joinPlus},
		{name: "joinBuilder", join: joinBuilder},
		{name: "strings.Join", join: func(p []string) string { return strings.Join(p, ",") }},
	} {
		res := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				bm.join(parts)
			}
		})

		fmt.Printf("%-12s %s %s\n", bm.name, res, res.MemString())
	}
}
