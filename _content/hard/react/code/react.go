package main

// Define reactor, cell and canceler types here.
// These types will implement the Reactor, Cell and Canceler interfaces, respectively.
type reactor struct {
	// TODO: add the fields
}

type cell struct {
	// TODO: add the fields
}

type canceler struct {
	// TODO: add the fields
}

func (c *canceler) Cancel() {
	// TODO: implement
}

func (c *cell) Value() int {
	return 0 // TODO: implement
}

func (c *cell) SetValue(value int) {
	// TODO: implement
}

func (c *cell) AddCallback(callback func(int)) Canceler {
	return nil // TODO: implement
}

func New() Reactor {
	return nil // TODO: implement
}

func (r *reactor) CreateInput(initial int) InputCell {
	return nil // TODO: implement
}

func (r *reactor) CreateCompute1(dep Cell, compute func(int) int) ComputeCell {
	return nil // TODO: implement
}

func (r *reactor) CreateCompute2(dep1, dep2 Cell, compute func(int, int) int) ComputeCell {
	return nil // TODO: implement
}
