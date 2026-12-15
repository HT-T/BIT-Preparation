package ledger

import "fmt"

type Ledger struct {
	accounts map[string]int64
}

func NewLedger() *Ledger {
	return &Ledger{
		accounts: make(map[string]int64),
	}
}

func (l *Ledger) CreateAccount(name string) error {
	if name == "" {
		return fmt.Errorf("account name cannot be empty")
	}

	if _, exists := l.accounts[name]; exists {
		return fmt.Errorf("account already exists: %s", name)
	}

	l.accounts[name] = 0
	return nil
}

func (l *Ledger) Deposit(name string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive: %d", amount)
	}

	balance, exists := l.accounts[name]
	if !exists {
		return fmt.Errorf("account does not exist: %s", name)
	}

	l.accounts[name] = balance + amount
	return nil
}

func (l *Ledger) Withdraw(name string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive: %d", amount)
	}

	balance, exists := l.accounts[name]
	if !exists {
		return fmt.Errorf("account does not exist: %s", name)
	}

	if amount > balance {
		return fmt.Errorf("insufficient funds: balance=%d, withdrawal=%d", balance, amount)
	}

	l.accounts[name] = balance - amount
	return nil
}

func (l *Ledger) TotalBalance() int64 {
	var total int64
	for _, balance := range l.accounts {
		total += balance
	}
	return total
}

func (l *Ledger) GetBalance(name string) (int64, bool) {
	balance, exists := l.accounts[name]
	return balance, exists
}
