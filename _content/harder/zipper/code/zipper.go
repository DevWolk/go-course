package main

type Node struct {
	value int
	left  *Node
	right *Node
}

type Zipper struct {
	// Add fields here.
}

func NewZipper(tree *Node) Zipper {
	return Zipper{} // TODO: implement
}

func (z Zipper) Value() int {
	return 0 // TODO: implement
}

func (z Zipper) ToTree() *Node {
	return nil // TODO: implement
}

func (z Zipper) Left() (Zipper, error) {
	return Zipper{}, nil // TODO: implement
}

func (z Zipper) Right() (Zipper, error) {
	return Zipper{}, nil // TODO: implement
}

func (z Zipper) Up() (Zipper, error) {
	return Zipper{}, nil // TODO: implement
}

func (z Zipper) SetValue(v int) Zipper {
	return Zipper{} // TODO: implement
}

func (z Zipper) SetLeft(v *Node) Zipper {
	return Zipper{} // TODO: implement
}

func (z Zipper) SetRight(v *Node) Zipper {
	return Zipper{} // TODO: implement
}
