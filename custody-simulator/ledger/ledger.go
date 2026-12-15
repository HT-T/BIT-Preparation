// Package ledger manages in-memory account balances in indivisible asset units.
package ledger

import (
	"math"
	"sync"
)

type account struct {
	balance uint64
}

// Ledger is safe for concurrent use. Construct it with NewLedger and do not copy it.
type Ledger struct {
	mu       sync.RWMutex
	accounts map[string]account
}

// NewLedger returns an empty ledger.
func NewLedger() *Ledger {
	return &Ledger{accounts: make(map[string]account)}
}

// CreateAccount opens a zero-balance account with a unique, non-empty ID.
func (l *Ledger) CreateAccount(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if id == "" {
		return ErrInvalidAccountID
	}
	if _, exists := l.accounts[id]; exists {
		return ErrAccountExists
	}

	l.accounts[id] = account{}
	return nil
}

// Balance returns the account's current balance in indivisible units.
func (l *Ledger) Balance(id string) (uint64, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if id == "" {
		return 0, ErrInvalidAccountID
	}
	acc, exists := l.accounts[id]
	if !exists {
		return 0, ErrAccountNotFound
	}
	return acc.balance, nil
}

// Deposit credits a positive amount unless the resulting balance would overflow.
func (l *Ledger) Deposit(id string, amount uint64) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if id == "" {
		return ErrInvalidAccountID
	}
	if amount == 0 {
		return ErrInvalidAmount
	}
	acc, exists := l.accounts[id]
	if !exists {
		return ErrAccountNotFound
	}
	if amount > math.MaxUint64-acc.balance {
		return ErrOverflow
	}

	acc.balance += amount
	l.accounts[id] = acc
	return nil
}

// Withdraw debits a positive amount up to the account's available balance.
func (l *Ledger) Withdraw(id string, amount uint64) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if id == "" {
		return ErrInvalidAccountID
	}
	if amount == 0 {
		return ErrInvalidAmount
	}
	acc, exists := l.accounts[id]
	if !exists {
		return ErrAccountNotFound
	}
	if amount > acc.balance {
		return ErrInsufficientFunds
	}

	acc.balance -= amount
	l.accounts[id] = acc
	return nil
}
