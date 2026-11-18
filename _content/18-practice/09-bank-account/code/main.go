package main

import "fmt"

// Account is a bank account that many goroutines may use at once.
// TODO: add the fields it needs.
type Account struct{}

// Open returns a new open account with the balance amt, or nil if amt is
// negative.
func Open(amt int64) *Account {
	return nil // TODO
}

// Balance returns the balance. ok is false if the account is closed.
func (a *Account) Balance() (bal int64, ok bool) {
	return 0, false // TODO
}

// Deposit adds amt, which may be negative, to the balance and returns the new
// balance. ok is false if the account is closed or the balance would become
// negative.
func (a *Account) Deposit(amt int64) (newBal int64, ok bool) {
	return 0, false // TODO
}

// Withdraw takes amt from the balance and returns the new balance. ok is false
// if the account is closed, amt is negative or the balance is too low.
func (a *Account) Withdraw(amt int64) (newBal int64, ok bool) {
	return 0, false // TODO
}

// Close closes the account and returns its balance as the payout. ok is false
// if the account was already closed.
func (a *Account) Close() (pay int64, ok bool) {
	return 0, false // TODO
}

func main() {
	a := Open(100)
	fmt.Println(a.Deposit(50))
	fmt.Println(a.Withdraw(200))
	fmt.Println(a.Close())
	fmt.Println(a.Balance())
}
