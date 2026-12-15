package ledger_test

import (
	"errors"
	"math"
	"math/big"
	"slices"
	"testing"

	"bit-preparation/custody-simulator/ledger"
)

func checkHoldings(t *testing.T, l *ledger.Ledger, want uint64, wantErr error) {
	t.Helper()
	got, err := l.TotalHoldings()
	if got != want || !errors.Is(err, wantErr) {
		t.Errorf("TotalHoldings() = (%d, %v), want (%d, %v)", got, err, want, wantErr)
	}
}

func TestTotalHoldings(t *testing.T) {
	t.Run("empty ledger", func(t *testing.T) {
		checkHoldings(t, ledger.NewLedger(), 0, nil)
	})
	for _, tc := range []struct {
		name       string
		alice, bob uint64
		want       uint64
		wantErr    error
	}{
		{"empty accounts", 0, 0, 0, nil},
		{"funded accounts", 100, 7, 107, nil},
		{"maximum", math.MaxUint64 - 1, 1, math.MaxUint64, nil},
		{"overflow by one", math.MaxUint64, 1, 0, ledger.ErrOverflow},
		{"two full accounts", math.MaxUint64, math.MaxUint64, 0, ledger.ErrOverflow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newTransferLedger(t, tc.alice, tc.bob)
			before := slices.Clone(l.History())
			checkHoldings(t, l, tc.want, tc.wantErr)
			checkBalance(t, l, "alice", tc.alice)
			checkBalance(t, l, "bob", tc.bob)
			if !slices.Equal(l.History(), before) {
				t.Error("TotalHoldings changed history")
			}
		})
	}
}

func TestTransferConservation(t *testing.T) {
	l := newTransferLedger(t, 100, 7)
	requireSuccess(t, l.CreateAccount("carol"))
	checkHoldings(t, l, 107, nil)
	requireSuccess(t, l.Transfer("alice", "bob", 30))
	checkHoldings(t, l, 107, nil)
	requireSuccess(t, l.Transfer("bob", "carol", 37))
	checkHoldings(t, l, 107, nil)
	requireSuccess(t, l.Transfer("carol", "alice", 5))
	checkHoldings(t, l, 107, nil)
	requireSuccess(t, l.Withdraw("carol", 12))
	checkHoldings(t, l, 95, nil)
	checkBalance(t, l, "alice", 75)
	checkBalance(t, l, "bob", 0)
	checkBalance(t, l, "carol", 20)
	checkReplay(t, l, []string{"alice", "bob", "carol"})
}

func TestReplayBeyondUint64(t *testing.T) {
	l := newTransferLedger(t, math.MaxUint64, 1)
	ids := []string{"alice", "bob"}
	checkReplay(t, l, ids)
	requireSuccess(t, l.Withdraw("alice", math.MaxUint64))
	checkHoldings(t, l, 1, nil)
	requireSuccess(t, l.Deposit("alice", math.MaxUint64))
	requireSuccess(t, l.Transfer("alice", "bob", 5))
	checkReplay(t, l, ids)
	requireSuccess(t, l.Withdraw("bob", 6))
	checkHoldings(t, l, math.MaxUint64-5, nil)
	checkReplay(t, l, ids)
}

// checkReplay runs after all writers finish. Account creation isn't recorded,
// so the test supplies the complete set of IDs, initially at zero.
func checkReplay(t *testing.T, l *ledger.Ledger, ids []string) {
	t.Helper()
	balances := make(map[string]*big.Int)
	for _, id := range ids {
		balances[id] = new(big.Int)
	}

	// Lifetime flows and the sum of valid balances can both exceed uint64.
	var deposits, withdrawals big.Int
	for i, tx := range l.History() {
		if tx.ID != uint64(i)+1 || tx.Amount == 0 {
			t.Fatalf("invalid transaction at index %d: %+v", i, tx)
		}
		amount := new(big.Int).SetUint64(tx.Amount)
		src, dst := balances[tx.From], balances[tx.To]
		switch tx.Type {
		case ledger.TransactionDeposit:
			if tx.From != "" || dst == nil {
				t.Fatalf("invalid deposit: %+v", tx)
			}
			deposits.Add(&deposits, amount)
		case ledger.TransactionWithdrawal:
			if src == nil || tx.To != "" {
				t.Fatalf("invalid withdrawal: %+v", tx)
			}
			withdrawals.Add(&withdrawals, amount)
		case ledger.TransactionTransfer:
			if src == nil || dst == nil || src == dst {
				t.Fatalf("invalid transfer: %+v", tx)
			}
		default:
			t.Fatalf("unknown transaction type: %q", tx.Type)
		}
		if src != nil {
			src.Sub(src, amount)
			if src.Sign() < 0 {
				t.Fatalf("negative balance after transaction %d", tx.ID)
			}
		}
		if dst != nil {
			dst.Add(dst, amount)
			if !dst.IsUint64() {
				t.Fatalf("balance overflow after transaction %d", tx.ID)
			}
		}
	}

	var total big.Int
	for id, expected := range balances {
		actual, err := l.Balance(id)
		requireSuccess(t, err)
		if actual != expected.Uint64() {
			t.Errorf("%q has %d units, replay produced %s", id, actual, expected)
		}
		total.Add(&total, new(big.Int).SetUint64(actual))
	}
	net := new(big.Int).Sub(&deposits, &withdrawals)
	if total.Cmp(net) != 0 {
		t.Errorf("balances sum to %s, deposits minus withdrawals = %s", &total, net)
	}
	if total.IsUint64() {
		checkHoldings(t, l, total.Uint64(), nil)
	} else {
		checkHoldings(t, l, 0, ledger.ErrOverflow)
	}
}
