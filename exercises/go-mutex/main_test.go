package main

import (
	"sync"
	"testing"
)

func TestConcurrentWithdrawals(t *testing.T) {
	account := &Account{balance: 1000}
	results := make(chan bool, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	for range 2 {
		go func() {
			defer wg.Done()
			results <- account.Withdraw(800)
		}()
	}

	wg.Wait()
	close(results)

	successes := 0
	for succeeded := range results {
		if succeeded {
			successes++
		}
	}

	if successes != 1 {
		t.Errorf("expected exactly one successful withdrawal, got %d", successes)
	}

	if balance := account.GetBalance(); balance != 200 {
		t.Errorf("expected balance 200, got %d", balance)
	}
}

func TestConcurrentDeposits(t *testing.T) {
	account := &Account{balance: 0}
	results := make(chan bool, 1000)

	var wg sync.WaitGroup
	wg.Add(1000)

	for range 1000 {
		go func() {
			defer wg.Done()
			results <- account.Deposit(1)
		}()
	}

	wg.Wait()
	close(results)

	for succeeded := range results {
		if !succeeded {
			t.Error("expected every deposit to succeed")
		}
	}

	if balance := account.GetBalance(); balance != 1000 {
		t.Errorf("expected balance 1000, got %d", balance)
	}
}

func TestInsufficientFunds(t *testing.T) {
	account := &Account{balance: 100}

	if succeeded := account.Withdraw(200); succeeded {
		t.Error("expected withdrawal to fail")
	}

	if balance := account.GetBalance(); balance != 100 {
		t.Errorf("expected balance 100, got %d", balance)
	}
}

func TestInvalidWithdrawal(t *testing.T) {
	account := &Account{balance: 100}

	if succeeded := account.Withdraw(-100); succeeded {
		t.Error("expected negative withdrawal to fail")
	}

	if balance := account.GetBalance(); balance != 100 {
		t.Errorf("expected balance 100, got %d", balance)
	}
}

func TestInvalidDeposit(t *testing.T) {
	account := &Account{balance: 100}

	if succeeded := account.Deposit(-100); succeeded {
		t.Error("expected negative deposit to fail")
	}

	if balance := account.GetBalance(); balance != 100 {
		t.Errorf("expected balance 100, got %d", balance)
	}
}

func TestMixedOperations(t *testing.T) {
	account := &Account{balance: 1000}
	results := make(chan bool, 200)

	var wg sync.WaitGroup
	wg.Add(200)

	for range 100 {
		go func() {
			defer wg.Done()
			results <- account.Deposit(10)
		}()

		go func() {
			defer wg.Done()
			results <- account.Withdraw(10)
		}()
	}

	wg.Wait()
	close(results)

	for succeeded := range results {
		if !succeeded {
			t.Error("expected every mixed operation to succeed")
		}
	}

	if balance := account.GetBalance(); balance != 1000 {
		t.Errorf("expected balance 1000, got %d", balance)
	}
}
