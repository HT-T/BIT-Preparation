package ledger_test

import (
	"math/big"
	"testing"

	"bit-preparation/custody-simulator/ledger"
)

// An operation is identified by its inputs. IDs and timestamps only exist
// after commit, and concurrent calls can complete in any order.
type operation struct {
	kind     string
	from, to string
	amount   uint64
}

// reconcile runs once all callers have finished. Counts include funding
// deposits and repeated identical requests, but exclude reads and failures.
func reconcile(t *testing.T, l *ledger.Ledger, ids []string, successes map[operation]int) {
	t.Helper()
	var net big.Int
	for op, count := range successes {
		units := new(big.Int).SetUint64(op.amount)
		units.Mul(units, big.NewInt(int64(count)))
		switch op.kind {
		case "deposit":
			net.Add(&net, units)
		case "withdrawal":
			net.Sub(&net, units)
		case "transfer":
			// An internal transfer has no effect on net assets.
		default:
			t.Fatalf("unexpected financial request: %+v", op)
		}
	}

	// Compare both directions so a missing record cannot cancel out a
	// duplicate with different endpoints or a different amount.
	recorded := make(map[operation]int)
	for _, tx := range l.History() {
		key := operation{string(tx.Type), tx.From, tx.To, tx.Amount}
		recorded[key]++
		if recorded[key] > successes[key] {
			t.Fatalf("transaction %d: unexpected occurrence %d of %+v, want %d",
				tx.ID, recorded[key], key, successes[key])
		}
	}
	for op, count := range successes {
		if recorded[op] != count {
			t.Fatalf("%+v: got %d records for %d successful requests", op, recorded[op], count)
		}
	}

	// Compare actual holdings directly with request outcomes, independently
	// of the transaction replay, even when the total cannot fit in uint64.
	var actual big.Int
	for _, id := range ids {
		balance, err := l.Balance(id)
		requireSuccess(t, err)
		actual.Add(&actual, new(big.Int).SetUint64(balance))
	}
	if actual.Cmp(&net) != 0 {
		t.Fatalf("balances sum to %s, successful requests imply %s", &actual, &net)
	}
	checkReplay(t, l, ids)
}
