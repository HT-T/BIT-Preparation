# Stage 1C · Concurrency and financial integrity

**Secure Digital Asset Custody Simulator · Go 1.27 · v0.1 in progress**

## The problem in 30 seconds

Alice has 100 units. Fifty callers try to withdraw 10 each and another fifty try to transfer 10 each to Bob. Only ten requests can succeed. Which ten win depends on scheduling.

In one run, six withdrawals and four transfers succeeded. Alice finished with zero, Bob had 40 and the other 90 callers received `ErrInsufficientFunds`. Another run split the successes five and five. Both outcomes are correct. The test derives Bob's balance and total holdings from the actual winners, then checks the records and replays them.

[Run the demo](#live-demo) · [Seven scenarios](#seven-scenarios) · [Reconciliation](#how-the-tests-determine-the-right-answer) · [Verification results](../PROGRESS.md#2026-12-16---custody-simulator-stage-1c)

## Seven scenarios

All tests call the public API from `ledger_test`. Stage 1C leaves the [Stage 1B production design](STAGE-1B.md#architecture-and-lock-boundaries) unchanged. In the table, M means `math.MaxUint64`.

| Scenario | Input and acceptance criteria |
|---|---|
| [1. Deposits](ledger/concurrency_test.go#L28-L42) | Start at zero. All 1,000 deposits of one unit succeed, the balance reaches 1,000 and history contains 1,000 matching records. |
| [2. Withdrawals competing with transfers](ledger/concurrency_test.go#L44-L78) | With W successful withdrawals and T successful transfers, W + T = 10. Alice has zero, Bob has 10 × T and holdings equal 100 − 10 × W. The other 90 calls fail for insufficient funds. History has 11 records including funding. |
| [3. Bidirectional transfers](ledger/concurrency_test.go#L80-L102) | Both accounts start at 10,000. All 1,000 transfers of one unit in each direction succeed within the timeout. Each account ends at 10,000. Holdings stay at 20,000 and 2,002 records include both funding deposits. |
| [4. Destination overflow](ledger/concurrency_test.go#L104-L132) | Alice has 100 and Bob has M − 1. One of 32 transfers of one unit succeeds. The other 31 return `ErrOverflow`. The balances become 99 and M. The mathematical sum remains M + 99, so `TotalHoldings` must return zero and `ErrOverflow`. |
| [5. Live holdings](ledger/concurrency_test.go#L134-L171) | Eight rounds each start four writers and four readers together. Each performs 32 calls. Every one of the 1,024 reads must return 20,000 while the only writes are transfers. |
| [6. History isolation](ledger/transaction_test.go#L102-L174) | Concurrent snapshots must match the first N final records. Each sender saves a nonempty snapshot before its transfer. Later writes must preserve it. Editing one returned record must leave other snapshots and ledger history unchanged. |
| [7. Mixed workload](ledger/stress_test.go#L28-L48) | Verify 6,400 attempts on 20 funded accounts. A second 400-attempt workload keeps the mathematical total above M throughout while every individual balance fits. |

## How the tests determine the right answer

The test oracle is the independent calculation used to decide whether an outcome is correct. It starts with the requests and their results. Full reconciliation runs after the writers finish.

```text
Generated requests + observed outcomes + initialization deposits
              │                               │
      Count successful writes          Compute net deposits
              │                               │
      Compare with history              Compare with sum
              │                         of actual balances
       Replay in ID order                     │
              └────── Compare every account ───┘
```

### Requests against history

The [reconciliation helper](ledger/reconciliation_test.go#L18-L67) counts successful requests by **operation type, source, destination and amount**. It includes initialization deposits and excludes failed operations and reads. It checks for unexpected or excessive records while scanning history, then checks for missing ones.

Suppose one deposit of 10 to Alice and one to Bob both succeed. A history showing two deposits to Alice has the right count and total. Comparing the counts for each distinct request catches the error even if the same bug also credited Alice twice.

### History against balances

The existing [replay helper](ledger/invariants_test.go#L82-L149) starts each known account at zero. It checks that IDs run from 1 without gaps, amounts are positive and endpoints are valid. It applies each record in order, rejecting negative or unrepresentable intermediate balances, then checks every result against `Balance`. IDs define commit order. Timestamps may tie or move backwards.

### Balances against net flows

The sum of account balances must equal successful deposits minus successful withdrawals. Transfers contribute zero. The tests compute this independently from request outcomes and again from history. Both calculations use `math/big.Int` so the expected answer stays exact beyond M. Replay also verifies the required `TotalHoldings` result for both representable and unrepresentable totals.

## Mixed workload and synchronization

The [default configuration](ledger/stress_test.go#L28-L48) funds 20 accounts with 10,000 units each. The 20 initialization deposits are separate from the 32 workers × 200 requests.

| Operation | Share | Attempts | Deliberate rejections |
|---|---:|---:|---:|
| Deposit | 25% | 1,600 | 160 |
| Withdraw | 25% | 1,600 | 160 |
| Transfer | 30% | 1,920 | 192 |
| Balance | 10% | 640 | 64 |
| TotalHoldings | 5% | 320 | 0 |
| History | 5% | 320 | 0 |
| **Total** | **100%** | **6,400** | **576** |

The default run expects **4,608 financial successes, 576 rejections and 1,216 successful reads**. Adding the 20 funding deposits gives 4,628 records.

1. [Generate and shuffle](ledger/stress_test.go#L50-L86) requests on one goroutine. Ordinary financial amounts range from 1 to 10. Every tenth request of each kind that accepts arguments gets a [deliberately invalid input](ledger/stress_test.go#L88-L133). Each must return the specified sentinel, checked with `errors.Is`.
2. [Compute bounds](ledger/stress_test.go#L144-L189) before execution. Each account can pay all ordinary debits even if every credit arrives last. It stays positive, so depositing M must overflow. The small ordinary credits cannot fill an account. A request to spend M must therefore fail. Other cases cover empty IDs, missing accounts, zero amounts and identical transfer endpoints.
3. [Start the workers](ledger/stress_test.go#L236-L287) with the existing [concurrency helper](ledger/ledger_test.go#L142-L155). Workers own disjoint result slots. The main test reads them only after all workers finish. The test uses start signals and bounded batches with no sleeps. Focused batches allow ten seconds and mixed runs allow thirty seconds each.
4. [Check live reads](ledger/stress_test.go#L191-L234) against bounds valid for every possible order. In the default run, holdings must lie between initial funding minus all ordinary withdrawals and initial funding plus all ordinary deposits. The overflow run requires `(0, ErrOverflow)` on every holdings read. History reads check record counts and ID order before releasing each copy.

Two consecutive reads may observe different commits. Only the transfer-only workload permits an exact constant total throughout. The dedicated history test retains and compares snapshots while the larger workload avoids keeping hundreds of copies in memory.

## Live demo

Run from the repository root in PowerShell.

```powershell
go test -v -count=1 -run '^(TestConcurrentWithdrawalsAndTransfers|TestMixedWorkload)$' ./custody-simulator/ledger
```

Look for the winning split and the logged workload seed. Repeat with another seed in a fresh PowerShell session.

```powershell
$env:LEDGER_STRESS_SEED = '42'
go test -race -v -count=1 -run '^TestMixedWorkload$' ./custody-simulator/ledger
Remove-Item Env:LEDGER_STRESS_SEED
```

The default seed is `20261216`. Reusing a seed reproduces the generated requests and their worker assignments. Scheduling can still change their commit order. Go's `-shuffle` controls test order separately. To investigate a failure, capture both seeds, the CPU setting, scenario and reported request details.

## What the evidence establishes

To follow the test design, review goroutine scheduling, shared backing arrays, read and write locks, and checked unsigned arithmetic. The key question is which results must hold for every possible order.

The race detector looks for conflicting memory accesses without the required synchronization. A duplicate credit performed under the lock can be race-free. Request reconciliation checks the promised operations, and replay checks their effect on balances.

The tests compare the number of occurrences of each financial request. The API has no client request identifier, so two otherwise identical requests are indistinguishable. Bounds on live reads cannot prove that every observed value occurred in a single valid execution order. Timeouts detect stalled batches and cannot interrupt a goroutine inside a blocked ledger method.

Repeated race runs explore a finite set of schedules. Their timings include test setup and verification, so they cannot establish production throughput. The process still loses state on exit and has no protection against duplicate retries. Stage 1D remains the independent architecture and implementation review.

## Interview practice

Try these scenarios aloud before consulting the tests. For each one, identify the invariant, describe a possible failure and propose an assertion that would detect it.

1. A new transfer fee moves one unit to a treasury account. How would the conservation check change if the fee were instead removed from circulation?
2. A caller retries an identical withdrawal after a timeout. How far can this test suite go in determining whether a duplicate debit occurred?
3. The ledger starts retaining only the most recent 500 records. Which replay and snapshot assumptions break, and what additional state would you need?
4. A new workload can cross the aggregate overflow boundary in both directions. How would you test live holdings without assuming a specific schedule?
5. The race detector passes, every final balance matches and a customer reports seeing an impossible intermediate balance. What evidence would you collect next?
