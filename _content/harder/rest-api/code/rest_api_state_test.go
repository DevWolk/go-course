package main

import (
	"cmp"
	"slices"
	"testing"
)

// TestApiKeepsState makes several calls on one API: GetUsers must see what the
// calls before it changed.
func TestApiKeepsState(t *testing.T) {
	api := NewApi(nil)
	api.AddUser(AddUserRequest{User: "Bob"})
	api.AddUser(AddUserRequest{User: "Adam"})

	named := GetUsersRequest{Users: []string{"Bob", "Adam"}}
	want := []User{{Name: "Adam"}, {Name: "Bob"}}
	if got := api.GetUsers(named).Users; !UsersEqual(got, want) {
		t.Fatalf("after AddUser Bob and AddUser Adam:\napi.GetUsers(%+v)\ngot:  %+v\nwant: %+v", named, got, want)
	}

	api.AddIou(AddIouRequest{Lender: "Bob", Borrower: "Adam", Amount: 3})
	api.AddIou(AddIouRequest{Lender: "Bob", Borrower: "Adam", Amount: 2})
	want = []User{
		{Name: "Adam", Owes: map[string]float64{"Bob": 5}, Balance: -5},
		{Name: "Bob", OwedBy: map[string]float64{"Adam": 5}, Balance: 5},
	}
	if got := api.GetUsers(named).Users; !UsersEqual(got, want) {
		t.Errorf("after Bob lent Adam 3 and then 2:\napi.GetUsers(%+v)\ngot:  %+v\nwant: %+v", named, got, want)
	}

	// The order of the list of all users is not specified.
	all := api.GetUsers(GetUsersRequest{}).Users
	slices.SortFunc(all, func(a, b User) int { return cmp.Compare(a.Name, b.Name) })
	if !UsersEqual(all, want) {
		t.Errorf("after Bob lent Adam 3 and then 2:\napi.GetUsers without names must return all users\ngot:  %+v\nwant: %+v", all, want)
	}
}
