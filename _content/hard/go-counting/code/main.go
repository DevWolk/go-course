package main

import "fmt"

// main asks boards from the tests about their territories.
func main() {
	board := []string{"  B  ", " B B ", "B W B", " W W ", "  W  "}
	g := NewGame(board)
	fmt.Printf("g := NewGame(%q)\n", board)
	for _, p := range [][2]int{{0, 1}, {2, 3}, {1, 4}, {1, 1}, {-1, 1}} {
		owner, territory, err := g.Territory(p[0], p[1])
		fmt.Printf("g.Territory(%d, %d) = %q, %v, %v\n", p[0], p[1], owner, territory, err)
	}
	for _, b := range [][]string{{" BW ", " BW "}, {" B "}} {
		fmt.Printf("NewGame(%q).Territories() = %+v\n", b, NewGame(b).Territories())
	}
}
