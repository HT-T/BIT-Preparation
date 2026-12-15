package ledger_test

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"

	"bit-preparation/custody-simulator/ledger"
)

func newLedgerWithBalance(t *testing.T, balance uint64) *ledger.Ledger {
	t.Helper()
	l := ledger.NewLedger()
	if err := l.CreateAccount("alice"); err != nil {
		t.Fatal(err)
	}
	if balance > 0 {
		if err := l.Deposit("alice", balance); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

func checkBalance(t *testing.T, l *ledger.Ledger, id string, want uint64) {
	t.Helper()
	got, err := l.Balance(id)
	if err != nil || got != want {
		t.Errorf("Balance(%q) = (%d, %v), want (%d, nil)", id, got, err, want)
	}
}

func TestCreateAccount(t *testing.T) {
	l := ledger.NewLedger()
	for _, id := range []string{"alice", "Alice", " alice ", " "} {
		if err := l.CreateAccount(id); err != nil {
			t.Fatalf("CreateAccount(%q): %v", id, err)
		}
		checkBalance(t, l, id, 0)
	}
}

func TestRejectedAccountCreation(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		want error
	}{
		{"empty ID", "", ledger.ErrInvalidAccountID},
		{"duplicate ID", "alice", ledger.ErrAccountExists},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedgerWithBalance(t, 42)
			if err := l.CreateAccount(tc.id); !errors.Is(err, tc.want) {
				t.Errorf("CreateAccount(%q) error = %v, want %v", tc.id, err, tc.want)
			}
			checkBalance(t, l, "alice", 42)
		})
	}
}

func TestBalanceErrors(t *testing.T) {
	for _, tc := range []struct {
		id   string
		want error
	}{
		{"", ledger.ErrInvalidAccountID},
		{"missing", ledger.ErrAccountNotFound},
	} {
		t.Run(tc.want.Error(), func(t *testing.T) {
			l := newLedgerWithBalance(t, 42)
			got, err := l.Balance(tc.id)
			if got != 0 || !errors.Is(err, tc.want) {
				t.Errorf("Balance(%q) = (%d, %v), want (0, %v)", tc.id, got, err, tc.want)
			}
			checkBalance(t, l, "alice", 42)
		})
	}
}

func TestDepositAndWithdraw(t *testing.T) {
	deposit := (*ledger.Ledger).Deposit
	withdraw := (*ledger.Ledger).Withdraw
	const max = math.MaxUint64
	tests := []struct {
		name      string
		operation func(*ledger.Ledger, string, uint64) error
		id        string
		initial   uint64
		amount    uint64
		want      uint64
		wantErr   error
	}{
		{"deposit", deposit, "alice", 20, 5, 25, nil},
		{"withdraw", withdraw, "alice", 20, 5, 15, nil},
		{"deposit maximum", deposit, "alice", 0, max, max, nil},
		{"reach maximum", deposit, "alice", max - 1, 1, max, nil},
		{"overflow by one", deposit, "alice", max, 1, max, ledger.ErrOverflow},
		{"exceed remaining capacity", deposit, "alice", max - 1, 2, max - 1, ledger.ErrOverflow},
		{"withdraw exact balance", withdraw, "alice", 20, 20, 0, nil},
		{"withdraw maximum", withdraw, "alice", max, max, 0, nil},
		{"overdraw", withdraw, "alice", 20, 21, 20, ledger.ErrInsufficientFunds},
		{"withdraw from empty account", withdraw, "alice", 0, 1, 0, ledger.ErrInsufficientFunds},
		{"zero deposit", deposit, "alice", 20, 0, 20, ledger.ErrInvalidAmount},
		{"zero withdrawal", withdraw, "alice", 20, 0, 20, ledger.ErrInvalidAmount},
		{"deposit missing account", deposit, "missing", 20, 1, 20, ledger.ErrAccountNotFound},
		{"withdraw missing account", withdraw, "missing", 20, 1, 20, ledger.ErrAccountNotFound},
		{"deposit empty ID", deposit, "", 20, 1, 20, ledger.ErrInvalidAccountID},
		{"withdraw empty ID", withdraw, "", 20, 1, 20, ledger.ErrInvalidAccountID},
		{"ID before amount", deposit, "", 20, 0, 20, ledger.ErrInvalidAccountID},
		{"amount before lookup", withdraw, "missing", 20, 0, 20, ledger.ErrInvalidAmount},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedgerWithBalance(t, tc.initial)
			if err := l.CreateAccount("bob"); err != nil {
				t.Fatal(err)
			}
			if err := l.Deposit("bob", 7); err != nil {
				t.Fatal(err)
			}

			err := tc.operation(l, tc.id, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want %v", err, tc.wantErr)
			}
			checkBalance(t, l, "alice", tc.want)
			checkBalance(t, l, "bob", 7)
			if tc.id == "missing" {
				if _, err := l.Balance(tc.id); !errors.Is(err, ledger.ErrAccountNotFound) {
					t.Errorf("missing account after rejection: got %v, want ErrAccountNotFound", err)
				}
			}
		})
	}
}

// Each goroutine owns one result slot. The caller reads them only after Wait.
func runConcurrently(n int, operation func(int) error) []error {
	results := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			results[i] = operation(i)
		})
	}
	close(start)
	wg.Wait()
	return results
}

func TestConcurrentContention(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*testing.T) *ledger.Ledger
		operation func(*ledger.Ledger) error
		rejection error
		want      uint64
	}{
		{
			"create same account",
			func(*testing.T) *ledger.Ledger { return ledger.NewLedger() },
			func(l *ledger.Ledger) error { return l.CreateAccount("alice") },
			ledger.ErrAccountExists, 0,
		},
		{
			"withdraw competing funds",
			func(t *testing.T) *ledger.Ledger { return newLedgerWithBalance(t, 100) },
			func(l *ledger.Ledger) error { return l.Withdraw("alice", 80) },
			ledger.ErrInsufficientFunds, 20,
		},
		{
			"deposit near maximum",
			func(t *testing.T) *ledger.Ledger { return newLedgerWithBalance(t, math.MaxUint64-1) },
			func(l *ledger.Ledger) error { return l.Deposit("alice", 1) },
			ledger.ErrOverflow, math.MaxUint64,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.setup(t)
			results := runConcurrently(32, func(int) error { return tc.operation(l) })
			successes := 0
			for _, err := range results {
				if err == nil {
					successes++
				} else if !errors.Is(err, tc.rejection) {
					t.Errorf("unexpected error: %v", err)
				}
			}
			if successes != 1 {
				t.Errorf("got %d successes, want 1", successes)
			}
			checkBalance(t, l, "alice", tc.want)
		})
	}
}

func TestConcurrentDepositsAndReads(t *testing.T) {
	const deposits = 100
	l := newLedgerWithBalance(t, 0)
	results := runConcurrently(2*deposits, func(i int) error {
		if i%2 == 0 {
			return l.Deposit("alice", 1)
		}
		balance, err := l.Balance("alice")
		if err != nil {
			return err
		}
		if balance > deposits {
			return fmt.Errorf("balance %d exceeds all scheduled deposits", balance)
		}
		return nil
	})
	for _, err := range results {
		if err != nil {
			t.Error(err)
		}
	}
	checkBalance(t, l, "alice", deposits)
}
