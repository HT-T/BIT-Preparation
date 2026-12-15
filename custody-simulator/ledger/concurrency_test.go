package ledger_test

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"bit-preparation/custody-simulator/ledger"
)

// runWithin bounds the wait for a batch. The buffered channel lets a slow
// batch deliver its result even if the test has already timed out.
func runWithin(t *testing.T, timeout time.Duration, n int, call func(int) error) []error {
	t.Helper()
	done := make(chan []error, 1)
	go func() { done <- runConcurrently(n, call) }()
	select {
	case results := <-done:
		return results
	case <-time.After(timeout):
		t.Fatalf("%d concurrent callers did not finish within %v", n, timeout)
		return nil
	}
}

func TestConcurrentThousandDeposits(t *testing.T) {
	l := newLedgerWithBalance(t, 0)
	results := runWithin(t, 10*time.Second, 1000, func(int) error {
		return l.Deposit("alice", 1)
	})
	for i, err := range results {
		if err != nil {
			t.Fatalf("deposit %d: %v", i, err)
		}
	}
	checkBalance(t, l, "alice", 1000)
	reconcile(t, l, []string{"alice"}, map[operation]int{
		{"deposit", "", "alice", 1}: 1000,
	})
}

func TestConcurrentWithdrawalsAndTransfers(t *testing.T) {
	l := newTransferLedger(t, 100, 0)
	results := runWithin(t, 10*time.Second, 100, func(i int) error {
		if i%2 == 0 {
			return l.Withdraw("alice", 10)
		}
		return l.Transfer("alice", "bob", 10)
	})
	var withdrawals, transfers, rejected int
	for i, err := range results {
		switch {
		case errors.Is(err, ledger.ErrInsufficientFunds):
			rejected++
		case err != nil:
			t.Fatalf("request %d: unexpected error %v", i, err)
		case i%2 == 0:
			withdrawals++
		default:
			transfers++
		}
	}
	if withdrawals+transfers != 10 || rejected != 90 {
		t.Fatalf("got %d withdrawals, %d transfers, %d rejections, want 10 successes and 90 rejections",
			withdrawals, transfers, rejected)
	}
	t.Logf("withdrawals=%d transfers=%d insufficient_funds=%d", withdrawals, transfers, rejected)
	checkBalance(t, l, "alice", 0)
	checkBalance(t, l, "bob", uint64(10*transfers))
	checkHoldings(t, l, uint64(100-10*withdrawals), nil)
	reconcile(t, l, []string{"alice", "bob"}, map[operation]int{
		{"deposit", "", "alice", 100}:    1,
		{"withdrawal", "alice", "", 10}:  withdrawals,
		{"transfer", "alice", "bob", 10}: transfers,
	})
}

func TestConcurrentBidirectionalTransfers(t *testing.T) {
	l := newTransferLedger(t, 10_000, 10_000)
	results := runWithin(t, 10*time.Second, 2000, func(i int) error {
		if i%2 == 0 {
			return l.Transfer("alice", "bob", 1)
		}
		return l.Transfer("bob", "alice", 1)
	})
	for i, err := range results {
		if err != nil {
			t.Fatalf("transfer %d: %v", i, err)
		}
	}
	checkBalance(t, l, "alice", 10_000)
	checkBalance(t, l, "bob", 10_000)
	checkHoldings(t, l, 20_000, nil)
	reconcile(t, l, []string{"alice", "bob"}, map[operation]int{
		{"deposit", "", "alice", 10_000}: 1,
		{"deposit", "", "bob", 10_000}:   1,
		{"transfer", "alice", "bob", 1}:  1000,
		{"transfer", "bob", "alice", 1}:  1000,
	})
}

func TestConcurrentTransferOverflow(t *testing.T) {
	const max = math.MaxUint64
	l := newTransferLedger(t, 100, max-1)
	results := runWithin(t, 10*time.Second, 32, func(int) error {
		return l.Transfer("alice", "bob", 1)
	})
	var succeeded, overflowed int
	for i, err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ledger.ErrOverflow):
			overflowed++
		default:
			t.Fatalf("transfer %d: unexpected error %v", i, err)
		}
	}
	if succeeded != 1 || overflowed != 31 {
		t.Fatalf("got %d successes, %d overflows, want 1 and 31", succeeded, overflowed)
	}
	checkBalance(t, l, "alice", 99)
	checkBalance(t, l, "bob", max)
	checkHoldings(t, l, 0, ledger.ErrOverflow)
	reconcile(t, l, []string{"alice", "bob"}, map[operation]int{
		{"deposit", "", "alice", 100}:   1,
		{"deposit", "", "bob", max - 1}: 1,
		{"transfer", "alice", "bob", 1}: 1,
	})
}

func TestConcurrentHoldings(t *testing.T) {
	l := newTransferLedger(t, 10_000, 10_000)
	// Each round starts four readers and four writers together and joins
	// them all. Even on one CPU, reads occur between batches of transfers.
	for round := range 8 {
		results := runWithin(t, 10*time.Second, 8, func(i int) error {
			for step := range 32 {
				if i < 4 {
					total, err := l.TotalHoldings()
					if err != nil || total != 20_000 {
						return fmt.Errorf("read %d: got (%d, %v), want (20000, nil)", step, total, err)
					}
					continue
				}
				from, to := "alice", "bob"
				if i%2 == 0 {
					from, to = to, from
				}
				if err := l.Transfer(from, to, 1); err != nil {
					return fmt.Errorf("transfer %d: %w", step, err)
				}
			}
			return nil
		})
		for i, err := range results {
			if err != nil {
				t.Fatalf("round %d caller %d: %v", round, i, err)
			}
		}
	}
	checkHoldings(t, l, 20_000, nil)
	reconcile(t, l, []string{"alice", "bob"}, map[operation]int{
		{"deposit", "", "alice", 10_000}: 1,
		{"deposit", "", "bob", 10_000}:   1,
		{"transfer", "alice", "bob", 1}:  512,
		{"transfer", "bob", "alice", 1}:  512,
	})
}
