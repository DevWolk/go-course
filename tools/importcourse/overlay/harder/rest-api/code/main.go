package main

import "fmt"

// main calls the exercise's API on a few inputs from its tests.
func main() {
	api := NewApi([]User{
		{Name: "Adam", Owes: map[string]float64{}, OwedBy: map[string]float64{}},
		{Name: "Bob", Owes: map[string]float64{}, OwedBy: map[string]float64{}},
	})
	if api == nil {
		fmt.Println("NewApi([Adam Bob]) = nil")
		return
	}

	get := GetUsersRequest{Users: []string{"Bob"}}
	fmt.Printf("GetUsers(%+v) = %+v\n", get, api.GetUsers(get))

	add := AddUserRequest{User: "Chuck"}
	fmt.Printf("AddUser(%+v) = %+v\n", add, api.AddUser(add))

	iou := AddIouRequest{Lender: "Adam", Borrower: "Bob", Amount: 3}
	fmt.Printf("AddIou(%+v) = %+v\n", iou, api.AddIou(iou))
}
