package ledger_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"bit-preparation/custody-simulator/ledger"
)

func requireSuccess(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newTransferLedger(t *testing.T, alice, bob uint64) *ledger.Ledger {
	t.Helper()
	l := newLedgerWithBalance(t, alice)
	requireSuccess(t, l.CreateAccount("bob"))
	if bob > 0 {
		requireSuccess(t, l.Deposit("bob", bob))
	}
	return l
}

func TestTransfer(t *testing.T) {
	const max = math.MaxUint64
	for _, tc := range []struct {
		name               string
		alice, bob, amount uint64
		wantAlice, wantBob uint64
	}{
		{"partial", 100, 7, 30, 70, 37},
		{"exact balance", 100, 7, 100, 0, 107},
		{"reach destination maximum", 2, max - 1, 1, 1, max},
		{"move maximum", max, 0, max, 0, max},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newTransferLedger(t, tc.alice, tc.bob)
			before := l.History()
			requireSuccess(t, l.Transfer("alice", "bob", tc.amount))
			checkBalance(t, l, "alice", tc.wantAlice)
			checkBalance(t, l, "bob", tc.wantBob)
			after := l.History()
			if len(after) != len(before)+1 || !slices.Equal(after[:len(before)], before) {
				t.Fatalf("expected exactly one new record, before %v, after %v", before, after)
			}
		})
	}
}

func TestTransferDistinctIDs(t *testing.T) {
	l := newLedgerWithBalance(t, 2)
	for _, id := range []string{"Alice", " "} {
		requireSuccess(t, l.CreateAccount(id))
		requireSuccess(t, l.Transfer("alice", id, 1))
		checkBalance(t, l, id, 1)
	}
	checkBalance(t, l, "alice", 0)
}

func TestRejectedTransfer(t *testing.T) {
	const max = math.MaxUint64
	for _, tc := range []struct {
		name     string
		from, to string
		amount   uint64
		bob      uint64
		wantErr  error
	}{
		{"empty source", "", "bob", 1, 7, ledger.ErrInvalidAccountID},
		{"empty destination", "alice", "", 1, 7, ledger.ErrInvalidAccountID},
		{"IDs before amount", "", "", 0, 7, ledger.ErrInvalidAccountID},
		{"zero", "alice", "bob", 0, 7, ledger.ErrInvalidAmount},
		{"amount before same account", "alice", "alice", 0, 7, ledger.ErrInvalidAmount},
		{"same account", "alice", "alice", 1, 7, ledger.ErrSameAccount},
		{"same before lookup", "missing", "missing", 1, 7, ledger.ErrSameAccount},
		{"missing source", "missing", "bob", 1, 7, ledger.ErrAccountNotFound},
		{"missing destination", "alice", "missing", 1, 7, ledger.ErrAccountNotFound},
		{"lookup before funds", "alice", "missing", 101, 7, ledger.ErrAccountNotFound},
		{"insufficient funds", "alice", "bob", 101, 7, ledger.ErrInsufficientFunds},
		{"funds before overflow", "alice", "bob", 101, max, ledger.ErrInsufficientFunds},
		{"full destination", "alice", "bob", 1, max, ledger.ErrOverflow},
		{"exceed capacity", "alice", "bob", 2, max - 1, ledger.ErrOverflow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newTransferLedger(t, 100, tc.bob)
			before := slices.Clone(l.History())
			if err := l.Transfer(tc.from, tc.to, tc.amount); !errors.Is(err, tc.wantErr) {
				t.Fatalf("Transfer error = %v, want %v", err, tc.wantErr)
			}
			checkBalance(t, l, "alice", 100)
			checkBalance(t, l, "bob", tc.bob)
			if _, err := l.Balance("missing"); !errors.Is(err, ledger.ErrAccountNotFound) {
				t.Errorf("missing account lookup error = %v, want ErrAccountNotFound", err)
			}
			if after := l.History(); !slices.Equal(before, after) {
				t.Errorf("rejected transfer changed history from %v to %v", before, after)
			}
		})
	}
}

func TestConcurrentTransfers(t *testing.T) {
	l := newTransferLedger(t, 100, 0)
	results := runConcurrently(32, func(int) error {
		return l.Transfer("alice", "bob", 80)
	})
	successes := 0
	for _, err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, ledger.ErrInsufficientFunds) {
			t.Errorf("unexpected transfer error: %v", err)
		}
	}
	if successes != 1 {
		t.Errorf("got %d successful transfers, want 1", successes)
	}
	checkBalance(t, l, "alice", 20)
	checkBalance(t, l, "bob", 80)
	checkHoldings(t, l, 100, nil)
	checkHistory(t, l, []ledger.Transaction{
		{ID: 1, Type: ledger.TransactionDeposit, To: "alice", Amount: 100},
		{ID: 2, Type: ledger.TransactionTransfer, From: "alice", To: "bob", Amount: 80},
	})
}
