package main

import (
	"cmp"
	"maps"
	"slices"
)

type User struct {
	Name    string
	Owes    map[string]float64
	OwedBy  map[string]float64
	Balance float64
}

type GetUsersRequest struct {
	Users []string
}

type GetUsersResponse struct {
	Users []User
}

type AddUserRequest struct {
	User string
}

type AddUserResponse struct {
	User User
}

type AddIouRequest struct {
	Lender   string
	Borrower string
	Amount   float64
}

type AddIouResponse struct {
	Users []User
}

type RestApi interface {
	GetUsers(GetUsersRequest) GetUsersResponse
	AddUser(AddUserRequest) AddUserResponse
	AddIou(AddIouRequest) AddIouResponse
}

// Api keeps the users by name.
type Api struct {
	users map[string]*User
}

func NewApi(database []User) RestApi {
	api := &Api{users: make(map[string]*User, len(database))}
	for _, u := range database {
		user := newUser(u.Name)
		maps.Copy(user.Owes, u.Owes)
		maps.Copy(user.OwedBy, u.OwedBy)
		user.Balance = u.Balance
		api.users[u.Name] = user
	}
	return api
}

func newUser(name string) *User {
	return &User{Name: name, Owes: map[string]float64{}, OwedBy: map[string]float64{}}
}

func (a *Api) GetUsers(req GetUsersRequest) GetUsersResponse {
	return GetUsersResponse{a.list(req.Users)}
}

func (a *Api) AddUser(req AddUserRequest) AddUserResponse {
	a.users[req.User] = newUser(req.User)
	return AddUserResponse{a.list([]string{req.User})[0]}
}

func (a *Api) AddIou(req AddIouRequest) AddIouResponse {
	lender, ok := a.users[req.Lender]
	borrower, ok2 := a.users[req.Borrower]
	if !ok || !ok2 {
		return AddIouResponse{}
	}
	// debt is what the borrower owes the lender after this loan; it is
	// negative when the lender still owes the borrower.
	debt := borrower.Owes[req.Lender] - borrower.OwedBy[req.Lender] + req.Amount
	delete(borrower.Owes, req.Lender)
	delete(borrower.OwedBy, req.Lender)
	delete(lender.Owes, req.Borrower)
	delete(lender.OwedBy, req.Borrower)
	switch {
	case debt > 0:
		borrower.Owes[req.Lender] = debt
		lender.OwedBy[req.Borrower] = debt
	case debt < 0:
		borrower.OwedBy[req.Lender] = -debt
		lender.Owes[req.Borrower] = -debt
	}
	lender.Balance += req.Amount
	borrower.Balance -= req.Amount
	return AddIouResponse{a.list([]string{req.Lender, req.Borrower})}
}

// list returns copies of the named users, or of all users when names is
// nil, sorted by name.
func (a *Api) list(names []string) []User {
	if names == nil {
		names = slices.Collect(maps.Keys(a.users))
	}
	users := make([]User, 0, len(names))
	for _, name := range names {
		if u, ok := a.users[name]; ok {
			users = append(users, User{Name: u.Name, Owes: maps.Clone(u.Owes), OwedBy: maps.Clone(u.OwedBy), Balance: u.Balance})
		}
	}
	slices.SortFunc(users, func(x, y User) int { return cmp.Compare(x.Name, y.Name) })
	return users
}
