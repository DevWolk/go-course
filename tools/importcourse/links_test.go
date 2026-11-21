package main

import "testing"

func TestFixLinks(t *testing.T) {
	t.Parallel()

	r := linkResolver{self: "patterns/tickers", gbe: map[string]string{"tickers": "patterns/tickers", "closures": "functions/closures"}}

	for _, tc := range []struct{ name, in, want string }{
		{"image", "See ![a dart board](https://x.org/d.svg).", "See [Figure: a dart board](https://x.org/d.svg)."},
		{"image without alt", "![](https://x.org/d.svg)", "[Figure](https://x.org/d.svg)"},
		{"reference image", "![one][one-img]\n\n[one-img]: https://x.org/1.png", "[Figure: one][one-img]\n\n[one-img]: https://x.org/1.png"},
		{"image over two lines", "![A grid.\nIt is empty.][grid]", "[Figure: A grid.\nIt is empty.][grid]"},
		{"anchor", "Is it [perfect](#perfect)?", "Is it perfect?"},
		{"concept", "the [struct concept](/tracks/go/concepts/structs)", "the [struct concept](#/pointers-and-structs/structs)"},
		{"unknown concept", "[x](/tracks/go/concepts/generics)", "[x](https://exercism.org/tracks/go/concepts/generics)"},
		{"reference concept", "[maps][m]\n\n[m]: /tracks/go/concepts/maps", "[maps][m]\n\n[m]: #/maps-and-functions/maps"},
		{"imported example", "[closures](closures) and [timers](timers)", "[closures](#/functions/closures) and [timers](#/concurrency-patterns/timeouts-and-leaks)"},
		{"same lesson", "channels and [tickers](tickers).", "channels and tickers."},
		{"other example", "[JSON](json)", "[JSON](https://gobyexample.com/json)"},
		{"file", "See [common.go](./common.go).", "See common.go."},
		{"dropped reference", "Read [the file][f].\n\n[f]: ./common.go\n", "Read the file.\n\n\n"},
		{"absolute", "[Go](https://go.dev) and [next](#/basics/next)", "[Go](https://go.dev) and [next](#/basics/next)"},
		{"code span", "Call `f[T any](s)` or [g](#g).", "Call `f[T any](s)` or g."},
		{"code block", "```go\nx := m[k](v)\n```\n[a](#a)", "```go\nx := m[k](v)\n```\na"},
		{"comment", `[//]: # "a note"`, `[//]: # "a note"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := fixLinks(tc.in, r.resolve); got != tc.want {
				t.Errorf("fixLinks(%q)\n got %q\nwant %q", tc.in, got, tc.want)
			}
		})
	}
}
