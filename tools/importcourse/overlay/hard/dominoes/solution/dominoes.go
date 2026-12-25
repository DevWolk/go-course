package main

type Domino [2]int

// MakeChain returns a chain and true if the dominoes in input
// can be arranged in a legal chain; otherwise it returns nil, false.
func MakeChain(input []Domino) (chain []Domino, ok bool) {
	if len(input) == 0 {
		return []Domino{}, true
	}
	// The ends of a legal chain match, so it is a circle: any domino can
	// come first, in either direction.
	used := make([]bool, len(input))
	used[0] = true
	return extendChain([]Domino{input[0]}, input, used)
}

// extendChain adds the dominoes of input that are not used yet to chain, one
// at a time. When a choice leads nowhere it takes the domino back and tries
// the next one.
func extendChain(chain, input []Domino, used []bool) ([]Domino, bool) {
	end := chain[len(chain)-1][1]
	if len(chain) == len(input) {
		if end != chain[0][0] {
			return nil, false
		}
		return chain, true
	}
	for i, d := range input {
		if used[i] || d[0] != end && d[1] != end {
			continue
		}
		if d[0] != end {
			d = reverseDomino(d)
		}
		used[i] = true
		if full, ok := extendChain(append(chain, d), input, used); ok {
			return full, true
		}
		used[i] = false
	}
	return nil, false
}

// reverseDomino returns given Domino x, with its sides reversed/rotated.
func reverseDomino(x Domino) Domino {
	return Domino{x[1], x[0]}
}
