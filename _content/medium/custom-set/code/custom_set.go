package main

// Implement Set as a collection of unique string values.
//
// For Set.String, use '{' and '}', output elements as double-quoted strings
// safely escaped with Go syntax, and use a comma and a single space between
// elements. For example, a set with 2 elements, "a" and "b", should be formatted as {"a", "b"}.
// Format the empty set as {}.
type Set map[string]bool

// Define the Set type here.

func New() Set {
	return nil // TODO: implement
}

func NewFromSlice(l []string) Set {
	return nil // TODO: implement
}

func (s Set) String() string {
	return "" // TODO: implement
}

func (s Set) IsEmpty() bool {
	return false // TODO: implement
}

func (s Set) Has(elem string) bool {
	return false // TODO: implement
}

func (s Set) Add(elem string) {
	// TODO: implement
}

func Subset(s1, s2 Set) bool {
	return false // TODO: implement
}

func Disjoint(s1, s2 Set) bool {
	return false // TODO: implement
}

func Equal(s1, s2 Set) bool {
	return false // TODO: implement
}

func Intersection(s1, s2 Set) Set {
	return nil // TODO: implement
}

func Difference(s1, s2 Set) Set {
	return nil // TODO: implement
}

func Union(s1, s2 Set) Set {
	return nil // TODO: implement
}
