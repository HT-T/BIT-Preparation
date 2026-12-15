package main

import (
	"fmt"
	"sync"
)

type Account struct {
	mu      sync.Mutex
	balance int64
}

func (a *Account) Deposit(amount int64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if amount <= 0 {
		return false
	}

	a.balance += amount
	return true
}

func (a *Account) Withdraw(amount int64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if amount <= 0 || amount > a.balance {
		return false
	}

	a.balance -= amount
	return true
}

func (a *Account) GetBalance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.balance
}

func main() {
	account := &Account{balance: 1000}

	var wg sync.WaitGroup
	var withdrawalA, withdrawalB bool

	wg.Add(2)

	go func() {
		defer wg.Done()
		withdrawalA = account.Withdraw(800)
	}()

	go func() {
		defer wg.Done()
		withdrawalB = account.Withdraw(800)
	}()

	wg.Wait()

	fmt.Printf("Withdrawal A: %t\n", withdrawalA)
	fmt.Printf("Withdrawal B: %t\n", withdrawalB)
	fmt.Printf("Final balance: %d\n", account.GetBalance())
}
