package main

// Keep and Discard take type parameters, as in
// [Type parameters](#/generics/type-parameters).

// Keep returns the elements of list for which fn returns true.
func Keep[T any](list []T, fn func(T) bool) []T {
	return nil // TODO: implement
}

// Discard returns the elements of list for which fn returns false.
func Discard[T any](list []T, fn func(T) bool) []T {
	return nil // TODO: implement
}
