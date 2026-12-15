package ledger

import "errors"

// Ledger operations return these errors without changing any account.
var (
	ErrInvalidAccountID  = errors.New("account ID must not be empty")
	ErrAccountExists     = errors.New("account already exists")
	ErrAccountNotFound   = errors.New("account not found")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrSameAccount       = errors.New("source and destination accounts must differ")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrOverflow          = errors.New("balance would overflow")
)
