# Secure Digital Asset Custody Simulator

**Stage 1A · In-memory ledger · Go 1.27 · v0.1 in progress**

## The problem in 30 seconds

An account holds 100 units. Thirty-two callers each try to withdraw 80 at the same time. **Exactly one withdrawal must succeed, 31 must fail, and 20 units must remain.** Which caller wins depends on scheduling.

The ledger keeps the balance check and the debit under one exclusive lock. Every later caller sees the updated balance. This makes the outcome easy to explain and test, at the cost of serializing writes even to unrelated accounts.

[Functional requirements](#functional-requirements-and-evidence) · [Business rules](#business-validation-rules) · [Non-functional requirements](#non-functional-requirements) · [Live demo](#live-demo)

## Architecture

The simulator is a Go package running inside one process. Callers share the pointer returned by `NewLedger()`. Each ledger owns an independent map and lock.

```text
                 Goroutines sharing one *Ledger
                  /                          \
             Balance             CreateAccount, Deposit, Withdraw
                |                             |
              RLock                         Lock
                  \                          /
                      One sync.RWMutex
                             |
                     map[string]account
                  "alice" -> {balance: 100}
                  "bob"   -> {balance:   7}
```

### Public API and lock boundaries

| Call | Lock held until return | Behavior |
|---|---|---|
| [`NewLedger() *Ledger`](ledger/ledger.go#L20-L22) | None | Allocate the map before sharing the ledger. |
| [`CreateAccount(id string) error`](ledger/ledger.go#L25-L38) | Write | Validate the ID, check uniqueness and insert an empty account. |
| [`Balance(id string) (uint64, error)`](ledger/ledger.go#L41-L53) | Read | Validate the ID and return a snapshot of the balance. A later write may change it immediately. |
| [`Deposit(id string, amount uint64) error`](ledger/ledger.go#L56-L77) | Write | Validate inputs, find the account, check remaining capacity and credit it. |
| [`Withdraw(id string, amount uint64) error`](ledger/ledger.go#L80-L101) | Write | Validate inputs, find the account, check available funds and debit it. |

### Decisions and trade-offs

| Decision | Reason and consequence |
|---|---|
| Store private account structs by value | The map key is the only copy of the ID. A lookup returns a copy of the account. Updating it requires an explicit map assignment. Callers never receive pointers to internal accounts. |
| Use pointer receivers | All methods operate on the same lock and map. Copying a ledger would let different locks guard the same map. Construct it with `NewLedger` and share the pointer. |
| Use `uint64` indivisible units | Integer arithmetic keeps units exact. The caller must supply whole units and the ledger must guard both arithmetic boundaries. |
| Use one `sync.RWMutex` | Readers can overlap. One writer at a time keeps the proof of correctness small. Per-account locks would add coordination for map access and future operations involving multiple accounts. |
| Return [sentinel errors](ledger/errors.go) | Callers can branch with `errors.Is` without depending on message text. The caller must check the error because zero is a valid balance. |
| Keep one concrete package in the existing module | The standard library provides the map, lock, errors and test tooling. There is no storage interface or external service to configure. |

## Functional requirements and evidence

The numbers match the original Stage 1A brief. Requirements 1–8 describe account behavior. Requirements 9–12 specify concurrency and locking constraints. Links point to public API tests or the implementation where a lock choice needs direct inspection.

| # | Required behavior | Evidence |
|---|---|---|
| 1 | IDs are unique and non-empty. Matching is case-sensitive and preserves whitespace. Only `""` is invalid. | [ID cases](ledger/ledger_test.go#L35-L62) |
| 2 | A new account starts at zero. | [Initial balances](ledger/ledger_test.go#L35-L43) |
| 3 | Duplicate creation returns `ErrAccountExists` and preserves the funded account. | [Duplicate with 42 units](ledger/ledger_test.go#L45-L62) |
| 4 | Queries, deposits and withdrawals require an existing account. Missing IDs return `ErrAccountNotFound`. | [Queries](ledger/ledger_test.go#L64-L81) and [missing-account operations](ledger/ledger_test.go#L83-L139) |
| 5 | Amounts must be positive. Zero returns `ErrInvalidAmount`. | [Zero and overlapping errors](ledger/ledger_test.go#L106-L113) |
| 6 | Deposits may reach the maximum balance. Exceeding it returns `ErrOverflow`. | [Boundary deposits](ledger/ledger_test.go#L96-L101) |
| 7 | Withdrawing the exact balance succeeds. Larger withdrawals return `ErrInsufficientFunds` before subtraction. | [Withdrawal boundaries](ledger/ledger_test.go#L102-L105) |
| 8 | A rejected operation leaves the account map and balances unchanged. | [Funded duplicate](ledger/ledger_test.go#L45-L62) and [target, second account and missing ID checks](ledger/ledger_test.go#L116-L139) |
| 9 | Operations on a shared ledger are safe under concurrent access. | [Competing writes](ledger/ledger_test.go#L157-L202) and [overlapping reads and deposits](ledger/ledger_test.go#L204-L226) |
| 10 | Each writer holds the exclusive lock continuously from validation through assignment. | [Create](ledger/ledger.go#L25-L38), [deposit](ledger/ledger.go#L56-L77) and [withdraw](ledger/ledger.go#L80-L101) |
| 11 | Balance queries use the shared read lock. | [Read lock and deferred release](ledger/ledger.go#L41-L53) |
| 12 | No operation reacquires the ledger lock. Writers look up accounts directly. Calling `Balance` while holding the write lock would deadlock. | [Direct lookups in both writers](ledger/ledger.go#L56-L101) |

## Business validation rules

Apply the relevant checks from top to bottom. The first failure determines the [sentinel error](ledger/errors.go). Every rejection preserves the set of accounts and all balances.

| Order | Applies to | Reject when | Error |
|---|---|---|---|
| 1 | All four account methods | The ID is the empty string. No trimming or case folding occurs. | `ErrInvalidAccountID` |
| 2 | Deposit, withdraw | The amount is zero. The `uint64` API excludes negative amounts. | `ErrInvalidAmount` |
| 3 | Create | The exact ID already exists, even when its balance is zero. | `ErrAccountExists` |
| 3 | Balance, deposit, withdraw | The exact ID does not exist. These calls never create accounts. | `ErrAccountNotFound` |
| 4 | Deposit | The amount exceeds the remaining numeric capacity. | `ErrOverflow` |
| 4 | Withdraw | The amount exceeds available funds. | `ErrInsufficientFunds` |

For example, `Deposit("", 0)` fails on the ID. `Withdraw("missing", 0)` fails on the amount. A missing account query returns `(0, ErrAccountNotFound)`, while an existing empty account returns `(0, nil)`.

### Boundary cases

Let `M = math.MaxUint64`. A deposit is safe when `amount <= M - balance`. A withdrawal is safe when `amount <= balance`. The ledger checks these conditions before computing the result.

| Starting balance | Request | Outcome | Ending balance |
|---|---|---|---|
| `M - 1` | Deposit 1 | Success | `M` |
| `M - 1` | Deposit 2 | `ErrOverflow` | `M - 1` |
| 80 | Withdraw 80 | Success | 0 |
| 80 | Withdraw 81 | `ErrInsufficientFunds` | 80 |

On success, creation adds one account at zero. A deposit adds exactly the requested units and a withdrawal removes exactly the requested units. Only the target account changes. The final map assignment commits the change under the lock. Every rejection returns before that assignment. Returning an error alone would never undo an earlier write.

## Non-functional requirements

| Quality | Stage 1A acceptance criterion | How to verify |
|---|---|---|
| Financial integrity | Whole units remain exact within the `uint64` range. No accepted operation can wrap around. | Review the guards and run the [boundary cases](ledger/ledger_test.go#L96-L107). |
| Failure atomicity | A rejected operation has no visible side effects, including on unrelated accounts. | [Tests check both Alice and Bob](ledger/ledger_test.go#L116-L139) and verify that a missing account stays absent. |
| Concurrency safety | Concurrent calls on one ledger must produce outcomes consistent with some serial order. Reads can share the lock. | Review the lock boundaries, run the race detector and check [success counts, errors and final balances](ledger/ledger_test.go#L157-L226). |
| Encapsulation | External callers cannot mutate accounts outside ledger methods or obtain internal account pointers through the API. | Inspect the [private fields and public methods](ledger/ledger.go#L9-L101). The [tests](ledger/ledger_test.go) use a separate Go package. |
| Maintainability and testability | Use the existing Go module, standard library and concrete types. Tests use fresh ledgers and check errors with `errors.Is`. | Inspect [go.mod](../go.mod), run vet and repeat the tests in shuffled order. |

**Performance and operating limits.** Each operation uses a constant number of map accesses. A caller can still wait for the lock, and a write to Alice blocks a concurrent write to Bob. Stage 1A sets no throughput, latency or availability target. No benchmark or load test has established a capacity limit. State lives only in this process.

## Live demo

From the repository root, run the [competing withdrawals test](ledger/ledger_test.go#L157-L202). Go prints the subtest result. Open the test alongside the terminal to show the assertions.

```powershell
go test -v -count=1 -run '^TestConcurrentContention$/^withdraw_competing_funds$' ./custody-simulator/ledger
```

**Why check both the balance and the number of successes?** Imagine a faulty implementation that locked the read and write separately.

| Step | Caller A | Caller B | Stored balance |
|---|---|---|---|
| 1 | Reads 100 and approves 80 | | 100 |
| 2 | | Reads 100 and approves 80 | 100 |
| 3 | Writes 20 and reports success | | 20 |
| 4 | | Writes 20 and reports success | 20 |

Both callers were told they succeeded. The balance still looks correct. Even the race detector could stay silent because each individual access was protected. Holding the lock across the entire operation prevents this sequence. The test also checks each rejection against the expected error.

### Reproduce the checks

```powershell
go test ./...
go vet ./...
go test -race ./...
go test -count=1 -cover ./custody-simulator/ledger
```

On 16 December 2026 the root module passed tests, vet and race detection. Ledger statement coverage reached 100%. The race detector observes only executed schedules. The [verification record](../PROGRESS.md#2026-12-16---custody-simulator-stage-1a) includes the Windows compiler setup and repeated runs.

## Where the guarantee ends

Each call is atomic within one ledger instance. A successful `Balance` call reserves no funds. A retried deposit can credit the same amount twice. Restarting the process loses all balances.

Stage 1B will add transaction recording and checks for the complete financial invariants. The current balance alone cannot reconstruct which operations produced it. Transfers, total holdings, persistent storage, network APIs, worker pools, messaging, cryptography and blockchain integration remain outside Stage 1A.
