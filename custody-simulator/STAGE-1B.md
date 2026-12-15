# Stage 1B · Atomic transfers and transaction history

**Secure Digital Asset Custody Simulator · Go 1.27 · v0.1 in progress**

## The problem in 30 seconds

Alice has 100 units. Bob already holds the maximum representable balance. If the ledger debits Alice before checking Bob's capacity, a failed transfer can cost Alice money. A lock alone cannot undo that debit.

The ledger validates **both sides before changing either**. One write lock covers the checks, both balance updates and a single transfer record. A rejection leaves the balances and history untouched. A successful transfer changes ownership while preserving total holdings.

[Business rules](#business-validation-rules) · [Architecture](#architecture-and-lock-boundaries) · [Accounting checks](#financial-invariants) · [Live demo](#live-demo)

## Functional requirements

| Operation | Outcome | Evidence |
|---|---|---|
| `Transfer(from, to string, amount uint64) error` | Move exactly the requested units between distinct existing accounts. Spending the full source balance and filling the destination exactly are both valid. | [Transfer cases](ledger/transfer_test.go#L29-L63) |
| `Deposit` and `Withdraw` | Preserve [Stage 1A validation](STAGE-1A.md#business-validation-rules) and record each success once. | [Original tests](ledger/ledger_test.go) and [record contents](ledger/transaction_test.go#L32-L52) |
| `History() []Transaction` | Return a caller-owned snapshot, in commit order, including only successful financial operations. | [Snapshot isolation](ledger/transaction_test.go#L84-L100) |
| `TotalHoldings() (uint64, error)` | Sum all current balances under a read lock. Empty ledgers return zero and no error. An unrepresentable sum returns zero and `ErrOverflow`. | [Aggregate boundaries](ledger/invariants_test.go#L21-L48) |

### Transaction lifecycle

The [transaction model](ledger/transaction.go#L5-L23) uses a named string type with constants `TransactionDeposit`, `TransactionWithdrawal` and `TransactionTransfer`. A record contains a `uint64` ID and amount, a type, two string endpoints and a UTC `time.Time` timestamp. An empty endpoint denotes a movement across the ledger boundary.

For two newly created accounts, the following sequence leaves Alice with 70 units and Bob with 23. Each row shows one transaction. The timestamp is omitted for clarity.

| ID | Type | From | To | Amount | Holdings after commit |
|---|---|---|---|---:|---:|
| 1 | deposit | `""` | alice | 100 | 100 |
| 2 | transfer | alice | bob | 30 | 100 |
| 3 | withdrawal | bob | `""` | 7 | 93 |

Account creation, reads and failed requests produce no record and consume no ID. A rejected transfer between rows 1 and 2 would leave the next ID at 2. Each ledger starts at 1. IDs have no meaning across restarts or independent instances.

## Business validation rules

[Transfer](ledger/ledger.go#L107-L141) evaluates the following checks in order. Callers can identify the first failure with `errors.Is`.

| Order | Rejection condition | Sentinel |
|---|---|---|
| 1 | Either ID equals `""`. Case and whitespace are preserved. | `ErrInvalidAccountID` |
| 2 | Amount equals zero. | `ErrInvalidAmount` |
| 3 | The two IDs match exactly, even if the account is missing. | `ErrSameAccount` |
| 4 | The source or destination does not exist. | `ErrAccountNotFound` |
| 5 | Amount exceeds the source balance. | `ErrInsufficientFunds` |
| 6 | Amount exceeds `math.MaxUint64 - destination.balance`. | `ErrOverflow` |

If the source lacks funds and the destination is full, the caller receives `ErrInsufficientFunds`. The [rejection tests](ledger/transfer_test.go#L65-L105) cover simultaneous failures, both balances and the entire prior history.

## Architecture and lock boundaries

```text
                 Goroutines sharing one *Ledger
                      /                 \
       Balance, History,             CreateAccount, Deposit,
       TotalHoldings                 Withdraw, Transfer
               |                              |
             RLock                           Lock
                  \                         /
                      One sync.RWMutex
                     /                 \
         map[string]account         []Transaction
           current balances        append-only history
```

- **Writes.** Each writer acquires the lock before validation. Financial methods update their account values and call [recordTransactionLocked](ledger/transaction.go#L25-L36) before unlocking. This helper assumes the write lock is held. It assigns `uint64(len(history)) + 1` and appends the record. The exclusive lock makes this order the order of committed operations, even when timestamps tie or the clock moves backwards.
- **Reads.** [History](ledger/transaction.go#L38-L48) copies all records under the read lock. [TotalHoldings](ledger/ledger.go#L143-L157) holds the read lock throughout the scan. Each call observes one consistent state. Two separate calls can observe different states if a writer runs between them.
- **Lock discipline.** A writer accesses the private account map directly. Calling public balance methods under the write lock would deadlock. Calling withdrawal and deposit separately would also allow a partial transfer and produce two misleading records.

## Financial invariants

| Invariant | Evidence |
|---|---|
| Every balance stays between zero and `math.MaxUint64`. | [Replay](ledger/invariants_test.go#L82-L149) checks the range after every debit and credit, including intermediate balances. |
| A transfer preserves the sum of balances. | [Three accounts](ledger/invariants_test.go#L50-L66) retain 107 units through three transfers. A withdrawal of 12 then reduces the sum to 95. |
| Sum of balances equals cumulative deposits minus cumulative withdrawals. | [Large-value scenario](ledger/invariants_test.go#L68-L80) compares independently calculated flows against actual balances even when the sum exceeds `uint64`. |
| A rejection changes no balance, record or next ID. | [Rejected operations followed by success](ledger/transaction_test.go#L54-L82) and [transfer failures](ledger/transfer_test.go#L65-L105). |
| Each successful financial operation has one record in order. | [Competing transfers](ledger/transfer_test.go#L107-L130) and [concurrent senders](ledger/transaction_test.go#L102-L174) check counts, outcomes and sequential IDs. |
| Replaying history reproduces account balances. | Tests start every known account at zero, replay all endpoints in order, then compare each result with `Balance` after writers finish. History alone cannot identify unused accounts because creation has no record. |

### Why can a valid ledger report overflow?

Let `M = math.MaxUint64`. Alice holds `M` and Bob holds 1. Both balances fit, while their sum is `M + 1`. Each step of the holdings scan checks `balance > M - runningTotal` before adding. The caller receives `(0, ErrOverflow)`. Withdrawing one unit restores a representable total.

The same issue applies to lifetime flows. Deposit `M`, withdraw `M`, then deposit `M` again. The balance is `M` but total deposits equal `2 × M`. Tests use `math/big.Int` to avoid wrapping the expected answer. Production amounts and balances remain `uint64`.

## Non-functional requirements and trade-offs

| Concern | Decision and limit |
|---|---|
| Concurrent access | Readers can overlap. The single lock serializes writers across accounts. A long history copy or holdings scan can delay a writer. |
| Encapsulation | A new slice protects internal records from caller edits. The current fields are safe to copy by value. Future mutable fields such as maps or slices would need independent copies. |
| Cost | With A accounts and T transactions, holdings takes O(A) time and O(1) extra space. History takes O(T) time and space. Financial writes use a constant number of map operations and an amortized O(1) append. A growing slice may need to copy existing records. |
| Maintainability | The existing Go module and standard library suffice. Computing holdings on demand avoids a second total that could drift from the map. |
| Durability and retries | Balances and history live in memory and disappear on process exit. Repeating a successful request can apply it twice. A transaction ID identifies a committed record and cannot deduplicate client retries. |

## Live demo

Run from the repository root with the [transfer](ledger/transfer_test.go), [history](ledger/transaction_test.go) and [replay](ledger/invariants_test.go) tests open.

```powershell
go test -v -count=1 -run '^(TestConcurrentTransfers|TestConcurrentHistory|TestReplayBeyondUint64)$' ./custody-simulator/ledger
```

**What happens when 32 callers each try to transfer 80 from an account holding 100?** One succeeds and 31 receive `ErrInsufficientFunds`. The balances are 20 and 80. History contains only the original deposit and the winning transfer.

**What should readers see during writes?** Each snapshot must match the first N records of the final history for some N. The concurrent test also checks that every sender funded its transfer before spending and that no sender's operations were lost or duplicated.

**Does passing the race detector prove conservation?** It detects data races in observed executions. Separate assertions check the accounting rules, transaction order and number of successful calls.

The [verification record](../PROGRESS.md#2026-12-16---custody-simulator-stage-1b) includes the commands and results. [Stage 1C](STAGE-1C.md) extends this work with mixed-workload stress testing. v0.1 remains in progress.
