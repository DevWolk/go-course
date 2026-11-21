package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// result is one team's line in the table.
type result struct {
	team                        string
	played, wins, draws, losses int
	points                      int
}

// Tally reads match results from r, one per line, and writes the league
// table to w. It returns an error for a line it cannot parse.
func Tally(r io.Reader, w io.Writer) error {
	teams := map[string]*result{}
	team := func(name string) *result {
		if teams[name] == nil {
			teams[name] = &result{team: name}
		}

		return teams[name]
	}

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		f := strings.Split(line, ";")
		if len(f) != 3 {
			return fmt.Errorf("line %q: want two teams and a result separated by ;", line)
		}

		home, away := team(f[0]), team(f[1])

		switch f[2] {
		case "win":
			home.wins++
			away.losses++
		case "loss":
			home.losses++
			away.wins++
		case "draw":
			home.draws++
			away.draws++
		default:
			return fmt.Errorf("line %q: unknown result %q", line, f[2])
		}

		home.played++
		away.played++
	}

	if err := sc.Err(); err != nil {
		return err
	}

	table := make([]*result, 0, len(teams))
	for _, t := range teams {
		t.points = 3*t.wins + t.draws
		table = append(table, t)
	}

	slices.SortFunc(table, func(a, b *result) int {
		return cmp.Or(cmp.Compare(b.points, a.points), strings.Compare(a.team, b.team))
	})

	if _, err := fmt.Fprint(w, "Team                           | MP |  W |  D |  L |  P\n"); err != nil {
		return err
	}

	for _, t := range table {
		_, err := fmt.Fprintf(w, "%-30s | %2d | %2d | %2d | %2d | %2d\n",
			t.team, t.played, t.wins, t.draws, t.losses, t.points)
		if err != nil {
			return err
		}
	}

	return nil
}

const results = `Allegoric Alaskans;Blithering Badgers;win
Devastating Donkeys;Courageous Californians;draw
Devastating Donkeys;Allegoric Alaskans;win
Courageous Californians;Blithering Badgers;loss
Blithering Badgers;Devastating Donkeys;loss
Allegoric Alaskans;Courageous Californians;win
`

func main() {
	if err := Tally(strings.NewReader(results), os.Stdout); err != nil {
		fmt.Println(err)
	}
}
