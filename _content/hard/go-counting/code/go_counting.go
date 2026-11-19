package main

type AllTerritories struct {
	Black [][2]int
	White [][2]int
	None  [][2]int
}

type Game struct{}

func NewGame(board []string) *Game {
	return nil // TODO: implement
}

func (g *Game) Territory(x, y int) (string, [][2]int, error) {
	return "", nil, nil // TODO: implement
}

func (g *Game) Territories() AllTerritories {
	return AllTerritories{} // TODO: implement
}
