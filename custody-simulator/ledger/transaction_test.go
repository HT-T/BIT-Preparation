package ledger_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"bit-preparation/custody-simulator/ledger"
)

// Expected records omit the clock reading. Only IDs establish commit order.
func checkHistory(t *testing.T, l *ledger.Ledger, want []ledger.Transaction) {
	t.Helper()
	got := l.History()
	if len(got) != len(want) {
		t.Fatalf("got %d transactions, want %d: %v", len(got), len(want), got)
	}
	for i, tx := range got {
		if tx.Timestamp.IsZero() || tx.Timestamp.Location() != time.UTC {
			t.Errorf("record %d has invalid UTC timestamp %v", i, tx.Timestamp)
		}
		tx.Timestamp = time.Time{}
		if tx != want[i] {
			t.Errorf("record %d = %+v, want %+v", i, tx, want[i])
		}
	}
}

func TestTransactionHistory(t *testing.T) {
	l := ledger.NewLedger()
	checkHistory(t, l, nil)
	requireSuccess(t, l.CreateAccount("alice"))
	requireSuccess(t, l.CreateAccount("bob"))
	checkHistory(t, l, nil)

	requireSuccess(t, l.Deposit("alice", 100))
	requireSuccess(t, l.Transfer("alice", "bob", 30))
	requireSuccess(t, l.Withdraw("bob", 7))
	checkHistory(t, l, []ledger.Transaction{
		{ID: 1, Type: "deposit", To: "alice", Amount: 100},
		{ID: 2, Type: "transfer", From: "alice", To: "bob", Amount: 30},
		{ID: 3, Type: "withdrawal", From: "bob", Amount: 7},
	})

	other := newLedgerWithBalance(t, 4)
	checkHistory(t, other, []ledger.Transaction{
		{ID: 1, Type: ledger.TransactionDeposit, To: "alice", Amount: 4},
	})
}

func TestRejectionsPreserveHistoryAndNextID(t *testing.T) {
	l := newTransferLedger(t, 10, 0)
	before := slices.Clone(l.History())
	checkRejected := func(got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		if after := l.History(); !slices.Equal(before, after) {
			t.Fatalf("rejection changed history from %v to %v", before, after)
		}
	}
	checkRejected(l.CreateAccount("alice"), ledger.ErrAccountExists)
	checkRejected(l.Deposit("", 1), ledger.ErrInvalidAccountID)
	checkRejected(l.Deposit("alice", 0), ledger.ErrInvalidAmount)
	checkRejected(l.Deposit("missing", 1), ledger.ErrAccountNotFound)
	checkRejected(l.Deposit("alice", math.MaxUint64), ledger.ErrOverflow)
	checkRejected(l.Withdraw("", 1), ledger.ErrInvalidAccountID)
	checkRejected(l.Withdraw("alice", 0), ledger.ErrInvalidAmount)
	checkRejected(l.Withdraw("missing", 1), ledger.ErrAccountNotFound)
	checkRejected(l.Withdraw("alice", 11), ledger.ErrInsufficientFunds)
	checkRejected(l.Transfer("alice", "alice", 1), ledger.ErrSameAccount)

	requireSuccess(t, l.Transfer("alice", "bob", 3))
	checkHistory(t, l, []ledger.Transaction{
		{ID: 1, Type: ledger.TransactionDeposit, To: "alice", Amount: 10},
		{ID: 2, Type: ledger.TransactionTransfer, From: "alice", To: "bob", Amount: 3},
	})
}

func TestHistorySnapshot(t *testing.T) {
	l := newLedgerWithBalance(t, 42)
	first := l.History()
	if len(first) != 1 {
		t.Fatalf("got %d records, want 1", len(first))
	}
	original := first[0]
	first[0] = ledger.Transaction{}
	second := l.History()
	if len(second) != 1 || second[0] != original {
		t.Fatalf("caller changed internal history: %v", second)
	}
	requireSuccess(t, l.Withdraw("alice", 2))
	if len(second) != 1 || second[0] != original {
		t.Errorf("previous snapshot changed after withdrawal: %v", second)
	}
}

func TestConcurrentHistory(t *testing.T) {
	const writers = 32
	l := newLedgerWithBalance(t, 0)
	ids := make([]string, writers)
	for i := range ids {
		ids[i] = fmt.Sprintf("sender-%d", i)
		requireSuccess(t, l.CreateAccount(ids[i]))
	}

	// Each sender must first fund its own transfer. Readers can observe
	// different prefixes, including the empty and fully committed history.
	snapshots := make([][]ledger.Transaction, writers)
	early := make([][]ledger.Transaction, writers)
	originals := make([][]ledger.Transaction, writers)
	results := runWithin(t, 10*time.Second, 2*writers, func(i int) error {
		if i >= writers {
			snapshots[i-writers] = l.History()
			return nil
		}
		if err := l.Deposit(ids[i], 1); err != nil {
			return err
		}
		// Each writer is guaranteed a nonempty snapshot with at least its
		// own transfer still to come, regardless of reader scheduling.
		early[i] = l.History()
		originals[i] = slices.Clone(early[i])
		return l.Transfer(ids[i], "alice", 1)
	})
	for _, err := range results {
		requireSuccess(t, err)
	}
	final := l.History()
	if len(final) != 2*writers {
		t.Fatalf("got %d records, want %d", len(final), 2*writers)
	}
	for i, snapshot := range snapshots {
		if len(snapshot) > len(final) || !slices.Equal(snapshot, final[:len(snapshot)]) {
			t.Errorf("snapshot %d is not a prefix of the final history", i)
		}
	}
	for i, snapshot := range early {
		if len(snapshot) == 0 || len(snapshot) >= len(final) || !slices.Equal(snapshot, final[:len(snapshot)]) {
			t.Fatalf("writer %d: expected a nonempty, strictly earlier prefix", i)
		}
		if !slices.Equal(snapshot, originals[i]) {
			t.Fatalf("writer %d: earlier snapshot changed during writes", i)
		}
	}
	committed := slices.Clone(final)
	early[0][0] = ledger.Transaction{}
	if !slices.Equal(l.History(), committed) || !slices.Equal(final, committed) || !slices.Equal(early[1], originals[1]) {
		t.Fatal("editing an earlier snapshot changed the ledger or another snapshot")
	}
	// The right total alone could hide one duplicated and one missing sender.
	deposits := make(map[string]int)
	transfers := make(map[string]int)
	for _, tx := range final {
		switch tx.Type {
		case ledger.TransactionDeposit:
			deposits[tx.To]++
		case ledger.TransactionTransfer:
			transfers[tx.From]++
		}
	}
	checkBalance(t, l, "alice", writers)
	for _, id := range ids {
		if deposits[id] != 1 || transfers[id] != 1 {
			t.Errorf("%s has %d deposits and %d transfers, want one each", id, deposits[id], transfers[id])
		}
		checkBalance(t, l, id, 0)
	}
	checkReplay(t, l, append(ids, "alice"))
}
