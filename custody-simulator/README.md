# Secure Digital Asset Custody Simulator

Stage 1C tests the in-memory ledger under contention, mixed requests and arithmetic boundaries. **v0.1 remains in progress.** The ledger uses the Go standard library and stores one asset in indivisible units.

- [Stage 1C verification and interview guide](STAGE-1C.md) covers all seven scenarios, seeded workloads, request reconciliation and a live demo.
- [Stage 1B design and interview guide](STAGE-1B.md) covers transfer rules, financial invariants, history replay and the concurrent transfer demo.
- [Stage 1A design and interview guide](STAGE-1A.md) covers the original account API, locking decisions and validation rules.

## Ledger API

Import `bit-preparation/custody-simulator/ledger` and construct a ledger with `ledger.NewLedger()`. Share the returned pointer between goroutines. Copying a ledger would give the same map two independent locks.

| Operation | Behavior |
|---|---|
| `NewLedger() *Ledger` | Creates an empty ledger with its own account map and lock. |
| `CreateAccount(id string) error` | Opens an account at zero. A duplicate leaves the original balance intact. |
| `Balance(id string) (uint64, error)` | Returns a balance by value. Check the error to distinguish a missing account from a zero balance. |
| `Deposit(id string, amount uint64) error` | Adds a positive amount within the available numeric range. |
| `Withdraw(id string, amount uint64) error` | Subtracts a positive amount up to and including the available balance. |
| `Transfer(from, to string, amount uint64) error` | Moves units between two distinct existing accounts and records a single transfer. |
| `History() []Transaction` | Returns an independent copy of committed financial operations in ID order. |
| `TotalHoldings() (uint64, error)` | Sums balances under the read lock. Returns zero and `ErrOverflow` if the sum exceeds `uint64`. |

IDs are exact, case-sensitive strings. Only the empty string is invalid. Whitespace is preserved.

Use `errors.Is` with the sentinel errors in [errors.go](ledger/errors.go). Methods taking IDs validate them first (`ErrInvalidAccountID`). Creation rejects duplicates (`ErrAccountExists`). Financial operations reject zero (`ErrInvalidAmount`). Transfers then reject matching IDs (`ErrSameAccount`) before looking up both accounts. A missing account returns `ErrAccountNotFound`.

## How updates stay atomic

[ledger.go](ledger/ledger.go) stores private account values in a `map[string]account`. One `sync.RWMutex` protects the entire ledger. Readers can share the read lock. Writers serialize even when they target different accounts.

Each financial operation holds the exclusive lock from validation through all balance changes and the [transaction append](ledger/transaction.go). This prevents two withdrawals from both spending the same available funds. A writer looks up the account directly because calling `Balance` while holding the write lock would deadlock.

- Deposits reject `amount > math.MaxUint64 - balance` with `ErrOverflow`. Checking the remaining capacity avoids evaluating an overflowing sum.
- Withdrawals reject `amount > balance` with `ErrInsufficientFunds`. Equality is valid and leaves zero.
- Transfers check source funds and destination capacity before changing either balance. A rejection preserves all balances, history and the next transaction ID.

IDs begin at 1 per ledger and follow commit order. UTC timestamps are informational. Only successful deposits, withdrawals and transfers generate records. A history copy and a holdings scan each observe a consistent state. A write can occur between two separate calls.

## Verification

Run these commands from the repository root to check the simulator independently.

```powershell
go test -count=1 -cover ./custody-simulator/...
go vet ./custody-simulator/...
go test -race ./custody-simulator/...
```

[ledger_test.go](ledger/ledger_test.go) exercises the public API, including rejection paths, boundary arithmetic and concurrent access. With 100 units available and 32 concurrent withdrawals of 80, exactly one must succeed, the others must report insufficient funds, and 20 units must remain. Checking all three outcomes can expose a logical error even if individual map accesses are synchronized.

The [mixed workload](ledger/stress_test.go) makes 6,400 requests across 20 accounts. After writers finish, [reconciliation](ledger/reconciliation_test.go) compares committed records with successful requests and checks the sum of balances. [Replay](ledger/invariants_test.go) verifies every intermediate balance and compares each final account with the ledger.

On 2026-12-16, tests, vet and race detection passed across the root module. The [Stage 1C verification record](../PROGRESS.md#2026-12-16---custody-simulator-stage-1c) includes timings, coverage and 30 shuffled race-enabled ledger runs.

## Remaining work

Stage 1D is the independent architecture and implementation review. History grows with each successful financial operation. All balances and records disappear when the process exits. Repeating a successful deposit credits the account again. Persistence and duplicate request detection remain deferred.
