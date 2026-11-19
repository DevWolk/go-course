package main

import (
	"fmt"
	"sync"
)

// Account is a bank account that many goroutines may use at once.
type Account struct {
	mu      sync.RWMutex
	open    bool
	balance int64
}

// Open returns a new open account with the balance amt, or nil if amt is
// negative.
func Open(amt int64) *Account {
	if amt < 0 {
		return nil
	}
	return &Account{
		open:    true,
		balance: amt,
	}
}

// Balance returns the balance. ok is false if the account is closed.
func (a *Account) Balance() (bal int64, ok bool) {
	a.mu.RLock()
	bal, ok = a.balance, a.open
	a.mu.RUnlock()
	return bal, ok
}

// Deposit adds amt, which may be negative, to the balance and returns the new
// balance. ok is false if the account is closed or the balance would become
// negative.
func (a *Account) Deposit(amt int64) (newBal int64, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return a.balance, false
	}
	if amt < 0 && a.balance+amt < 0 {
		return a.balance, false
	}
	a.balance += amt
	return a.balance, true
}

// Withdraw takes amt from the balance and returns the new balance. ok is false
// if the account is closed, amt is negative or the balance is too low.
func (a *Account) Withdraw(amt int64) (newBal int64, ok bool) {
	if amt < 0 {
		return 0, false
	}
	return a.Deposit(-amt)
}

// Close closes the account and returns its balance as the payout. ok is false
// if the account was already closed.
func (a *Account) Close() (pay int64, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return 0, false
	}
	a.open = false
	if a.balance < 0 {
		return 0, true
	}
	pay = a.balance
	a.balance = 0
	return pay, true
}

func main() {
	a := Open(100)
	fmt.Println(a.Deposit(50))
	fmt.Println(a.Withdraw(200))
	fmt.Println(a.Close())
	fmt.Println(a.Balance())
}
