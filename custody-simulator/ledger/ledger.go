// Package ledger manages in-memory balances and transaction history for one asset.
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
	mu           sync.RWMutex
	accounts     map[string]account
	transactions []Transaction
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
	l.recordTransactionLocked(TransactionDeposit, "", id, amount)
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
	l.recordTransactionLocked(TransactionWithdrawal, id, "", amount)
	return nil
}

// Transfer moves a positive amount between distinct accounts as one transaction.
func (l *Ledger) Transfer(from, to string, amount uint64) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if from == "" || to == "" {
		return ErrInvalidAccountID
	}
	if amount == 0 {
		return ErrInvalidAmount
	}
	if from == to {
		return ErrSameAccount
	}
	source, exists := l.accounts[from]
	if !exists {
		return ErrAccountNotFound
	}
	destination, exists := l.accounts[to]
	if !exists {
		return ErrAccountNotFound
	}
	if amount > source.balance {
		return ErrInsufficientFunds
	}
	if amount > math.MaxUint64-destination.balance {
		return ErrOverflow
	}

	source.balance -= amount
	destination.balance += amount
	l.accounts[from] = source
	l.accounts[to] = destination
	l.recordTransactionLocked(TransactionTransfer, from, to, amount)
	return nil
}

// TotalHoldings sums all balances. It returns zero and ErrOverflow if the
// aggregate exceeds uint64, even when each individual balance is valid.
func (l *Ledger) TotalHoldings() (uint64, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var total uint64
	for _, acc := range l.accounts {
		if acc.balance > math.MaxUint64-total {
			return 0, ErrOverflow
		}
		total += acc.balance
	}
	return total, nil
}
