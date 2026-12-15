package ledger

import "time"

// TransactionType identifies the financial operation recorded by a transaction.
type TransactionType string

const (
	TransactionDeposit    TransactionType = "deposit"
	TransactionWithdrawal TransactionType = "withdrawal"
	TransactionTransfer   TransactionType = "transfer"
)

// Transaction records a successful operation. IDs start at 1 in each ledger
// and define commit order. The UTC timestamp is informational.
type Transaction struct {
	ID        uint64
	Type      TransactionType
	From      string // Empty for deposits.
	To        string // Empty for withdrawals.
	Amount    uint64
	Timestamp time.Time
}

// recordTransactionLocked requires the caller to hold l.mu for writing
// throughout the balance changes and this append.
func (l *Ledger) recordTransactionLocked(kind TransactionType, from, to string, amount uint64) {
	l.transactions = append(l.transactions, Transaction{
		ID:        uint64(len(l.transactions)) + 1,
		Type:      kind,
		From:      from,
		To:        to,
		Amount:    amount,
		Timestamp: time.Now().UTC(),
	})
}

// History returns an independent snapshot in commit order.
func (l *Ledger) History() []Transaction {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// A shallow copy suffices while records contain no mutable shared data.
	// Future fields such as slices or maps would need their own copies.
	history := make([]Transaction, len(l.transactions))
	copy(history, l.transactions)
	return history
}
