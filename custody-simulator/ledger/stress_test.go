package ledger_test

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"testing"
	"time"

	"bit-preparation/custody-simulator/ledger"
)

type workloadConfig struct {
	accounts, workers, attemptsPerWorker int
	initial                              uint64
	seed                                 int64
}

type attempt struct {
	op      operation
	wantErr error
}

func TestMixedWorkload(t *testing.T) {
	seed := int64(20261216)
	if value := os.Getenv("LEDGER_STRESS_SEED"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			t.Fatalf("LEDGER_STRESS_SEED=%q: %v", value, err)
		}
		seed = parsed
	}
	t.Run("default", func(t *testing.T) {
		runWorkload(t, workloadConfig{
			accounts: 20, initial: 10_000, workers: 32, attemptsPerWorker: 200, seed: seed,
		})
	})
	// Even after every possible withdrawal the sum still exceeds uint64.
	t.Run("aggregate_overflow", func(t *testing.T) {
		runWorkload(t, workloadConfig{
			accounts: 4, initial: math.MaxUint64 / 2, workers: 4, attemptsPerWorker: 100, seed: seed,
		})
	})
}

// Generate all inputs on one goroutine. Shuffling complete blocks of 20
// requests preserves the exact mix even if the execution order changes.
func generateWorkload(ids []string, n int, seed int64) []attempt {
	rng := rand.New(rand.NewSource(seed))
	requests := make([]attempt, n)
	seen := make(map[string]int)
	for i := range requests {
		index := rng.Intn(len(ids))
		id := ids[index]
		amount := uint64(1 + rng.Intn(10))
		var op operation
		slot := i % 20
		switch {
		case slot < 5:
			op = operation{"deposit", "", id, amount}
		case slot < 10:
			op = operation{"withdrawal", id, "", amount}
		case slot < 16:
			other := (index + 1 + rng.Intn(len(ids)-1)) % len(ids)
			op = operation{"transfer", id, ids[other], amount}
		case slot < 18:
			op = operation{kind: "balance", from: id}
		case slot == 18:
			op = operation{kind: "holdings"}
		default:
			op = operation{kind: "history"}
		}
		seen[op.kind]++
		req := attempt{op: op}
		if seen[op.kind]%10 == 0 {
			req = rejectionCase(op, seen[op.kind]/10-1)
		}
		requests[i] = req
	}
	rng.Shuffle(n, func(i, j int) { requests[i], requests[j] = requests[j], requests[i] })
	return requests
}

// Each invalid input has a single expected error, independent of scheduling.
// Read-only calls without parameters have no invalid input to inject.
func rejectionCase(op operation, index int) attempt {
	switch op.kind {
	case "deposit":
		switch index % 4 {
		case 0:
			return attempt{operation{"deposit", "", "", op.amount}, ledger.ErrInvalidAccountID}
		case 1:
			return attempt{operation{"deposit", "", "missing", op.amount}, ledger.ErrAccountNotFound}
		case 2:
			return attempt{operation{"deposit", "", op.to, 0}, ledger.ErrInvalidAmount}
		default:
			return attempt{operation{"deposit", "", op.to, math.MaxUint64}, ledger.ErrOverflow}
		}
	case "withdrawal":
		switch index % 3 {
		case 0:
			return attempt{operation{"withdrawal", op.from, "", 0}, ledger.ErrInvalidAmount}
		case 1:
			return attempt{operation{"withdrawal", "missing", "", op.amount}, ledger.ErrAccountNotFound}
		default:
			return attempt{operation{"withdrawal", op.from, "", math.MaxUint64}, ledger.ErrInsufficientFunds}
		}
	case "transfer":
		switch index % 5 {
		case 0:
			return attempt{operation{"transfer", op.from, op.from, op.amount}, ledger.ErrSameAccount}
		case 1:
			return attempt{operation{"transfer", op.from, op.to, 0}, ledger.ErrInvalidAmount}
		case 2:
			return attempt{operation{"transfer", op.from, "", op.amount}, ledger.ErrInvalidAccountID}
		case 3:
			return attempt{operation{"transfer", op.from, "missing", op.amount}, ledger.ErrAccountNotFound}
		default:
			return attempt{operation{"transfer", op.from, op.to, math.MaxUint64}, ledger.ErrInsufficientFunds}
		}
	case "balance":
		if index%2 == 0 {
			return attempt{operation{kind: "balance"}, ledger.ErrInvalidAccountID}
		}
		return attempt{operation{kind: "balance", from: "missing"}, ledger.ErrAccountNotFound}
	default:
		return attempt{op: op}
	}
}

// Bound every possible prefix without assuming any particular order. The
// config caps the number of requests, and ordinary amounts are at most 10.
type readBounds struct {
	minBalance, maxBalance uint64
	minTotal, maxTotal     uint64
	minRecords, maxRecords int
	overflow               bool
}

func workloadBounds(t *testing.T, cfg workloadConfig, requests []attempt) readBounds {
	t.Helper()
	debits := make(map[string]uint64)
	writes := 0
	var maxDebit, deposits, withdrawals uint64
	for _, req := range requests {
		if req.wantErr != nil {
			continue
		}
		op := req.op
		if op.kind == "deposit" || op.kind == "withdrawal" || op.kind == "transfer" {
			writes++
		}
		if op.kind == "withdrawal" || op.kind == "transfer" {
			debits[op.from] += op.amount
			maxDebit = max(maxDebit, debits[op.from])
		}
		switch op.kind {
		case "deposit":
			deposits += op.amount
		case "withdrawal":
			withdrawals += op.amount
		}
	}
	if maxDebit >= cfg.initial {
		t.Fatalf("ordinary debits can exhaust an account: %d against %d initial units", maxDebit, cfg.initial)
	}
	bounds := readBounds{
		minBalance: cfg.initial - maxDebit,
		maxBalance: cfg.initial + 10*uint64(len(requests)),
		minRecords: cfg.accounts,
		maxRecords: cfg.accounts + writes,
	}
	start := new(big.Int).SetUint64(cfg.initial)
	start.Mul(start, big.NewInt(int64(cfg.accounts)))
	low := new(big.Int).Sub(start, new(big.Int).SetUint64(withdrawals))
	high := new(big.Int).Add(start, new(big.Int).SetUint64(deposits))
	if low.IsUint64() != high.IsUint64() {
		t.Fatal("choose a workload whose aggregate stays on one side of MaxUint64")
	}
	bounds.overflow = !low.IsUint64()
	if !bounds.overflow {
		bounds.minTotal, bounds.maxTotal = low.Uint64(), high.Uint64()
	}
	return bounds
}

func executeRequest(l *ledger.Ledger, op operation, bounds readBounds) error {
	switch op.kind {
	case "deposit":
		return l.Deposit(op.to, op.amount)
	case "withdrawal":
		return l.Withdraw(op.from, op.amount)
	case "transfer":
		return l.Transfer(op.from, op.to, op.amount)
	case "balance":
		balance, err := l.Balance(op.from)
		if err != nil && balance != 0 {
			return fmt.Errorf("failed balance lookup returned %d units", balance)
		}
		if err == nil && (balance < bounds.minBalance || balance > bounds.maxBalance) {
			return fmt.Errorf("balance %d outside [%d, %d]", balance, bounds.minBalance, bounds.maxBalance)
		}
		return err
	case "holdings":
		total, err := l.TotalHoldings()
		if bounds.overflow {
			if total != 0 || !errors.Is(err, ledger.ErrOverflow) {
				return fmt.Errorf("holdings (%d, %v), want (0, ErrOverflow)", total, err)
			}
			return nil
		}
		if err != nil || total < bounds.minTotal || total > bounds.maxTotal {
			return fmt.Errorf("holdings (%d, %v), want [%d, %d] without error", total, err, bounds.minTotal, bounds.maxTotal)
		}
	case "history":
		// Inspect in place so hundreds of full snapshots aren't retained.
		history := l.History()
		if len(history) < bounds.minRecords || len(history) > bounds.maxRecords {
			return fmt.Errorf("history length %d outside [%d, %d]", len(history), bounds.minRecords, bounds.maxRecords)
		}
		for i, tx := range history {
			if tx.ID != uint64(i)+1 {
				return fmt.Errorf("history index %d: got ID %d", i, tx.ID)
			}
		}
	default:
		return fmt.Errorf("unknown request kind %q", op.kind)
	}
	return nil
}

func runWorkload(t *testing.T, cfg workloadConfig) {
	t.Helper()
	t.Logf("workload %+v", cfg)
	if cfg.accounts < 2 || cfg.accounts > 100 || cfg.workers < 1 || cfg.workers > 64 ||
		cfg.attemptsPerWorker < 1 || cfg.attemptsPerWorker > 400 || cfg.initial == 0 || cfg.initial > math.MaxUint64/2 {
		t.Fatal("configuration exceeds the bounded test workload")
	}
	l := ledger.NewLedger()
	ids := make([]string, cfg.accounts)
	successes := make(map[operation]int)
	for i := range ids {
		ids[i] = fmt.Sprintf("account-%02d", i)
		requireSuccess(t, l.CreateAccount(ids[i]))
		requireSuccess(t, l.Deposit(ids[i], cfg.initial))
		successes[operation{"deposit", "", ids[i], cfg.initial}]++
	}
	requests := generateWorkload(ids, cfg.workers*cfg.attemptsPerWorker, cfg.seed)
	bounds := workloadBounds(t, cfg, requests)
	// Workers own disjoint result ranges. No assertions or shared counters
	// run on worker goroutines. Joining them makes final reconciliation safe.
	outcomes := make([]error, len(requests))
	results := runWithin(t, 30*time.Second, cfg.workers, func(worker int) error {
		start := worker * cfg.attemptsPerWorker
		for i := start; i < start+cfg.attemptsPerWorker; i++ {
			req := requests[i]
			outcomes[i] = executeRequest(l, req.op, bounds)
			if !errors.Is(outcomes[i], req.wantErr) {
				return fmt.Errorf("seed=%d worker=%d request=%d %+v: got %v, want %v",
					cfg.seed, worker, i, req.op, outcomes[i], req.wantErr)
			}
		}
		return nil
	})
	for _, err := range results {
		requireSuccess(t, err)
	}
	writes, rejected := 0, 0
	for i, req := range requests {
		if outcomes[i] != nil {
			rejected++
			continue
		}
		switch req.op.kind {
		case "deposit", "withdrawal", "transfer":
			successes[req.op]++
			writes++
		}
	}
	t.Logf("seed=%d attempts=%d committed=%d rejected=%d reads=%d initial_deposits=%d",
		cfg.seed, len(requests), writes, rejected, len(requests)-writes-rejected, cfg.accounts)
	reconcile(t, l, ids, successes)
}
