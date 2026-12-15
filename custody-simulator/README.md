# Secure Digital Asset Custody Simulator

Stage 1A implements an in-memory ledger in the existing `bit-preparation` Go module. **v0.1 remains in progress.** The ledger uses the standard library and stores balances in indivisible asset units.

See the [Stage 1A design and interview guide](STAGE-1A.md) for all 12 requirements, [business validation rules](STAGE-1A.md#business-validation-rules), [non-functional requirements](STAGE-1A.md#non-functional-requirements), design trade-offs and a live concurrency demo.

## Ledger API

Import `bit-preparation/custody-simulator/ledger` and construct a ledger with `ledger.NewLedger()`. Share the returned pointer between goroutines. Copying a ledger would give the same map two independent locks.

| Operation | Behavior |
|---|---|
| `NewLedger() *Ledger` | Creates an empty ledger with its own account map and lock. |
| `CreateAccount(id string) error` | Opens an account at zero. A duplicate leaves the original balance intact. |
| `Balance(id string) (uint64, error)` | Returns a balance by value. Check the error to distinguish a missing account from a zero balance. |
| `Deposit(id string, amount uint64) error` | Adds a positive amount within the available numeric range. |
| `Withdraw(id string, amount uint64) error` | Subtracts a positive amount up to and including the available balance. |

IDs are exact, case-sensitive strings. Only the empty string is invalid. Whitespace is preserved.

Use `errors.Is` with the sentinel errors in [errors.go](ledger/errors.go). All operations check the ID first (`ErrInvalidAccountID`). Creation rejects duplicates (`ErrAccountExists`). Deposits and withdrawals reject zero (`ErrInvalidAmount`) before looking up the account. A missing account returns `ErrAccountNotFound`.

## How updates stay atomic

[ledger.go](ledger/ledger.go) stores private account values in a `map[string]account`. One `sync.RWMutex` protects the entire ledger. Readers can share the read lock. Writers serialize even when they target different accounts.

Each write holds the exclusive lock from validation through the final map assignment. This prevents two withdrawals from both spending the same available funds. A writer looks up the account directly because calling `Balance` while holding the write lock would deadlock.

- Deposits reject `amount > math.MaxUint64 - balance` with `ErrOverflow`. Checking the remaining capacity avoids evaluating an overflowing sum.
- Withdrawals reject `amount > balance` with `ErrInsufficientFunds`. Equality is valid and leaves zero.
- A map lookup gives the method a copy of the account. The method writes it back only after every check succeeds. A rejected operation leaves the map unchanged.

## Verification

Run these commands from the repository root to check the simulator independently.

```powershell
go test -count=1 -cover ./custody-simulator/...
go vet ./custody-simulator/...
go test -race ./custody-simulator/...
```

[ledger_test.go](ledger/ledger_test.go) exercises the public API, including rejection paths, boundary arithmetic and concurrent access. With 100 units available and 32 concurrent withdrawals of 80, exactly one must succeed, the others must report insufficient funds, and 20 units must remain. Checking all three outcomes can expose a logical error even if individual map accesses are synchronized.

On 2026-12-16, tests, vet and race detection passed across the root Go module. The race detector also passed ten shuffled runs of the ledger tests. See [the verification record](../PROGRESS.md#2026-12-16---custody-simulator-stage-1a) for command results and Windows setup details.

## Remaining work

All balances disappear when the process exits. The ledger has no transaction history, transfers, total holdings or duplicate transaction detection. Repeating a successful deposit credits the account again. Stage 1B will introduce transaction recording and checks for the full financial invariants.
