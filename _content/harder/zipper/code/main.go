package main

import "fmt"

// main moves a zipper around the tree from the tests and prints what it
// sees.
func main() {
	var show func(n *Node) string
	show = func(n *Node) string {
		if n == nil {
			return "nil"
		}
		return fmt.Sprintf("{%d %s %s}", n.value, show(n.left), show(n.right))
	}

	tree := &Node{value: 1, left: &Node{value: 2, right: &Node{value: 3}}, right: &Node{value: 4}}
	fmt.Println("tree =", show(tree))
	z := NewZipper(tree)
	fmt.Println("z.Value() =", z.Value())
	_, err := z.Up()
	fmt.Println("z.Up() error:", err)

	left, err := z.Left()
	if err != nil {
		fmt.Println("z.Left() error:", err)
		return
	}
	fmt.Println("z.Left().Value() =", left.Value())
	deep, err := left.Right()
	if err != nil {
		fmt.Println("z.Left().Right() error:", err)
		return
	}
	fmt.Println("z.Left().Right().Value() =", deep.Value())
	_, err = deep.Left()
	fmt.Println("z.Left().Right().Left() error:", err)
	fmt.Println("z.Left().Right().ToTree() =", show(deep.ToTree()))
	fmt.Println("z.Left().SetValue(5).ToTree() =", show(left.SetValue(5).ToTree()))
	fmt.Println("z.Left().SetLeft(&Node{value: 7}).ToTree() =", show(left.SetLeft(&Node{value: 7}).ToTree()))
	fmt.Println("z.SetRight(nil).ToTree() =", show(z.SetRight(nil).ToTree()))
}
