package main

import "testing"

func TestEmptyListErrors(t *testing.T) {
	if v, err := NewList[int]().Pop(); err == nil {
		t.Errorf("Pop() on an empty list = %d, nil, want an error", v)
	}
	if v, err := NewList[int]().Shift(); err == nil {
		t.Errorf("Shift() on an empty list = %d, nil, want an error", v)
	}
}

func TestDeleteReportsWhetherItRemoved(t *testing.T) {
	list := NewList(1, 2, 3)
	if !list.Delete(2) {
		t.Error("Delete(2) on the list 1, 2, 3 = false, want true")
	}
	checkDoublyLinkedList(t, list, []int{1, 3})
	if list.Delete(2) {
		t.Error("Delete(2) on the list 1, 3 = true, want false")
	}
}
