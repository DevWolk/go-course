package main

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	return 0 // TODO: implement
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	return 0 // TODO: implement
}

func (s IntList) Filter(fn func(int) bool) IntList {
	return nil // TODO: implement
}

func (s IntList) Length() int {
	return 0 // TODO: implement
}

func (s IntList) Map(fn func(int) int) IntList {
	return nil // TODO: implement
}

func (s IntList) Reverse() IntList {
	return nil // TODO: implement
}

func (s IntList) Append(lst IntList) IntList {
	return nil // TODO: implement
}

func (s IntList) Concat(lists []IntList) IntList {
	return nil // TODO: implement
}
