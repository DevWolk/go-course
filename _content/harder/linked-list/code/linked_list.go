package main

// Define List and Node types here.
// Note: The tests expect Node type to include an exported field with name Value to pass.
type Node[T comparable] struct {
	// TODO: add the fields
}

type List[T comparable] struct {
	// TODO: add the fields
}

// NewList constructs a list that holds elements in order.
func NewList[T comparable](elements ...T) *List[T] {
	return nil // TODO: implement
}

// Next returns a pointer to the next node in the linked list.
func (n *Node[T]) Next() *Node[T] {
	return nil // TODO: implement
}

// Prev returns a pointer to the previous node in the linked list.
func (n *Node[T]) Prev() *Node[T] {
	return nil // TODO: implement
}

// Unshift pushes a new value before Head.
func (l *List[T]) Unshift(v T) {
	// TODO: implement
}

// Push pushes a new value after Tail.
func (l *List[T]) Push(v T) {
	// TODO: implement
}

// Shift pops the element at Head. It returns error if the linked list is empty.
func (l *List[T]) Shift() (T, error) {
	return *new(T), nil // TODO: implement
}

// Pop pops the element at Tail. It returns error if the linked list is empty.
func (l *List[T]) Pop() (T, error) {
	return *new(T), nil // TODO: implement
}

// Reverse reverses the given linked list in-place.
func (l *List[T]) Reverse() {
	// TODO: implement
}

// First returns a pointer to the first node in the linked list (head).
func (l *List[T]) First() *Node[T] {
	return nil // TODO: implement
}

// Last returns a pointer to the last node in the linked list (tail).
func (l *List[T]) Last() *Node[T] {
	return nil // TODO: implement
}

// Count returns the number of nodes in the list.
func (l *List[T]) Count() int {
	return 0 // TODO: implement
}

// Delete removes the first node in a list with a given value.
// Returns true if a node was removed.
func (l *List[T]) Delete(v T) bool {
	return false // TODO: implement
}
